package server

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/samdiefenbacher/sams-lms/internal/ai"
	"github.com/samdiefenbacher/sams-lms/internal/auth"
	"github.com/samdiefenbacher/sams-lms/internal/store"
)

// Integration test against a real Postgres: LMS_TEST_DATABASE_URL=postgres://… go test ./internal/server
func TestCurriculumContext(t *testing.T) {
	url := os.Getenv("LMS_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("LMS_TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	st, err := store.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	s := &Server{store: st, auth: auth.New("", "", false), genSlots: make(chan struct{}, 1)}

	lesson := json.RawMessage(`{"blocks":[{"type":"markdown","md":"x"}]}`)
	quiz := json.RawMessage(`{"blocks":[{"type":"mcq","id":"q1","question":"Which symbol denotes the gradient?","options":["∇f","∂f"],"answer":[0]},
		{"type":"math","id":"q2","question":"Compute 2+2","answer":"4"}]}`)
	id, err := st.CreateCourse(ctx, &store.Course{Title: "Test Course", Provider: "claude", Status: "ready"})
	if err != nil {
		t.Fatal(err)
	}
	defer st.DeleteCourse(ctx, id)
	if err := st.AppendOutline(ctx, id, []store.OutlineModule{
		{Title: "M1", Lessons: []store.OutlineLesson{{Title: "Gradients", Kind: "lesson", Summary: "grad"}, {Title: "Later", Kind: "lesson", Summary: "planned later"}, {Title: "Quiz: M1", Kind: "quiz", Content: quiz}}},
		{Title: "M2", Lessons: []store.OutlineLesson{{Title: "Next", Kind: "lesson", Summary: "next"}}},
	}); err != nil {
		t.Fatal(err)
	}
	c, _ := st.GetCourse(ctx, id)
	m1 := c.Modules[0].Lessons
	gradID, laterID, quizID, nextID := m1[0].ID, m1[1].ID, m1[2].ID, c.Modules[1].Lessons[0].ID
	if err := st.SetLessonContent(ctx, gradID, lesson, "- Notation: we write the gradient as ∇f"); err != nil {
		t.Fatal(err)
	}

	// Digests of earlier items flow into later ones; unwritten ones show their planned scope.
	lc, _ := st.GetLessonContext(ctx, nextID)
	prior, err := s.priorDigests(ctx, lc)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(prior, "we write the gradient as ∇f") || !strings.Contains(prior, "not written yet — planned scope: planned later") {
		t.Fatalf("prior digests missing content:\n%s", prior)
	}
	if strings.Contains(prior, "Quiz: M1") {
		t.Fatalf("assessments should not be listed as taught material:\n%s", prior)
	}
	_ = laterID

	// Missed questions and Sam's answers flow into the performance summary.
	ans := json.RawMessage(`{"q1":{"answer":[1],"score":0,"points":1},"q2":{"answer":"4","score":1,"points":1}}`)
	if err := st.RecordAttempt(ctx, &store.Attempt{LessonID: quizID, Score: 1, MaxScore: 2, Answers: ans}, 70); err != nil {
		t.Fatal(err)
	}
	perf := s.performance(ctx, id)
	if !strings.Contains(perf, "latest 50%") || !strings.Contains(perf, "Which symbol denotes the gradient?") || !strings.Contains(perf, `Sam chose "∂f"`) || strings.Contains(perf, "Compute 2+2") {
		t.Fatalf("performance summary wrong:\n%s", perf)
	}

	// The full prompt carries all three.
	p := ai.LessonPrompt(ai.LessonInput{CourseTitle: "Test", Kind: "exam", Title: "Final", Outline: outlineText(c), Prior: prior, Performance: perf})
	for _, want := range []string{"What earlier items actually taught", "∇f", "How Sam has performed", `"digest"`} {
		if !strings.Contains(p, want) {
			t.Fatalf("prompt missing %q", want)
		}
	}

	// Review lessons are inserted directly after the assessment.
	rid, err := st.InsertLessonAfter(ctx, quizID, "Review: M1", "review", "missed stuff", 25)
	if err != nil {
		t.Fatal(err)
	}
	c, _ = st.GetCourse(ctx, id)
	got := c.Modules[0].Lessons
	if len(got) != 4 || got[3].ID != rid || got[3].Kind != "review" {
		t.Fatalf("review not inserted after quiz: %+v", got)
	}
}
