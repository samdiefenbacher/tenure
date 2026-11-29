// Package server wires HTTP routes to the store, AI providers and code runner.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/samdiefenbacher/tenure/internal/ai"
	"github.com/samdiefenbacher/tenure/internal/auth"
	"github.com/samdiefenbacher/tenure/internal/runner"
	"github.com/samdiefenbacher/tenure/internal/store"
)

type Config struct {
	AnthropicKey string
	OpenAIKey    string
	ClaudeModel  string
	OpenAIModel  string
}

type Server struct {
	store *store.Store
	auth  *auth.Auth
	ai    *ai.Registry
	env   Config
	web   fs.FS

	mu       sync.RWMutex
	settings map[string]string

	genSlots chan struct{} // caps concurrent AI generations
}

func New(st *store.Store, a *auth.Auth, env Config, web fs.FS) *Server {
	s := &Server{store: st, auth: a, env: env, web: web, genSlots: make(chan struct{}, 4)}
	s.reloadSettings(context.Background())
	s.ai = ai.NewRegistry(s.keys)
	errorSink = s.reportError
	return s
}

func (s *Server) reloadSettings(ctx context.Context) {
	m, err := s.store.GetSettings(ctx)
	if err != nil {
		log.Printf("load settings: %v", err)
		m = map[string]string{}
	}
	s.mu.Lock()
	s.settings = m
	s.mu.Unlock()
}

func (s *Server) setting(key, fallback string) string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if v := s.settings[key]; v != "" {
		return v
	}
	return fallback
}

func (s *Server) keys() (string, string, string, string) {
	return s.setting("anthropic_api_key", s.env.AnthropicKey),
		s.setting("openai_api_key", s.env.OpenAIKey),
		s.setting("claude_model", s.env.ClaudeModel),
		s.setting("openai_model", s.env.OpenAIModel)
}

func (s *Server) Routes() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RealIP, s.recoverer)

	r.Get("/api/health", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, map[string]string{"ok": "true"}) })
	r.Get("/api/session", s.handleSession)
	r.Post("/api/login", s.handleLogin)
	r.Post("/api/logout", func(w http.ResponseWriter, r *http.Request) { s.auth.Clear(w); writeJSON(w, 200, ok) })

	r.Group(func(r chi.Router) {
		r.Use(s.auth.Middleware)
		r.Get("/api/meta", s.handleMeta)
		r.Get("/api/dashboard", s.handleDashboard)
		r.Get("/api/transcript", s.handleTranscript)

		r.Get("/api/courses", s.handleListCourses)
		r.Post("/api/courses/generate", s.handleGenerateCourse)
		r.Get("/api/courses/{id}", s.handleGetCourse)
		r.Delete("/api/courses/{id}", s.handleDeleteCourse)
		r.Post("/api/courses/{id}/retry", s.handleRetryCourse)
		r.Post("/api/courses/{id}/generate-all", s.handleGenerateAll)
		r.Post("/api/courses/{id}/extend", s.handleExtendCourse)

		r.Get("/api/lessons/{id}", s.handleGetLesson)
		r.Post("/api/lessons/{id}/generate", s.handleGenerateLesson)
		r.Post("/api/lessons/{id}/progress", s.handleProgress)
		r.Post("/api/lessons/{id}/position", s.handlePosition)
		r.Get("/api/lessons/{id}/attempts", s.handleListAttempts)
		r.Post("/api/lessons/{id}/attempts", s.handleAttempt)
		r.Post("/api/lessons/{id}/review", s.handleReviewLesson)
		r.Get("/api/lessons/{id}/threads", s.handleLessonThreads)
		r.Get("/api/lessons/{id}/notes", s.handleLessonNotes)
		r.Get("/api/lessons/{id}/bookmarks", s.handleLessonBookmarks)
		r.Post("/api/lessons/{id}/bookmarks", s.handleCreateBookmark)
		r.Delete("/api/bookmarks/{id}", s.handleDeleteBookmark)

		r.Get("/api/notes", s.handleListNotes)
		r.Get("/api/notes/export", s.handleExportNotes)
		r.Post("/api/notes", s.handleCreateNote)
		r.Put("/api/notes/{id}", s.handleUpdateNote)
		r.Delete("/api/notes/{id}", s.handleDeleteNote)

		r.Post("/api/run", s.handleRun)
		r.Post("/api/run/tests", s.handleRunTests)
		r.Post("/api/grade", s.handleGrade)

		r.Get("/api/chat/threads", s.handleListThreads)
		r.Post("/api/chat/threads", s.handleCreateThread)
		r.Get("/api/chat/threads/{id}", s.handleGetThread)
		r.Delete("/api/chat/threads/{id}", s.handleDeleteThread)
		r.Post("/api/chat/threads/{id}/messages", s.handleSendMessage)

		r.Get("/api/practice", s.handleListPractice)
		r.Post("/api/practice/generate", s.handleGeneratePractice)
		r.Get("/api/practice/{id}", s.handleGetPractice)
		r.Post("/api/practice/{id}/solved", s.handleSolvedPractice)
		r.Delete("/api/practice/{id}", s.handleDeletePractice)

		r.Get("/api/settings", s.handleGetSettings)
		r.Put("/api/settings", s.handlePutSettings)

		r.Get("/api/errors", s.handleListErrors)
		r.Get("/api/errors/{id}", s.handleGetError)
		r.Delete("/api/errors", s.handleClearErrors)
	})

	r.NotFound(s.serveSPA)
	return r
}

