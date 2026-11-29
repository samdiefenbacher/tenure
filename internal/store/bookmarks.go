package store

import (
	"context"
	"time"
)

type Bookmark struct {
	ID        int64     `json:"id"`
	LessonID  int64     `json:"lessonId"`
	Block     int       `json:"block"`
	Offset    float64   `json:"offset"`
	Label     string    `json:"label"`
	CreatedAt time.Time `json:"createdAt"`
}

func (s *Store) CreateBookmark(ctx context.Context, b *Bookmark) error {
	return s.db.QueryRow(ctx, `INSERT INTO bookmarks(lesson_id, block, "offset", label) VALUES ($1,$2,$3,$4) RETURNING id, created_at`,
		b.LessonID, b.Block, b.Offset, b.Label).Scan(&b.ID, &b.CreatedAt)
}

func (s *Store) DeleteBookmark(ctx context.Context, id int64) error {
	_, err := s.db.Exec(ctx, `DELETE FROM bookmarks WHERE id=$1`, id)
	return err
}

// LessonBookmarks returns a lesson's bookmarks in reading order.
func (s *Store) LessonBookmarks(ctx context.Context, lessonID int64) ([]Bookmark, error) {
	rows, err := s.db.Query(ctx, `SELECT id, lesson_id, block, "offset", label, created_at FROM bookmarks WHERE lesson_id=$1 ORDER BY block, "offset", id`, lessonID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Bookmark{}
	for rows.Next() {
		var b Bookmark
		if err := rows.Scan(&b.ID, &b.LessonID, &b.Block, &b.Offset, &b.Label, &b.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}
