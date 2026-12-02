package server

// Answer-key verification. A question only reaches Sam if an independent solve, done without seeing the key, agrees with it:
//
//  1. Every mcq/math/short question is solved blind by a separate model call.
//  2. An editor call sees each question with its key, the blind answer and whether they agree, and marks it ok, fix
//     (with a full replacement) or drop. It also rejects giveaways and fixes errors in the teaching prose.
//  3. Replacements, and disagreements the editor still called ok, are solved blind again. mcq and math must now agree
//     exactly (mcq: same options; math: numerically equivalent), or the question is removed.
//
// Code questions aren't part of this: their tests are already checked by running the reference solution (verifyCodeBlock).

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/samdiefenbacher/tenure/internal/ai"
	"github.com/samdiefenbacher/tenure/internal/mathexpr"
)

type verifyInfo struct {
	Course, Level, Kind string
}

// Verification is recorded in the content so already-checked items are never re-checked.
type Verification struct {
	By         string    `json:"by"`
	At         time.Time `json:"at"`
	Checked    int       `json:"checked"`
	Fixed      int       `json:"fixed"`
	Dropped    int       `json:"dropped"`
	ProseFixes int       `json:"proseFixes"`
	Log        []string  `json:"log,omitempty"`
}

func isVerifiable(t string) bool { return t == "mcq" || t == "math" || t == "short" }

type solved struct {
	ID     string   `json:"id"`
	Work   string   `json:"work"`
	Choice []string `json:"choice"`
	Answer string   `json:"answer"`
	Flaw   string   `json:"flaw"`
}

type review struct {
	ID          string         `json:"id"`
	Verdict     string         `json:"verdict"`
	Issues      string         `json:"issues"`
	Replacement map[string]any `json:"replacement"`
}

type proseFix struct {
	Find    string `json:"find"`
	Replace string `json:"replace"`
	Why     string `json:"why"`
}

// verifyContent checks and repairs content["blocks"] in place and records content["verification"].
func verifyContent(ctx context.Context, p ai.Provider, info verifyInfo, content map[string]any) error {
	blocks, _ := content["blocks"].([]any)
	blocks = sanitizeFigures(blocks)
	v := &Verification{By: p.Name() + ":" + p.Model()}

	ids := questionIDs(blocks)
	if len(ids) > 0 {
		var err error
		if blocks, err = verifyQuestions(ctx, p, info, blocks, ids, v); err != nil {
			return err
		}
	}
	v.At = time.Now().UTC()
	content["blocks"] = blocks
	content["verification"] = v
	return nil
}

