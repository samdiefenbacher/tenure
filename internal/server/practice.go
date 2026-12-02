package server

import (
	"fmt"
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/samdiefenbacher/tenure/internal/ai"
	"github.com/samdiefenbacher/tenure/internal/store"
)

func (s *Server) handleListPractice(w http.ResponseWriter, r *http.Request) {
	kind := r.URL.Query().Get("kind")
	if kind != "math" {
		kind = "code"
	}
	ps, err := s.store.ListPractice(r.Context(), kind)
	if err != nil {
		serverErr(w, err)
		return
	}
	writeJSON(w, 200, ps)
}

func (s *Server) handleGetPractice(w http.ResponseWriter, r *http.Request) {
	p, err := s.store.GetPractice(r.Context(), idParam(r))
	if err != nil {
		serverErr(w, err)
		return
	}
	p.Content = sanitizeContent(p.Content)
	writeJSON(w, 200, p)
}

func (s *Server) handleSolvedPractice(w http.ResponseWriter, r *http.Request) {
	id := idParam(r)
	if err := s.store.SetPracticeSolved(r.Context(), id); err != nil {
		serverErr(w, err)
		return
	}
	s.store.LogActivity(r.Context(), "practice_solved", id, "Solved a practice set")
	writeJSON(w, 200, ok)
}

func (s *Server) handleDeletePractice(w http.ResponseWriter, r *http.Request) {
	if err := s.store.DeletePractice(r.Context(), idParam(r)); err != nil {
		serverErr(w, err)
		return
	}
	writeJSON(w, 200, ok)
}

// handleGeneratePractice is synchronous: one problem is quick enough to wait for.
func (s *Server) handleGeneratePractice(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Kind       string `json:"kind"`
		Topic      string `json:"topic"`
		Difficulty string `json:"difficulty"`
		Provider   string `json:"provider"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	if body.Kind != "math" {
		body.Kind = "code"
	}
	body.Topic = strings.TrimSpace(body.Topic)
	if body.Topic == "" {
		writeErr(w, 400, "pick a topic")
		return
	}
	if body.Difficulty == "" {
		body.Difficulty = "medium"
	}
	p, err := s.ai.Get(body.Provider)
	if err != nil {
		serverErr(w, err)
		return
	}
	var avoid []string
	if prev, err := s.store.ListPractice(r.Context(), body.Kind); err == nil {
		for i, it := range prev {
			if i >= 25 {
				break
			}
			if strings.EqualFold(it.Topic, body.Topic) {
				avoid = append(avoid, it.Title)
			}
		}
	}
	release := s.acquire()
	defer release()
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Minute)
	defer cancel()
	var content map[string]any
	if err := ai.CompleteJSON(ctx, p, ai.TeacherSystem, ai.PracticePrompt(body.Kind, body.Topic, body.Difficulty, avoid), 48000, &content); err != nil {
		serverErr(w, err)
		return
	}
	blocks, _ := content["blocks"].([]any)
	if len(blocks) == 0 {
		writeErr(w, 502, "the model returned no problems — try again")
		return
	}
	finalizeBlocks(ctx, blocks)
	if err := verifyContent(ctx, p, verifyInfo{"Math Lab: " + body.Topic, body.Difficulty, "problem set"}, content); err != nil {
		serverErr(w, fmt.Errorf("checking the answer keys: %w", err))
		return
	}
	title, _ := content["title"].(string)
	if title == "" {
		title = body.Topic
	}
	content["generatedBy"] = p.Name() + ":" + p.Model()
	raw, _ := json.Marshal(content)
	item := &store.PracticeItem{Kind: body.Kind, Topic: body.Topic, Difficulty: body.Difficulty, Title: title, Content: raw}
	if err := s.store.CreatePractice(r.Context(), item); err != nil {
		serverErr(w, err)
		return
	}
	item.Content = sanitizeContent(item.Content)
	writeJSON(w, 200, item)
}
