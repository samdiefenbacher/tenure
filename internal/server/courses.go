package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/samdiefenbacher/tenure/internal/ai"
	"github.com/samdiefenbacher/tenure/internal/runner"
	"github.com/samdiefenbacher/tenure/internal/store"
)

func (s *Server) handleListCourses(w http.ResponseWriter, r *http.Request) {
	cs, err := s.store.ListCourses(r.Context())
	if err != nil {
		serverErr(w, err)
		return
	}
	grades, err := s.store.Grades(r.Context(), 0)
	if err != nil {
		serverErr(w, err)
		return
	}
	for i := range cs {
		cs[i].Grade = grades[cs[i].ID]
	}
	writeJSON(w, 200, cs)
}

func (s *Server) handleGetCourse(w http.ResponseWriter, r *http.Request) {
	c, err := s.store.GetCourse(r.Context(), idParam(r))
	if err != nil {
		serverErr(w, err)
		return
	}
	grades, err := s.store.Grades(r.Context(), c.ID)
	if err != nil {
		serverErr(w, err)
		return
	}
	c.Grade = grades[c.ID]
	writeJSON(w, 200, c)
}

func (s *Server) handleDeleteCourse(w http.ResponseWriter, r *http.Request) {
	if err := s.store.DeleteCourse(r.Context(), idParam(r)); err != nil {
		serverErr(w, err)
		return
	}
	writeJSON(w, 200, ok)
}

type genRequest struct {
	Prompt      string `json:"prompt"`
	Level       string `json:"level"`
	Length      string `json:"length"`
	Provider    string `json:"provider"`
	GenerateAll bool   `json:"generateAll"`
}

func (s *Server) handleGenerateCourse(w http.ResponseWriter, r *http.Request) {
	var req genRequest
	if !readJSON(w, r, &req) {
		return
	}
	req.Prompt = strings.TrimSpace(req.Prompt)
	if req.Prompt == "" {
		writeErr(w, 400, "tell me what you want to learn")
		return
	}
	if req.Level == "" {
		req.Level = "intermediate"
	}
	p, err := s.ai.Get(req.Provider)
	if err != nil {
		serverErr(w, err)
		return
	}
	title := req.Prompt
	if len(title) > 60 {
		title = title[:57] + "…"
	}
	c := &store.Course{Title: title, Prompt: req.Prompt, Level: req.Level, Provider: p.Name(), Status: "generating", Emoji: "✨", Hue: 265}
	id, err := s.store.CreateCourse(r.Context(), c)
	if err != nil {
		serverErr(w, err)
		return
	}
	c.ID = id
	go s.generateCourse(id, req)
	writeJSON(w, 202, c)
}

func (s *Server) handleRetryCourse(w http.ResponseWriter, r *http.Request) {
	c, err := s.store.GetCourse(r.Context(), idParam(r))
	if err != nil {
		serverErr(w, err)
		return
	}
	if len(c.Modules) > 0 {
		writeErr(w, 400, "course already has an outline")
		return
	}
	s.store.SetCourseStatus(r.Context(), c.ID, "generating", "")
	go s.generateCourse(c.ID, genRequest{Prompt: c.Prompt, Level: c.Level, Provider: c.Provider})
	writeJSON(w, 202, ok)
}

type outline struct {
	Title       string                `json:"title"`
	Description string                `json:"description"`
	Subject     string                `json:"subject"`
	Level       string                `json:"level"`
	Emoji       string                `json:"emoji"`
	Hue         int                   `json:"hue"`
	Modules     []store.OutlineModule `json:"modules"`
}

func (s *Server) acquire() func() {
	s.genSlots <- struct{}{}
	return func() { <-s.genSlots }
}