func verifyQuestions(ctx context.Context, p ai.Provider, info verifyInfo, blocks []any, ids []string, v *Verification) ([]any, error) {
	v.Checked = len(ids)

	// Round 1: blind solve, then the editor.
	answers, err := solve(ctx, p, info, blocks, ids)
	if err != nil {
		return nil, fmt.Errorf("independent solve: %w", err)
	}
	agree := map[string]string{}
	var items []map[string]any
	for _, id := range ids {
		b := blockByID(blocks, id)
		a := answers[id]
		status := agreement(b, a)
		agree[id] = status
		item := map[string]any{"block": b, "agreement": status}
		if a != nil {
			item["solver"] = map[string]any{"work": a.Work, "choice": a.Choice, "answer": a.Answer, "flaw": a.Flaw}
		} else {
			item["solver"] = "(the solver gave no answer)"
		}
		if probs := append(structuralProblems(b), warnings(b)...); len(probs) > 0 {
			item["automaticChecks"] = probs
		}
		items = append(items, item)
	}
	itemsJSON, _ := json.MarshalIndent(items, "", " ")
	var rv struct {
		Reviews    []review   `json:"reviews"`
		ProseFixes []proseFix `json:"proseFixes"`
	}
	prompt := ai.ReviewPrompt(info.Course, info.Level, info.Kind, studentView(blocks), string(itemsJSON), ai.QuestionCraft, ai.BlockSchema)
	if err := ai.CompleteJSON(ctx, p, ai.ReviewerSystem, prompt, 48000, &rv); err != nil {
		return nil, fmt.Errorf("answer-key review: %w", err)
	}
	reviews := map[string]review{}
	for _, r := range rv.Reviews {
		reviews[r.ID] = r
	}

	drop := map[string]bool{}
	var recheck []string
	for _, id := range ids {
		r, ok := reviews[id]
		b := blockByID(blocks, id)
		switch {
		case !ok:
			if agree[id] != "agrees" && agree[id] != "not auto-checked" {
				recheck = append(recheck, id)
			}
		case r.Verdict == "drop":
			drop[id] = true
			v.Dropped++
			v.Log = append(v.Log, fmt.Sprintf("%s dropped: %s", id, r.Issues))
		case r.Verdict == "fix":
			repl := r.Replacement
			if repl == nil || len(structuralProblems(withIdentity(repl, b))) > 0 {
				drop[id] = true
				v.Dropped++
				v.Log = append(v.Log, fmt.Sprintf("%s dropped (no usable replacement): %s", id, r.Issues))
				continue
			}
			replaceBlock(blocks, id, withIdentity(repl, b))
			v.Fixed++
			v.Log = append(v.Log, fmt.Sprintf("%s fixed: %s", id, r.Issues))
			recheck = append(recheck, id)
		default: // ok
			if len(structuralProblems(b)) > 0 {
				drop[id] = true
				v.Dropped++
				v.Log = append(v.Log, fmt.Sprintf("%s dropped: failed automatic checks %v", id, structuralProblems(b)))
			} else if agree[id] != "agrees" && agree[id] != "not auto-checked" {
				recheck = append(recheck, id) // the editor sided with the key; a second blind solve has to as well
			}
		}
	}
	v.ProseFixes = applyProseFixes(blocks, rv.ProseFixes)
	for _, f := range rv.ProseFixes {
		v.Log = append(v.Log, "prose: "+f.Why)
	}

	// Round 2: anything changed or contested must now survive a fresh blind solve.
	if len(recheck) > 0 {
		answers, err := solve(ctx, p, info, blocks, recheck)
		if err != nil {
			return nil, fmt.Errorf("re-solving fixed questions: %w", err)
		}
		for _, id := range recheck {
			b := blockByID(blocks, id)
			a := answers[id]
			st := agreement(b, a)
			if st == "agrees" || (st == "not auto-checked" && a != nil && a.Flaw == "") {
				continue
			}
			why := st
			if a != nil && a.Flaw != "" {
				why += ", " + a.Flaw
			}
			drop[id] = true
			v.Dropped++
			v.Log = append(v.Log, fmt.Sprintf("%s dropped after recheck: %s", id, why))
		}
	}

	out := blocks[:0:0]
	for _, b := range blocks {
		m, _ := b.(map[string]any)
		if id, _ := m["id"].(string); m != nil && drop[id] && isVerifiable(str(m, "type")) {
			continue
		}
		out = append(out, b)
	}
	return out, nil
}

// solve asks for blind answers to the given question ids.
func solve(ctx context.Context, p ai.Provider, info verifyInfo, blocks []any, ids []string) (map[string]*solved, error) {
	var res struct {
		Answers []solved `json:"answers"`
	}
	if err := ai.CompleteJSON(ctx, p, ai.SolverSystem, ai.SolvePrompt(info.Course, info.Level, studentView(blocks), ids), 48000, &res); err != nil {
		return nil, err
	}
	out := map[string]*solved{}
	for i := range res.Answers {
		out[res.Answers[i].ID] = &res.Answers[i]
	}
	return out, nil
}