// serveSPA serves built frontend assets, falling back to index.html for client-side routes.
func (s *Server) serveSPA(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		writeErr(w, 404, "not found")
		return
	}
	p := strings.TrimPrefix(r.URL.Path, "/")
	if p != "" {
		if f, err := s.web.Open(p); err == nil {
			st, _ := f.Stat()
			f.Close()
			if st != nil && !st.IsDir() {
				if strings.HasPrefix(p, "assets/") {
					w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				}
				http.ServeFileFS(w, r, s.web, p)
				return
			}
		}
	}
	idx, err := fs.ReadFile(s.web, "index.html")
	if err != nil {
		http.Error(w, "frontend not built — run `npm run build` in web/", 503)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Write(idx)
}

// ---------- session ----------

func (s *Server) handleSession(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]bool{"authenticated": s.auth.Valid(r), "authEnabled": s.auth.Enabled(), "locked": s.auth.Locked()})
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var body struct{ Password string }
	if !readJSON(w, r, &body) {
		return
	}
	if s.auth.Locked() {
		writeErr(w, 503, "APP_PASSWORD is not set on the server — add it in Railway variables")
		return
	}
	if !s.auth.Enabled() || s.auth.CheckPassword(body.Password) {
		s.auth.SetSession(w)
		writeJSON(w, 200, ok)
		return
	}
	time.Sleep(800 * time.Millisecond) // blunt brute-force damper
	writeErr(w, 401, "wrong password")
}

func (s *Server) handleMeta(w http.ResponseWriter, r *http.Request) {
	_, _, cm, om := s.keys()
	writeJSON(w, 200, map[string]any{
		"providers": s.ai.Available(),
		"models":    map[string]string{"claude": cm, "openai": om},
		"languages": runner.Languages(),
	})
}

func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	tz := r.URL.Query().Get("tz")
	if _, err := time.LoadLocation(tz); tz == "" || err != nil {
		tz = "UTC"
	}
	d, err := s.store.Dashboard(r.Context(), tz)
	if err != nil {
		serverErr(w, err)
		return
	}
	t, err := s.store.Transcript(r.Context())
	if err != nil {
		serverErr(w, err)
		return
	}
	d.GPA, d.CurrentGPA, d.Credits = t.GPA, t.CurrentGPA, t.Credits
	writeJSON(w, 200, d)
}

func (s *Server) handleTranscript(w http.ResponseWriter, r *http.Request) {
	t, err := s.store.Transcript(r.Context())
	if err != nil {
		serverErr(w, err)
		return
	}
	writeJSON(w, 200, t)
}

// ---------- settings ----------

var settingKeys = []string{"anthropic_api_key", "openai_api_key", "claude_model", "openai_model"}

func (s *Server) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	ak, ok, cm, om := s.keys()
	writeJSON(w, 200, map[string]any{
		"anthropicKey":    mask(ak),
		"openaiKey":       mask(ok),
		"anthropicKeyEnv": s.env.AnthropicKey != "",
		"openaiKeyEnv":    s.env.OpenAIKey != "",
		"claudeModel":     cm,
		"openaiModel":     om,
	})
}

func (s *Server) handlePutSettings(w http.ResponseWriter, r *http.Request) {
	var body map[string]*string
	if !readJSON(w, r, &body) {
		return
	}
	for _, k := range settingKeys {
		if v, ok := body[k]; ok && v != nil {
			if err := s.store.SetSetting(r.Context(), k, strings.TrimSpace(*v)); err != nil {
				serverErr(w, err)
				return
			}
		}
	}
	s.reloadSettings(r.Context())
	s.handleGetSettings(w, r)
}

func mask(k string) string {
	if k == "" {
		return ""
	}
	if len(k) <= 10 {
		return "••••"
	}
	return k[:6] + "…" + k[len(k)-4:]
}

// ---------- helpers ----------

var ok = map[string]bool{"ok": true}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func serverErr(w http.ResponseWriter, err error) {
	if errors.Is(err, store.ErrNotFound) {
		writeErr(w, 404, "not found")
		return
	}
	if errors.Is(err, ai.ErrNoKey) {
		writeErr(w, 400, err.Error())
		return
	}
	if errorSink != nil {
		errorSink("http", "", err, "")
	} else {
		log.Printf("error: %v", err)
	}
	writeErr(w, 500, err.Error())
}

func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 4<<20)
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		writeErr(w, 400, "invalid JSON: "+err.Error())
		return false
	}
	return true
}

func idParam(r *http.Request) int64 {
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	return id
}