func (s *Server) generateCourse(id int64, req genRequest) {
	release := s.acquire()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	err := func() error {
		defer release()
		p, err := s.ai.Get(req.Provider)
		if err != nil {
			return err
		}
		var o outline
		if err := ai.CompleteJSON(ctx, p, ai.TeacherSystem, ai.OutlinePrompt(req.Prompt, req.Level, req.Length), 32000, &o); err != nil {
			return err
		}
		if len(o.Modules) == 0 {
			return errors.New("the model returned an empty outline")
		}
		c := &store.Course{ID: id, Title: o.Title, Description: o.Description, Subject: o.Subject, Level: o.Level,
			Emoji: o.Emoji, Hue: o.Hue, Status: "ready"}
		if c.Emoji == "" {
			c.Emoji = "📘"
		}
		if c.Level == "" {
			c.Level = req.Level
		}
		if err := s.store.AppendOutline(ctx, id, o.Modules); err != nil {
			return err
		}
		if err := s.store.UpdateCourseMeta(ctx, c); err != nil {
			return err
		}
		s.store.LogActivity(ctx, "course_created", id, c.Title)
		return nil
	}()
	cancel()
	if err != nil {
		s.reportError("course_generation", fmt.Sprintf("course %d: %q", id, req.Prompt), err, "")
		s.store.SetCourseStatus(context.Background(), id, "error", err.Error())
		return
	}
	if req.GenerateAll {
		s.generateAll(id, "")
	}
}

func (s *Server) handleGenerateAll(w http.ResponseWriter, r *http.Request) {
	var body struct{ Provider string }
	json.NewDecoder(r.Body).Decode(&body)
	id := idParam(r)
	go s.generateAll(id, body.Provider)
	writeJSON(w, 202, ok)
}

