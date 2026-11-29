package server

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/samdiefenbacher/sams-lms/internal/ai"
	"github.com/samdiefenbacher/sams-lms/internal/auth"
	"github.com/samdiefenbacher/sams-lms/internal/store"
)

type badJSON struct{}

func (badJSON) Name() string  { return "fake" }
func (badJSON) Model() string { return "fake-1" }
func (badJSON) Stream(context.Context, string, []ai.Msg, int, func(string)) (string, error) {
	return `{"blocks": [ oops not json`, nil
}

// A failed generation lands in error_log with provider, model and every attempt's raw output.
func TestErrorLogKeepsRawOutput(t *testing.T) {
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

	var out map[string]any
	gerr := ai.CompleteJSON(ctx, badJSON{}, "sys", "prompt", 100, &out)
	if gerr == nil {
		t.Fatal("expected an error")
	}
	s.reportError("lesson_generation", "lesson test-errlog", gerr, "")

	list, err := st.ListErrors(ctx, 5)
	if err != nil || len(list) == 0 || list[0].Ref != "lesson test-errlog" {
		t.Fatalf("not logged: %v %+v", err, list)
	}
	e, err := st.GetError(ctx, list[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if e.Provider != "fake" || e.Model != "fake-1" || !strings.Contains(e.Message, "invalid JSON") ||
		strings.Count(e.Detail, "oops not json") != 2 || !strings.Contains(e.Detail, "attempt 2") {
		t.Fatalf("entry incomplete: %+v", e)
	}
}
