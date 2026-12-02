package server

// Curriculum continuity: every item is written with the full syllabus, the digests of what earlier items
// actually taught, and Sam's assessment results. Quizzes and exams first make sure the lessons they cover exist.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/samdiefenbacher/tenure/internal/ai"
	"github.com/samdiefenbacher/tenure/internal/store"
)

func isAssessment(kind string) bool { return kind == "quiz" || kind == "exam" }

// generateAll writes every pending item strictly in course order, so each one can build on the digests before it.
func (s *Server) generateAll(courseID int64, provider string) {
	ids, err := s.store.PendingLessonIDs(context.Background(), courseID)
	if err != nil {
		s.reportError("lesson_generation", fmt.Sprintf("course %d: listing pending lessons", courseID), err, "")
		return
	}
	for _, id := range ids {
		claimed, err := s.store.ClaimLessonGeneration(context.Background(), id, false)
		if err != nil || !claimed {
			continue
		}
		s.generateLesson(id, provider)
	}
}

// generateLesson writes one already-claimed item.
func (s *Server) generateLesson(id int64, provider string) {
	release := s.acquire()
	defer release()
	// Assessments may first write every lesson they cover, so give them far longer.
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Hour)
	defer cancel()
	if err := s.writeLesson(ctx, id, provider); err != nil {
		s.reportError("lesson_generation", s.lessonRef(id), err, "")
		s.store.SetLessonGenError(context.Background(), id, err.Error())
	}
}

func (s *Server) writeLesson(ctx context.Context, id int64, provider string) error {
	lc, err := s.store.GetLessonContext(ctx, id)
	if err != nil {
		return err
	}
	if isAssessment(lc.Lesson.Kind) {
		if err := s.ensureCovered(ctx, lc, provider); err != nil {
			return fmt.Errorf("writing the lessons this %s covers: %w", lc.Lesson.Kind, err)
		}
		if lc, err = s.store.GetLessonContext(ctx, id); err != nil {
			return err
		}
	}
	if provider == "" {
		provider = lc.Course.Provider
	}
	p, err := s.ai.Get(provider)
	if err != nil {
		return err
	}
	prior, err := s.priorDigests(ctx, lc)
	if err != nil {
		return err
	}
	prompt := ai.LessonPrompt(ai.LessonInput{
		CourseTitle: lc.Course.Title, CourseDesc: lc.Course.Description, Level: lc.Course.Level,
		Outline:     outlineText(&lc.Course),
		ModuleTitle: lc.Module.Title, Kind: lc.Lesson.Kind, Title: lc.Lesson.Title, Summary: lc.Lesson.Summary, Minutes: lc.Lesson.Minutes,
		Prior:       prior,
		Performance: s.performance(ctx, lc.Course.ID),
	})
	var content map[string]any
	if err := ai.CompleteJSON(ctx, p, ai.TeacherSystem, prompt, 64000, &content); err != nil {
		return err
	}
	blocks, _ := content["blocks"].([]any)
	if len(blocks) == 0 {
		return errors.New("the model returned no content blocks")
	}
	finalizeBlocks(ctx, blocks)
	if err := verifyContent(ctx, p, verifyInfo{lc.Course.Title, lc.Course.Level, lc.Lesson.Kind}, content); err != nil {
		return fmt.Errorf("checking the answer keys: %w", err)
	}
	if b, _ := content["blocks"].([]any); len(b) == 0 {
		return errors.New("nothing survived the answer-key check")
	}
	digest, _ := content["digest"].(string)
	delete(content, "digest")
	if digest == "" {
		if tk, ok := content["keyTakeaways"].([]any); ok {
			for _, t := range tk {
				digest += fmt.Sprintf("- %v\n", t)
			}
		}
	}
	content["generatedBy"] = p.Name() + ":" + p.Model()
	raw, _ := json.Marshal(content)
	return s.store.SetLessonContent(ctx, id, raw, strings.TrimSpace(digest))
}

// ensureCovered writes (in order) every lesson an assessment covers that isn't written yet:
// the module's earlier items for a quiz, every earlier item for an exam.
func (s *Server) ensureCovered(ctx context.Context, lc *store.LessonContext, provider string) error {
	for _, l := range lc.Siblings {
		if l.ID == lc.Lesson.ID {
			return nil
		}
		if isAssessment(l.Kind) || (lc.Lesson.Kind == "quiz" && l.ModuleID != lc.Lesson.ModuleID) {
			continue
		}
		for {
			cur, err := s.store.GetLesson(ctx, l.ID)
			if err != nil {
				return err
			}
			if cur.GenStatus == "ready" {
				break
			}
			if cur.GenStatus == "generating" { // someone else is writing it — wait
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-time.After(3 * time.Second):
				}
				continue
			}
			claimed, err := s.store.ClaimLessonGeneration(ctx, l.ID, false)
			if err != nil {
				return err
			}
			if claimed {
				if err := s.writeLesson(ctx, l.ID, provider); err != nil {
					s.reportError("lesson_generation", s.lessonRef(l.ID), err, "")
					s.store.SetLessonGenError(context.Background(), l.ID, err.Error())
					return fmt.Errorf("%q: %w", l.Title, err)
				}
				break
			}
		}
	}
	return nil
}