func (s *Server) handleExtendCourse(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Prompt   string `json:"prompt"`
		Provider string `json:"provider"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	c, err := s.store.GetCourse(r.Context(), idParam(r))
	if err != nil {
		serverErr(w, err)
		return
	}
	provider := body.Provider
	if provider == "" {
		provider = c.Provider
	}
	p, err := s.ai.Get(provider)
	if err != nil {
		serverErr(w, err)
		return
	}
	s.store.SetCourseStatus(r.Context(), c.ID, "generating", "")
	go func() {
		release := s.acquire()
		defer release()
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
		defer cancel()
		prompt := fmt.Sprintf(`The course "%s" already has this outline:
%s

Sam wants to extend it: %s

Return JSON {"modules":[...]} containing ONLY the new modules to append (same module/lesson shape and structure rules as a course outline:
lessons, labs, and a quiz ending each module). Do not repeat existing material.`, c.Title, outlineText(c), body.Prompt)
		var o outline
		err := ai.CompleteJSON(ctx, p, ai.TeacherSystem, prompt, 24000, &o)
		if err == nil && len(o.Modules) == 0 {
			err = errors.New("no modules returned")
		}
		if err == nil {
			err = s.store.AppendOutline(ctx, c.ID, o.Modules)
		}
		if err != nil {
			s.reportError("course_extend", fmt.Sprintf("course %d: %s", c.ID, c.Title), err, "")
			s.store.SetCourseStatus(context.Background(), c.ID, "ready", "Extend failed: "+err.Error())
			return
		}
		s.store.SetCourseStatus(context.Background(), c.ID, "ready", "")
	}()
	writeJSON(w, 202, ok)
}

func outlineText(c *store.Course) string {
	var b strings.Builder
	for i, m := range c.Modules {
		fmt.Fprintf(&b, "Module %d: %s — %s\n", i+1, m.Title, m.Summary)
		for _, l := range m.Lessons {
			fmt.Fprintf(&b, "  - [%s] %s: %s\n", l.Kind, l.Title, l.Summary)
		}
	}
	return b.String()
}

// ---------- lessons ----------

func (s *Server) handleGetLesson(w http.ResponseWriter, r *http.Request) {
	l, err := s.store.GetLesson(r.Context(), idParam(r))
	if err != nil {
		serverErr(w, err)
		return
	}
	// Lessons written before answer-key verification existed are checked the first time they're opened.
	// Submitted quizzes and exams are part of the grade record and stay as they were.
	if l.GenStatus == "ready" && needsVerification(l.Content) {
		if prev, err := s.store.ListAttempts(r.Context(), l.ID); err == nil && len(prev) == 0 {
			l.Verifying = s.startVerification(l.ID)
		}
	}
	l.Content = sanitizeContent(l.Content)
	if l.GenStatus == "ready" && l.Progress == "" {
		s.store.SetProgress(r.Context(), l.ID, "in_progress")
		s.store.TouchCourse(r.Context(), l.CourseID)
		l.Progress = "in_progress"
	}
	writeJSON(w, 200, l)
}

func (s *Server) handleGenerateLesson(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Force    bool   `json:"force"`
		Provider string `json:"provider"`
	}
	json.NewDecoder(r.Body).Decode(&body)
	id := idParam(r)
	if body.Force {
		// A submitted quiz/exam is part of the grade record; its questions stay as they were.
		if prev, err := s.store.ListAttempts(r.Context(), id); err == nil && len(prev) > 0 {
			writeErr(w, 409, "this has already been submitted and graded, so it can't be regenerated")
			return
		}
	}
	claimed, err := s.store.ClaimLessonGeneration(r.Context(), id, body.Force)
	if err != nil {
		serverErr(w, err)
		return
	}
	if claimed {
		go s.generateLesson(id, body.Provider)
	}
	writeJSON(w, 202, map[string]bool{"started": claimed})
}

// finalizeBlocks assigns missing question ids and verifies code tests against the reference solution.
func finalizeBlocks(ctx context.Context, blocks []any) {
	seen := map[string]bool{}
	for i, b := range blocks {
		m, ok := b.(map[string]any)
		if !ok {
			continue
		}
		t, _ := m["type"].(string)
		if t == "mcq" || t == "math" || t == "short" || t == "code" {
			id, _ := m["id"].(string)
			if id == "" || seen[id] {
				id = fmt.Sprintf("q%d", i+1)
				m["id"] = id
			}
			seen[id] = true
		}
		if t == "code" {
			verifyCodeBlock(ctx, m)
		}
	}
}

// verifyCodeBlock runs the reference solution and trusts its output over hand-written expected
// outputs — models compute expected outputs by hand far less reliably than they write solutions.
func verifyCodeBlock(ctx context.Context, m map[string]any) {
	sol, _ := m["solution"].(map[string]any)
	rawTests, _ := m["tests"].([]any)
	if len(sol) == 0 || len(rawTests) == 0 {
		return
	}
	avail := runner.Languages()
	for _, lang := range []string{"python", "javascript", "cpp", "go", "java"} {
		code, _ := sol[lang].(string)
		if code == "" || !avail[lang] {
			continue
		}
		tests := parseTests(rawTests)
		vis := make([]runner.Test, len(tests))
		for i, t := range tests {
			vis[i] = runner.Test{Input: t.Input, Output: t.Output}
		}
		rep, err := runner.Execute(ctx, lang, code, "", vis)
		if err != nil || rep.CompileError != "" || len(rep.Cases) != len(tests) {
			return
		}
		for _, c := range rep.Cases {
			if c.TimedOut || c.ExitCode != 0 {
				return // solution itself is broken; leave the tests alone
			}
		}
		for i, c := range rep.Cases {
			if tm, ok := rawTests[i].(map[string]any); ok {
				tm["output"] = strings.TrimRight(c.Actual, "\r\n")
			}
		}
		m["verified"] = lang
		return
	}
}

func parseTests(raw []any) []runner.Test {
	out := make([]runner.Test, 0, len(raw))
	for _, t := range raw {
		tm, _ := t.(map[string]any)
		in, _ := tm["input"].(string)
		o, _ := tm["output"].(string)
		h, _ := tm["hidden"].(bool)
		out = append(out, runner.Test{Input: in, Output: o, Hidden: h})
	}
	return out
}

// sanitizeContent strips hidden test cases before content reaches the browser.
func sanitizeContent(raw json.RawMessage) json.RawMessage {
	if len(raw) == 0 {
		return raw
	}
	var content map[string]any
	if json.Unmarshal(raw, &content) != nil {
		return raw
	}
	blocks, _ := content["blocks"].([]any)
	for _, b := range blocks {
		m, _ := b.(map[string]any)
		if m == nil || m["type"] != "code" {
			continue
		}
		tests, _ := m["tests"].([]any)
		for i, t := range tests {
			tm, _ := t.(map[string]any)
			if h, _ := tm["hidden"].(bool); h {
				tests[i] = map[string]any{"hidden": true}
			}
		}
	}
	out, _ := json.Marshal(content)
	return out
}

func findBlock(raw json.RawMessage, id string) map[string]any {
	var content map[string]any
	if json.Unmarshal(raw, &content) != nil {
		return nil
	}
	blocks, _ := content["blocks"].([]any)
	for _, b := range blocks {
		if m, ok := b.(map[string]any); ok && m["id"] == id {
			return m
		}
	}
	return nil
}

// ---------- progress ----------

// handlePosition saves the reading position. It's also hit by navigator.sendBeacon when the tab closes.
func (s *Server) handlePosition(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Block  int     `json:"block"`
		Offset float64 `json:"offset"`
		Pct    float64 `json:"pct"`
		Read   float64 `json:"read"`
		Reset  bool    `json:"reset"` // lower the furthest-read mark to Read
	}
	if !readJSON(w, r, &body) {
		return
	}
	resume, _ := json.Marshal(map[string]any{"block": max(0, body.Block), "offset": max(0, min(1, body.Offset)), "pct": max(0, min(100, body.Pct))})
	if err := s.store.SaveReadingPosition(r.Context(), idParam(r), body.Read, resume, body.Reset); err != nil {
		serverErr(w, err)
		return
	}
	writeJSON(w, 200, ok)
}

func (s *Server) handleProgress(w http.ResponseWriter, r *http.Request) {
	var body struct{ Status string }
	if !readJSON(w, r, &body) {
		return
	}
	id := idParam(r)
	var err error
	switch body.Status {
	case "completed", "in_progress":
		err = s.store.SetProgress(r.Context(), id, body.Status)
		if body.Status == "completed" {
			if l, e := s.store.GetLesson(r.Context(), id); e == nil {
				s.store.LogActivity(r.Context(), "lesson_completed", id, l.Title)
				s.store.TouchCourse(r.Context(), l.CourseID)
			}
		}
	case "reset":
		err = s.store.ResetProgress(r.Context(), id)
	default:
		writeErr(w, 400, "status must be completed, in_progress or reset")
		return
	}
	if err != nil {
		serverErr(w, err)
		return
	}
	writeJSON(w, 200, ok)
}

func (s *Server) handleListAttempts(w http.ResponseWriter, r *http.Request) {
	as, err := s.store.ListAttempts(r.Context(), idParam(r))
	if err != nil {
		serverErr(w, err)
		return
	}
	writeJSON(w, 200, as)
}

func (s *Server) handleAttempt(w http.ResponseWriter, r *http.Request) {
	var a store.Attempt
	if !readJSON(w, r, &a) {
		return
	}
	a.LessonID = idParam(r)
	l, err := s.store.GetLesson(r.Context(), a.LessonID)
	if err != nil {
		serverErr(w, err)
		return
	}
	// Quizzes and exams are graded on a single submission.
	if l.Kind == "quiz" || l.Kind == "exam" {
		prev, err := s.store.ListAttempts(r.Context(), a.LessonID)
		if err != nil {
			serverErr(w, err)
			return
		}
		if len(prev) > 0 {
			writeErr(w, 409, "this "+l.Kind+" has already been submitted and graded")
			return
		}
	}
	if len(a.Answers) == 0 {
		a.Answers = json.RawMessage(`{}`)
	}
	if err := s.store.RecordAttempt(r.Context(), &a, 70); err != nil {
		serverErr(w, err)
		return
	}
	{
		pct := 0.0
		if a.MaxScore > 0 {
			pct = a.Score / a.MaxScore * 100
		}
		s.store.LogActivity(r.Context(), "attempt", a.LessonID, fmt.Sprintf("%s — %.0f%%", l.Title, pct))
		s.store.TouchCourse(r.Context(), l.CourseID)
	}
	writeJSON(w, 200, a)
}
