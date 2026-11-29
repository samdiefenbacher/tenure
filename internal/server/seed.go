package server

import (
	"context"
	_ "embed"
	"encoding/json"

	"github.com/samdiefenbacher/sams-lms/internal/store"
)

//go:embed seed.json
var seedJSON []byte

// SeedIfEmpty installs the orientation course on a brand-new database.
func (s *Server) SeedIfEmpty(ctx context.Context) error {
	if n, err := s.store.CourseCount(ctx); err != nil || n > 0 {
		return err
	}
	var o outline
	if err := json.Unmarshal(seedJSON, &o); err != nil {
		return err
	}
	c := &store.Course{Title: o.Title, Description: o.Description, Subject: o.Subject, Level: o.Level, Emoji: o.Emoji, Hue: o.Hue, Provider: "claude", Status: "ready"}
	id, err := s.store.CreateCourse(ctx, c)
	if err != nil {
		return err
	}
	return s.store.AppendOutline(ctx, id, o.Modules)
}
