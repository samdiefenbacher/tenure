package server

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/samdiefenbacher/tenure/internal/store"
)

const maxNote = 50_000

func (s *Server) handleLessonBookmarks(w http.ResponseWriter, r *http.Request) {
	bs, err := s.store.LessonBookmarks(r.Context(), idParam(r))
	if err != nil {
		serverErr(w, err)
		return
	}
	writeJSON(w, 200, bs)
}

func (s *Server) handleCreateBookmark(w http.ResponseWriter, r *http.Request) {
	var b store.Bookmark
	if !readJSON(w, r, &b) {
		return
	}
	b.LessonID = idParam(r)
	b.Block, b.Offset = max(0, b.Block), max(0, min(1, b.Offset))
	if len(b.Label) > 200 {
		b.Label = b.Label[:200]
	}
	if err := s.store.CreateBookmark(r.Context(), &b); err != nil {
		serverErr(w, err)
		return
	}
	writeJSON(w, 200, b)
}

func (s *Server) handleDeleteBookmark(w http.ResponseWriter, r *http.Request) {
	if err := s.store.DeleteBookmark(r.Context(), idParam(r)); err != nil {
		serverErr(w, err)
		return
	}
	writeJSON(w, 200, ok)
}

func (s *Server) handleLessonNotes(w http.ResponseWriter, r *http.Request) {
	ns, err := s.store.LessonNotes(r.Context(), idParam(r))
	if err != nil {
		serverErr(w, err)
		return
	}
	writeJSON(w, 200, ns)
}

func (s *Server) handleCreateNote(w http.ResponseWriter, r *http.Request) {
	var n store.Note
	if !readJSON(w, r, &n) {
		return
	}
	n.Body = strings.TrimSpace(n.Body)
	if n.LessonID == 0 || n.Body == "" {
		writeErr(w, 400, "a note needs a lessonId and some text")
		return
	}
	if len(n.Body) > maxNote || len(n.Quote) > 4000 {
		writeErr(w, 400, "note too long")
		return
	}
	if _, err := s.store.GetLesson(r.Context(), n.LessonID); err != nil {
		serverErr(w, err)
		return
	}
	if err := s.store.CreateNote(r.Context(), &n); err != nil {
		serverErr(w, err)
		return
	}
	writeJSON(w, 200, n)
}

func (s *Server) handleUpdateNote(w http.ResponseWriter, r *http.Request) {
	var body struct{ Body string }
	if !readJSON(w, r, &body) {
		return
	}
	body.Body = strings.TrimSpace(body.Body)
	if body.Body == "" || len(body.Body) > maxNote {
		writeErr(w, 400, "a note needs some text (and under 50k characters)")
		return
	}
	n, err := s.store.UpdateNote(r.Context(), idParam(r), body.Body)
	if err != nil {
		serverErr(w, err)
		return
	}
	writeJSON(w, 200, n)
}

func (s *Server) handleDeleteNote(w http.ResponseWriter, r *http.Request) {
	if err := s.store.DeleteNote(r.Context(), idParam(r)); err != nil {
		serverErr(w, err)
		return
	}
	writeJSON(w, 200, ok)
}

func (s *Server) handleListNotes(w http.ResponseWriter, r *http.Request) {
	ns, err := s.store.ListAllNotes(r.Context(), strings.TrimSpace(r.URL.Query().Get("q")))
	if err != nil {
		serverErr(w, err)
		return
	}
	writeJSON(w, 200, ns)
}

// handleExportNotes downloads every note as one Markdown file, organized by course and lesson.
func (s *Server) handleExportNotes(w http.ResponseWriter, r *http.Request) {
	ns, err := s.store.ListAllNotes(r.Context(), "")
	if err != nil {
		serverErr(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="tenure-notes-%s.md"`, time.Now().Format("2006-01-02")))
	fmt.Fprint(w, NotesMarkdown(ns))
}

// NotesMarkdown renders notes (already in course/lesson order) as a Markdown document.
func NotesMarkdown(ns []store.Note) string {
	var b strings.Builder
	b.WriteString("# My notes\n")
	var course, lesson int64 = -1, -1
	for _, n := range ns {
		if n.CourseID != course {
			course, lesson = n.CourseID, -1
			fmt.Fprintf(&b, "\n## %s %s\n", n.CourseEmoji, n.CourseTitle)
		}
		if n.LessonID != lesson {
			lesson = n.LessonID
			fmt.Fprintf(&b, "\n### %s\n", n.LessonTitle)
		}
		b.WriteString("\n")
		if n.Heading != "" {
			fmt.Fprintf(&b, "**%s**\n\n", n.Heading)
		}
		if n.Quote != "" {
			fmt.Fprintf(&b, "> %s\n\n", strings.ReplaceAll(n.Quote, "\n", "\n> "))
		}
		fmt.Fprintf(&b, "%s\n", n.Body)
	}
	if len(ns) == 0 {
		b.WriteString("\nNo notes yet.\n")
	}
	return b.String()
}