// agreement compares a blind answer with the key: "agrees", "DISAGREES: …" or "not auto-checked" (short answers).
func agreement(b map[string]any, a *solved) string {
	if b == nil {
		return "DISAGREES: question missing"
	}
	t := str(b, "type")
	if t == "short" {
		return "not auto-checked"
	}
	if a == nil {
		return "DISAGREES: the solver gave no answer"
	}
	if a.Flaw != "" {
		return "DISAGREES: the solver reports a flaw: " + a.Flaw
	}
	switch t {
	case "mcq":
		want := intSet(b["answer"])
		var got []int
		for _, c := range a.Choice {
			c = strings.ToUpper(strings.TrimSpace(c))
			if len(c) >= 1 && c[0] >= 'A' && c[0] <= 'Z' {
				got = append(got, int(c[0]-'A'))
			}
		}
		sort.Ints(got)
		got = slices.Compact(got)
		if slices.Equal(want, got) && len(want) > 0 {
			return "agrees"
		}
		return fmt.Sprintf("DISAGREES: key is %s, solver chose %s", letters(want), letters(got))
	case "math":
		key := str(b, "answer")
		switch mathexpr.Equivalent(key, a.Answer) {
		case mathexpr.Equal:
			return "agrees"
		case mathexpr.Different:
			return fmt.Sprintf("DISAGREES: key is %q, solver got %q", key, a.Answer)
		}
		if compact(key) == compact(a.Answer) && key != "" {
			return "agrees"
		}
		return fmt.Sprintf("DISAGREES: couldn't confirm key %q equals solver's %q", key, a.Answer)
	}
	return "not auto-checked"
}

var secondGuess = regexp.MustCompile(`(?i)\bre-?check\b|\bwait\b|\bactually\b|\bmistaken|\bon second thought\b|\boops\b`)

// warnings are suspicious signs for the editor to look at; unlike structuralProblems they don't disqualify a question.
func warnings(b map[string]any) []string {
	if secondGuess.MatchString(str(b, "explanation") + " " + str(b, "solution")) {
		return []string{"the explanation/solution may second-guess itself (contains words like re-check, wait, actually, mistaken)"}
	}
	return nil
}

// structuralProblems are mechanical defects that make a question unusable or suspicious.
func structuralProblems(b map[string]any) []string {
	if b == nil {
		return []string{"missing"}
	}
	var probs []string
	if strings.TrimSpace(str(b, "question")) == "" {
		probs = append(probs, "empty question")
	}
	switch str(b, "type") {
	case "mcq":
		opts, _ := b["options"].([]any)
		if len(opts) < 3 {
			probs = append(probs, "fewer than 3 options")
		}
		seen := map[string]bool{}
		for _, o := range opts {
			s := compact(fmt.Sprint(o))
			if s == "" || seen[s] {
				probs = append(probs, "empty or duplicate option")
				break
			}
			seen[s] = true
		}
		ans := intSet(b["answer"])
		if len(ans) == 0 {
			probs = append(probs, "no correct option marked")
		}
		for _, i := range ans {
			if i < 0 || i >= len(opts) {
				probs = append(probs, "answer index out of range")
				break
			}
		}
		if strings.TrimSpace(str(b, "explanation")) == "" {
			probs = append(probs, "no explanation")
		}
	case "math":
		ans := strings.TrimSpace(str(b, "answer"))
		if ans == "" {
			probs = append(probs, "empty answer key")
		} else if strings.ContainsAny(ans, "{}[]<>≤≥∪∩∈") {
			probs = append(probs, "math answer is not a single number or expression (use mcq)")
		} else if _, err := mathexpr.Parse(ans); err != nil && !errors.Is(err, mathexpr.ErrUnsupported) {
			probs = append(probs, "answer key doesn't parse: "+err.Error())
		}
	case "short":
		if strings.TrimSpace(str(b, "reference")) == "" {
			probs = append(probs, "no reference answer")
		}
	default:
		probs = append(probs, "replacement must be an mcq, math or short block")
	}
	return probs
}

// withIdentity keeps a replacement's id and points the same as the block it replaces.
func withIdentity(repl, orig map[string]any) map[string]any {
	if orig != nil {
		repl["id"] = orig["id"]
		if _, ok := repl["points"]; !ok {
			repl["points"] = orig["points"]
		}
	}
	if ans := intSet(repl["answer"]); str(repl, "type") == "mcq" && len(ans) > 1 {
		repl["multi"] = true
	}
	return repl
}

