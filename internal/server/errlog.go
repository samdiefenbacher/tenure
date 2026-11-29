package server

// Error log: failures go to stdout (Railway logs) and to the error_log table, with the raw model output
// attached, so a bad generation can be diagnosed after the fact from Settings → Error log.

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"runtime/debug"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/samdiefenbacher/sams-lms/internal/ai"
	"github.com/samdiefenbacher/sams-lms/internal/store"
)

// errLog writes to stderr so Railway flags these lines as errors; everything else logs to stdout.
var errLog = log.New(os.Stderr, "", log.LstdFlags)

const maxDetail = 512 << 10 // keep at most 512 KB of raw output per entry

// errorSink lets the package-level serverErr report into the running server's log.
var errorSink func(source, ref string, err error, detail string)

func (s *Server) reportError(source, ref string, err error, detail string) {
	if err == nil || errors.Is(err, context.Canceled) {
		return
	}
	e := &store.ErrorEntry{Source: source, Ref: ref, Message: err.Error(), Detail: detail}
	var ge *ai.GenError
	if errors.As(err, &ge) {
		e.Provider, e.Model = ge.Provider, ge.Model
		if e.Detail == "" {
			e.Detail = ge.Raw()
		}
	}
	if len(e.Detail) > maxDetail {
		e.Detail = e.Detail[:maxDetail/2] + "\n\n…[truncated]…\n\n" + e.Detail[len(e.Detail)-maxDetail/2:]
	}
	errLog.Printf("ERROR [%s] %s: %v (provider=%s model=%s detail=%d bytes)", source, ref, err, e.Provider, e.Model, len(e.Detail))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if lerr := s.store.LogError(ctx, e); lerr != nil {
		errLog.Printf("error log write failed: %v", lerr)
	}
}

func (s *Server) lessonRef(id int64) string {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if lc, err := s.store.GetLessonContext(ctx, id); err == nil {
		return fmt.Sprintf("lesson %d: %s (%s · %s)", id, lc.Lesson.Title, lc.Course.Title, lc.Lesson.Kind)
	}
	return fmt.Sprintf("lesson %d", id)
}

// recoverer turns panics into a 500 plus a logged stack trace.
func (s *Server) recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				if v == http.ErrAbortHandler {
					panic(v)
				}
				s.reportError("panic", r.Method+" "+r.URL.Path, fmt.Errorf("panic: %v", v), string(debug.Stack()))
				writeErr(w, 500, fmt.Sprintf("internal error: %v", v))
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleListErrors(w http.ResponseWriter, r *http.Request) {
	list, err := s.store.ListErrors(r.Context(), 200)
	if err != nil {
		serverErr(w, err)
		return
	}
	writeJSON(w, 200, list)
}

func (s *Server) handleGetError(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	e, err := s.store.GetError(r.Context(), id)
	if err != nil {
		serverErr(w, err)
		return
	}
	writeJSON(w, 200, e)
}

func (s *Server) handleClearErrors(w http.ResponseWriter, r *http.Request) {
	if err := s.store.ClearErrors(r.Context()); err != nil {
		serverErr(w, err)
		return
	}
	writeJSON(w, 200, ok)
}
