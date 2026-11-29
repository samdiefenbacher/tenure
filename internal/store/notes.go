package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

type Note struct {
	ID        int64     `json:"id"`
	LessonID  int64     `json:"lessonId"`
	Anchor    string    `json:"anchor"`
	Heading   string    `json:"heading"`
	Quote     string    `json:"quote"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
	// Filled by ListAllNotes.
	LessonTitle string `json:"lessonTitle,omitempty"`
	CourseID    int64  `json:"courseId,omitempty"`
	CourseTitle string `json:"courseTitle,omitempty"`
	CourseEmoji string `json:"courseEmoji,omitempty"`
}

const noteCols = `n.id, n.lesson_id, n.anchor, n.heading, n.quote, n.body, n.created_at, n.updated_at`

func scanNote(row pgx.Row, extra ...any) (*Note, error) {
	var n Note
	dst := append([]any{&n.ID, &n.LessonID, &n.Anchor, &n.Heading, &n.Quote, &n.Body, &n.CreatedAt, &n.UpdatedAt}, extra...)
	if err := row.Scan(dst...); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &n, nil
}

func (s *Store) CreateNote(ctx context.Context, n *Note) error {
	return s.db.QueryRow(ctx, `INSERT INTO notes(lesson_id, anchor, heading, quote, body) VALUES ($1,$2,$3,$4,$5) RETURNING id, created_at, updated_at`,
		n.LessonID, n.Anchor, n.Heading, n.Quote, n.Body).Scan(&n.ID, &n.CreatedAt, &n.UpdatedAt)
}

func (s *Store) UpdateNote(ctx context.Context, id int64, body string) (*Note, error) {
	return scanNote(s.db.QueryRow(ctx, `UPDATE notes n SET body=$2, updated_at=now() WHERE id=$1 RETURNING `+noteCols, id, body))
}

func (s *Store) DeleteNote(ctx context.Context, id int64) error {
	_, err := s.db.Exec(ctx, `DELETE FROM notes WHERE id=$1`, id)
	return err
}

// LessonNotes returns a lesson's notes, oldest first.
func (s *Store) LessonNotes(ctx context.Context, lessonID int64) ([]Note, error) {
	rows, err := s.db.Query(ctx, `SELECT `+noteCols+` FROM notes n WHERE n.lesson_id=$1 ORDER BY n.id`, lessonID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Note{}
	for rows.Next() {
		n, err := scanNote(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *n)
	}
	return out, rows.Err()
}

// ListAllNotes returns every note in course and lesson order, optionally filtered by a search term
// (matched against the note, the quote, the section heading and the lesson and course titles).
func (s *Store) ListAllNotes(ctx context.Context, q string) ([]Note, error) {
	rows, err := s.db.Query(ctx, `SELECT `+noteCols+`, l.title, c.id, c.title, c.emoji
		FROM notes n JOIN lessons l ON l.id = n.lesson_id JOIN modules m ON m.id = l.module_id JOIN courses c ON c.id = l.course_id
		WHERE $1 = '' OR (n.body || ' ' || n.quote || ' ' || n.heading || ' ' || l.title || ' ' || c.title) ILIKE '%' || $1 || '%'
		ORDER BY c.updated_at DESC, c.id, m.position, l.position, n.id`, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Note{}
	for rows.Next() {
		var lt, ct, ce string
		var cid int64
		n, err := scanNote(rows, &lt, &cid, &ct, &ce)
		if err != nil {
			return nil, err
		}
		n.LessonTitle, n.CourseID, n.CourseTitle, n.CourseEmoji = lt, cid, ct, ce
		out = append(out, *n)
	}
	return out, rows.Err()
}
