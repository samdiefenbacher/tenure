package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/samdiefenbacher/tenure/internal/ai"
	"github.com/samdiefenbacher/tenure/internal/store"
)

func (s *Server) handleListThreads(w http.ResponseWriter, r *http.Request) {
	ts, err := s.store.ListThreads(r.Context())
	if err != nil {
		serverErr(w, err)
		return
	}
	writeJSON(w, 200, ts)
}

func (s *Server) handleCreateThread(w http.ResponseWriter, r *http.Request) {
	var t store.Thread
	if !readJSON(w, r, &t) {
		return
	}
	if t.Title == "" {
		t.Title = "New chat"
	}
	if t.Provider == "" {
		t.Provider = "claude"
	}
	if t.Anchor != "" && t.LessonID == nil {
		writeErr(w, 400, "a section thread needs a lessonId")
		return
	}
	if len(t.Section) > 12000 {
		t.Section = t.Section[:12000]
	}
	if err := s.store.CreateThread(r.Context(), &t); err != nil {
		serverErr(w, err)
		return
	}
	writeJSON(w, 200, t)
}

func (s *Server) handleGetThread(w http.ResponseWriter, r *http.Request) {
	t, msgs, err := s.store.GetThread(r.Context(), idParam(r))
	if err != nil {
		serverErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"thread": t, "messages": msgs})
}

func (s *Server) handleDeleteThread(w http.ResponseWriter, r *http.Request) {
	if err := s.store.DeleteThread(r.Context(), idParam(r)); err != nil {
		serverErr(w, err)
		return
	}
	writeJSON(w, 200, ok)
}

// studyContext describes the course/lesson a thread is attached to, for the tutor's system prompt.
func (s *Server) studyContext(ctx context.Context, t *store.Thread, extra string) string {
	var b strings.Builder
	if t.LessonID != nil {
		if lc, err := s.store.GetLessonContext(ctx, *t.LessonID); err == nil {
			fmt.Fprintf(&b, "Course: %s (%s)\nModule: %s\nLesson: %s [%s] — %s\n", lc.Course.Title, lc.Course.Level, lc.Module.Title, lc.Lesson.Title, lc.Lesson.Kind, lc.Lesson.Summary)
			if len(lc.Lesson.Content) > 0 {
				txt := string(lc.Lesson.Content)
				if len(txt) > 60000 {
					txt = txt[:60000]
				}
				fmt.Fprintf(&b, "Lesson content JSON (includes answer keys — don't reveal answers unless asked):\n%s\n", txt)
			}
		}
	} else if t.CourseID != nil {
		if c, err := s.store.GetCourse(ctx, *t.CourseID); err == nil {
			fmt.Fprintf(&b, "Course: %s — %s\nOutline:\n%s", c.Title, c.Description, outlineText(c))
		}
	}
	if t.Anchor != "" && t.Section != "" {
		fmt.Fprintf(&b, "\nSam pressed \"Ask about this\" on one section of the lesson. This thread is about that section:\n<section>\n%s\n</section>\n"+
			"Answer in the context of that section and the lesson's notation. Reply conversationally, like a professor answering a question\n"+
			"right after that part of the lecture: focused and clear, a few paragraphs at most unless Sam asks for more, with a small example when it helps.\n", t.Section)
	}
	if extra != "" {
		fmt.Fprintf(&b, "\nWhat Sam is looking at right now:\n%s\n", extra)
	}
	return b.String()
}

func (s *Server) handleLessonThreads(w http.ResponseWriter, r *http.Request) {
	ts, err := s.store.LessonSectionThreads(r.Context(), idParam(r))
	if err != nil {
		serverErr(w, err)
		return
	}
	writeJSON(w, 200, ts)
}

// handleSendMessage streams the assistant reply as Server-Sent Events.
func (s *Server) handleSendMessage(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Content  string `json:"content"`
		Provider string `json:"provider"`
		Context  string `json:"context"` // optional extra context from the page (e.g. current code)
	}
	if !readJSON(w, r, &body) {
		return
	}
	body.Content = strings.TrimSpace(body.Content)
	if body.Content == "" {
		writeErr(w, 400, "empty message")
		return
	}
	t, history, err := s.store.GetThread(r.Context(), idParam(r))
	if err != nil {
		serverErr(w, err)
		return
	}
	provider := body.Provider
	if provider == "" {
		provider = t.Provider
	}
	p, err := s.ai.Get(provider)
	if err != nil {
		serverErr(w, err)
		return
	}
	if _, err := s.store.AddMessage(r.Context(), t.ID, "user", body.Content); err != nil {
		serverErr(w, err)
		return
	}
	title := t.Title
	if len(history) == 0 {
		title = body.Content
		if len(title) > 60 {
			title = title[:57] + "…"
		}
	}
	s.store.UpdateThread(r.Context(), t.ID, title, p.Name())

	msgs := make([]ai.Msg, 0, len(history)+1)
	for _, m := range history {
		msgs = append(msgs, ai.Msg{Role: m.Role, Content: m.Content})
	}
	msgs = append(msgs, ai.Msg{Role: "user", Content: body.Content})

	flusher, _ := w.(http.Flusher)
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(200)
	send := func(event string, v any) {
		b, _ := json.Marshal(v)
		fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, b)
		if flusher != nil {
			flusher.Flush()
		}
	}
	send("meta", map[string]string{"provider": p.Name(), "model": p.Model(), "title": title})

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Minute)
	defer cancel()
	reply, err := p.Stream(ctx, ai.TutorSystem(s.studyContext(ctx, t, body.Context)), msgs, 32000, func(d string) {
		send("delta", map[string]string{"text": d})
	})
	if strings.TrimSpace(reply) != "" {
		// Persist even partial replies so the history matches what Sam saw.
		s.store.AddMessage(context.Background(), t.ID, "assistant", reply)
	}
	if err != nil {
		s.reportError("chat", fmt.Sprintf("thread %d (%s:%s)", t.ID, p.Name(), p.Model()), err, reply)
		send("error", map[string]string{"error": err.Error()})
		return
	}
	send("done", map[string]bool{"ok": true})
}