func replaceBlock(blocks []any, id string, nb map[string]any) {
	for i, b := range blocks {
		if m, ok := b.(map[string]any); ok && m["id"] == id {
			blocks[i] = nb
			return
		}
	}
}

// applyProseFixes applies find/replace corrections to markdown and callout text, only where the find text is unique.
func applyProseFixes(blocks []any, fixes []proseFix) int {
	n := 0
	for _, f := range fixes {
		if strings.TrimSpace(f.Find) == "" || f.Find == f.Replace {
			continue
		}
		var hit map[string]any
		count := 0
		for _, b := range blocks {
			m, _ := b.(map[string]any)
			if m == nil || (m["type"] != "markdown" && m["type"] != "callout") {
				continue
			}
			c := strings.Count(str(m, "md"), f.Find)
			count += c
			if c > 0 {
				hit = m
			}
		}
		if count == 1 {
			hit["md"] = strings.Replace(str(hit, "md"), f.Find, f.Replace, 1)
			n++
		}
	}
	return n
}

// studentView renders a lesson the way the student sees it, with every answer, explanation, hint and solution removed.
func studentView(blocks []any) string {
	var b strings.Builder
	for _, raw := range blocks {
		m, _ := raw.(map[string]any)
		if m == nil {
			continue
		}
		switch t := str(m, "type"); t {
		case "markdown":
			b.WriteString(str(m, "md"))
		case "callout":
			fmt.Fprintf(&b, "> **%s**\n> %s", str(m, "title"), strings.ReplaceAll(str(m, "md"), "\n", "\n> "))
		case "flashcards":
			b.WriteString("Flashcards:\n")
			cards, _ := m["cards"].([]any)
			for _, c := range cards {
				cm, _ := c.(map[string]any)
				fmt.Fprintf(&b, "- %s → %s\n", str(cm, "front"), str(cm, "back"))
			}
		case "mcq":
			kind := "multiple choice, one correct option"
			if mb, _ := m["multi"].(bool); mb || len(intSet(m["answer"])) > 1 {
				kind = "multiple choice, select all that apply"
			}
			fmt.Fprintf(&b, "### Question %s (%s)\n%s\n", str(m, "id"), kind, str(m, "question"))
			opts, _ := m["options"].([]any)
			for i, o := range opts {
				fmt.Fprintf(&b, "%c. %v\n", 'A'+i, o)
			}
		case "math":
			fmt.Fprintf(&b, "### Question %s (math: answer with a single expression or number)\n%s", str(m, "id"), str(m, "question"))
		case "short":
			fmt.Fprintf(&b, "### Question %s (short answer)\n%s", str(m, "id"), str(m, "question"))
		case "code":
			fmt.Fprintf(&b, "### Coding problem %s: %s (checked by tests, not part of this review)\n%s", str(m, "id"), str(m, "title"), str(m, "prompt"))
		case "plot", "chart", "venn", "diagram":
			spec := map[string]any{}
			for k, val := range m {
				if k != "type" && k != "title" && k != "caption" {
					spec[k] = val
				}
			}
			js, _ := json.Marshal(spec)
			fmt.Fprintf(&b, "[Figure (%s): %s]\n%s\nFigure data: %s", t, str(m, "title"), str(m, "caption"), js)
		}
		b.WriteString("\n\n")
	}
	return b.String()
}

// sanitizeFigures drops figure blocks too malformed to draw, so a broken spec never reaches the page.
func sanitizeFigures(blocks []any) []any {
	out := blocks[:0:0]
	for _, raw := range blocks {
		m, _ := raw.(map[string]any)
		if m != nil && !figureOK(m) {
			continue
		}
		out = append(out, raw)
	}
	return out
}

