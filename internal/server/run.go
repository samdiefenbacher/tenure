package server

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/samdiefenbacher/sams-lms/internal/ai"
	"github.com/samdiefenbacher/sams-lms/internal/runner"
)

func (s *Server) handleRun(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Language string `json:"language"`
		Code     string `json:"code"`
		Stdin    string `json:"stdin"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	rep, err := runner.Execute(r.Context(), body.Language, body.Code, body.Stdin, nil)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	writeJSON(w, 200, rep)
}

type blockRef struct {
	LessonID   int64  `json:"lessonId"`
	PracticeID int64  `json:"practiceId"`
	BlockID    string `json:"blockId"`
}

func (s *Server) loadBlock(ctx context.Context, ref blockRef) (map[string]any, error) {
	var raw json.RawMessage
	switch {
	case ref.LessonID != 0:
		l, err := s.store.GetLesson(ctx, ref.LessonID)
		if err != nil {
			return nil, err
		}
		raw = l.Content
	case ref.PracticeID != 0:
		p, err := s.store.GetPractice(ctx, ref.PracticeID)
		if err != nil {
			return nil, err
		}
		raw = p.Content
	}
	return findBlock(raw, ref.BlockID), nil
}

func (s *Server) handleRunTests(w http.ResponseWriter, r *http.Request) {
	var body struct {
		blockRef
		Language string `json:"language"`
		Code     string `json:"code"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	b, err := s.loadBlock(r.Context(), body.blockRef)
	if err != nil {
		serverErr(w, err)
		return
	}
	if b == nil {
		writeErr(w, 404, "question not found")
		return
	}
	raw, _ := b["tests"].([]any)
	tests := parseTests(raw)
	if len(tests) == 0 {
		writeErr(w, 400, "this problem has no tests")
		return
	}
	rep, err := runner.Execute(r.Context(), body.Language, body.Code, "", tests)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	if body.PracticeID != 0 && rep.Passed == rep.Total && rep.Total > 0 {
		s.store.SetPracticeSolved(r.Context(), body.PracticeID)
		s.store.LogActivity(r.Context(), "practice_solved", body.PracticeID, "Solved a coding problem")
	}
	writeJSON(w, 200, rep)
}

func (s *Server) handleGrade(w http.ResponseWriter, r *http.Request) {
	var body struct {
		blockRef
		Answer   string `json:"answer"`
		Provider string `json:"provider"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	b, err := s.loadBlock(r.Context(), body.blockRef)
	if err != nil {
		serverErr(w, err)
		return
	}
	if b == nil {
		writeErr(w, 404, "question not found")
		return
	}
	p, err := s.ai.Get(body.Provider)
	if err != nil {
		serverErr(w, err)
		return
	}
	str := func(k string) string { v, _ := b[k].(string); return v }
	points, _ := b["points"].(float64)
	if points <= 0 {
		points = 1
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Minute)
	defer cancel()
	var res struct {
		Score    float64 `json:"score"`
		Feedback string  `json:"feedback"`
	}
	if err := ai.CompleteJSON(ctx, p, ai.GraderSystem, ai.GradePrompt(str("question"), str("reference"), str("rubric"), body.Answer, points), 4000, &res); err != nil {
		serverErr(w, err)
		return
	}
	res.Score = max(0, min(points, res.Score))
	writeJSON(w, 200, map[string]any{"score": res.Score, "points": points, "feedback": res.Feedback})
}