// priorDigests renders what every earlier item actually taught, in course order.
func (s *Server) priorDigests(ctx context.Context, lc *store.LessonContext) (string, error) {
	digests, err := s.store.LessonDigests(ctx, lc.Course.ID)
	if err != nil {
		return "", err
	}
	modNo := map[int64]int{}
	for i, m := range lc.Course.Modules {
		modNo[m.ID] = i + 1
	}
	var parts []string
	for _, l := range lc.Siblings {
		if l.ID == lc.Lesson.ID {
			break
		}
		if isAssessment(l.Kind) {
			continue
		}
		head := fmt.Sprintf("### Module %d · [%s] %s", modNo[l.ModuleID], l.Kind, l.Title)
		if d := strings.TrimSpace(digests[l.ID]); d != "" {
			parts = append(parts, head+"\n"+d)
		} else {
			parts = append(parts, head+"\n(not written yet — planned scope: "+l.Summary+")")
		}
	}
	// Keep the prompt bounded on very long courses: trim the oldest digests first.
	const budget = 80000
	total := 0
	for _, p := range parts {
		total += len(p)
	}
	for i := 0; total > budget && i < len(parts); i++ {
		if len(parts[i]) > 400 {
			total -= len(parts[i]) - 400
			parts[i] = parts[i][:400] + "…"
		}
	}
	return strings.Join(parts, "\n\n"), nil
}

// performance summarizes Sam's assessment results in a course, including the questions missed.
func (s *Server) performance(ctx context.Context, courseID int64) string {
	attempts, err := s.store.CourseAttempts(ctx, courseID, 40)
	if err != nil || len(attempts) == 0 {
		return ""
	}
	type agg struct {
		latest store.CourseAttempt
		best   float64
		n      int
	}
	order := []int64{}
	by := map[int64]*agg{}
	for _, a := range attempts { // newest first
		pct := 0.0
		if a.MaxScore > 0 {
			pct = a.Score / a.MaxScore * 100
		}
		g, ok := by[a.LessonID]
		if !ok {
			g = &agg{latest: a}
			by[a.LessonID] = g
			order = append(order, a.LessonID)
		}
		g.n++
		g.best = max(g.best, pct)
	}
	var b strings.Builder
	for i, id := range order {
		if i >= 8 {
			break
		}
		g := by[id]
		latest := 0.0
		if g.latest.MaxScore > 0 {
			latest = g.latest.Score / g.latest.MaxScore * 100
		}
		fmt.Fprintf(&b, "- [%s] %s — latest %.0f%%, best %.0f%% over %d attempt(s)\n", g.latest.Kind, g.latest.Title, latest, g.best, g.n)
		for j, miss := range missedQuestions(g.latest) {
			if j >= 6 {
				break
			}
			fmt.Fprintf(&b, "  - missed: %s\n", miss)
		}
	}
	return b.String()
}

// missedQuestions lists the questions an attempt lost points on, with Sam's answer where it's short.
func missedQuestions(a store.CourseAttempt) []string {
	var answers map[string]struct {
		Answer any     `json:"answer"`
		Score  float64 `json:"score"`
		Points float64 `json:"points"`
	}
	if json.Unmarshal(a.Answers, &answers) != nil {
		return nil
	}
	var out []string
	for blockID, ans := range answers {
		if ans.Score >= ans.Points {
			continue
		}
		b := findBlock(a.Content, blockID)
		if b == nil {
			continue
		}
		q, _ := b["question"].(string)
		if q == "" {
			q, _ = b["title"].(string)
		}
		q = clip(strings.Join(strings.Fields(q), " "), 220)
		line := fmt.Sprintf("%q (%.1f/%.0f pts)", q, ans.Score, ans.Points)
		switch v := ans.Answer.(type) {
		case string:
			if v != "" {
				line += fmt.Sprintf(" — Sam answered %q", clip(v, 160))
			}
		case []any:
			if opts, ok := b["options"].([]any); ok {
				var picked []string
				for _, i := range v {
					if f, ok := i.(float64); ok && int(f) < len(opts) {
						picked = append(picked, fmt.Sprint(opts[int(f)]))
					}
				}
				line += fmt.Sprintf(" — Sam chose %q", clip(strings.Join(picked, " | "), 160))
			}
		}
		out = append(out, line)
	}
	return out
}

func clip(s string, n int) string {
	if len(s) > n {
		return s[:n] + "…"
	}
	return s
}

// handleReviewLesson inserts a targeted review lesson right after a failed quiz/exam and starts writing it.
func (s *Server) handleReviewLesson(w http.ResponseWriter, r *http.Request) {
	id := idParam(r)
	l, err := s.store.GetLesson(r.Context(), id)
	if err != nil {
		serverErr(w, err)
		return
	}
	if !isAssessment(l.Kind) {
		writeErr(w, 400, "reviews are generated from quizzes and exams")
		return
	}
	attempts, err := s.store.CourseAttempts(r.Context(), l.CourseID, 40)
	if err != nil {
		serverErr(w, err)
		return
	}
	var latest *store.CourseAttempt
	for i := range attempts {
		if attempts[i].LessonID == id {
			latest = &attempts[i]
			break
		}
	}
	if latest == nil {
		writeErr(w, 400, "submit the assessment first")
		return
	}
	misses := missedQuestions(*latest)
	if len(misses) == 0 {
		writeErr(w, 400, "nothing was missed on the latest attempt")
		return
	}
	title := "Review: " + strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(l.Title, "Quiz:"), "Exam:"))
	summary := "Targeted review of what Sam missed on \"" + l.Title + "\":\n" + strings.Join(misses, "\n")
	newID, err := s.store.InsertLessonAfter(r.Context(), id, title, "review", summary, 25)
	if err != nil {
		serverErr(w, err)
		return
	}
	if claimed, _ := s.store.ClaimLessonGeneration(r.Context(), newID, false); claimed {
		var body struct{ Provider string }
		json.NewDecoder(r.Body).Decode(&body)
		go s.generateLesson(newID, body.Provider)
	}
	s.store.LogActivity(r.Context(), "review_created", newID, title)
	writeJSON(w, 200, map[string]int64{"id": newID})
}