func figureOK(m map[string]any) bool {
	switch str(m, "type") {
	case "plot":
		n := 0
		for _, k := range []string{"functions", "points", "segments", "areas"} {
			if arr, _ := m[k].([]any); len(arr) > 0 {
				n++
			}
		}
		return n > 0
	case "chart":
		series, _ := m["series"].([]any)
		return len(series) > 0
	case "venn":
		sets, _ := m["sets"].([]any)
		return len(sets) == 2 || len(sets) == 3
	case "diagram":
		return strings.TrimSpace(str(m, "mermaid")) != ""
	}
	return true
}

// ---------- helpers ----------

func questionIDs(blocks []any) []string {
	var ids []string
	for _, b := range blocks {
		if m, ok := b.(map[string]any); ok && isVerifiable(str(m, "type")) {
			ids = append(ids, str(m, "id"))
		}
	}
	return ids
}

func blockByID(blocks []any, id string) map[string]any {
	for _, b := range blocks {
		if m, ok := b.(map[string]any); ok && m["id"] == id {
			return m
		}
	}
	return nil
}

func str(m map[string]any, k string) string {
	if m == nil {
		return ""
	}
	s, _ := m[k].(string)
	return s
}

func intSet(v any) []int {
	arr, _ := v.([]any)
	var out []int
	for _, x := range arr {
		if f, ok := x.(float64); ok {
			out = append(out, int(f))
		}
	}
	sort.Ints(out)
	return slices.Compact(out)
}

func letters(idx []int) string {
	if len(idx) == 0 {
		return "nothing"
	}
	var parts []string
	for _, i := range idx {
		parts = append(parts, string(rune('A'+i)))
	}
	return strings.Join(parts, ",")
}

func compact(s string) string { return strings.Join(strings.Fields(strings.ToLower(s)), "") }

// ---------- checking lessons written before verification existed ----------

// verifying tracks lessons being checked in the background, so polling a lesson doesn't start a second check.
// verifyFailed remembers failures for an hour so a broken check isn't retried on every poll.
var verifying, verifyFailed sync.Map

func needsVerification(raw json.RawMessage) bool {
	if len(raw) == 0 {
		return false
	}
	var c struct {
		Verification json.RawMessage `json:"verification"`
	}
	return json.Unmarshal(raw, &c) == nil && len(c.Verification) == 0
}

// startVerification checks an already-written lesson in the background. It reports whether a check is running.
func (s *Server) startVerification(id int64) bool {
	if t, ok := verifyFailed.Load(id); ok && time.Since(t.(time.Time)) < time.Hour {
		return false
	}
	if _, busy := verifying.LoadOrStore(id, true); busy {
		return true
	}
	go func() {
		defer verifying.Delete(id)
		if err := s.verifyExistingLesson(id); err != nil {
			verifyFailed.Store(id, time.Now())
			s.reportError("verification", s.lessonRef(id), err, "")
		}
	}()
	return true
}

// verifyExistingLesson saves the checked content only if the lesson hasn't been rewritten meanwhile.
func (s *Server) verifyExistingLesson(id int64) error {
	release := s.acquire()
	defer release()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	lc, err := s.store.GetLessonContext(ctx, id)
	if err != nil {
		return err
	}
	l, err := s.store.GetLesson(ctx, id)
	if err != nil || l.GenStatus != "ready" || !needsVerification(l.Content) {
		return err
	}
	p, err := s.ai.Get(lc.Course.Provider)
	if err != nil {
		return err
	}
	var content map[string]any
	if err := json.Unmarshal(l.Content, &content); err != nil {
		return err
	}
	if err := verifyContent(ctx, p, verifyInfo{lc.Course.Title, lc.Course.Level, l.Kind}, content); err != nil {
		return err
	}
	if prev, err := s.store.ListAttempts(ctx, id); err != nil || len(prev) > 0 {
		return err // submitted while we were checking: the graded version stays as it was
	}
	raw, _ := json.Marshal(content)
	return s.store.ReplaceLessonContent(ctx, id, l.Content, raw)
}
