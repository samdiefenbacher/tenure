package server

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/samdiefenbacher/tenure/internal/auth"
	"github.com/samdiefenbacher/tenure/internal/runner"
	"github.com/samdiefenbacher/tenure/internal/store"
)

// ---------- unit tests (no database) ----------

func TestSanitizeContentStripsHiddenTests(t *testing.T) {
	raw := json.RawMessage(`{"blocks":[{"type":"code","id":"q1","tests":[
		{"input":"1","output":"2","hidden":false},
		{"input":"secret-in","output":"secret-out","hidden":true}]}]}`)
	out := string(sanitizeContent(raw))
	if strings.Contains(out, "secret-in") || strings.Contains(out, "secret-out") {
		t.Fatalf("hidden test leaked: %s", out)
	}
	if !strings.Contains(out, `"input":"1"`) || !strings.Contains(out, `"hidden":true`) {
		t.Fatalf("visible test or hidden placeholder missing: %s", out)
	}
}

func TestFinalizeBlocksDedupesIDsAndVerifiesTests(t *testing.T) {
	blocks := []any{
		map[string]any{"type": "markdown", "md": "hi"},
		map[string]any{"type": "mcq", "id": "q1"},
		map[string]any{"type": "math", "id": "q1"}, // duplicate id
		map[string]any{"type": "short"},            // missing id
		map[string]any{"type": "code", "id": "c1",
			"solution": map[string]any{"python": "n = int(input())\nprint(n * 2)\n"},
			"tests": []any{
				map[string]any{"input": "2\n", "output": "4"},
				map[string]any{"input": "5\n", "output": "999", "hidden": true}, // wrong hand-written output
			}},
	}
	finalizeBlocks(context.Background(), blocks)
	ids := map[string]bool{}
	for _, b := range blocks[1:4] {
		id := b.(map[string]any)["id"].(string)
		if id == "" || ids[id] {
			t.Fatalf("ids not unique: %v", blocks)
		}
		ids[id] = true
	}
	if !runner.Languages()["python"] {
		t.Skip("python not installed; skipping reference-solution verification")
	}
	code := blocks[4].(map[string]any)
	if code["verified"] != "python" {
		t.Fatalf("code block not verified: %v", code)
	}
	if got := code["tests"].([]any)[1].(map[string]any)["output"]; got != "10" {
		t.Fatalf("expected output not corrected from the reference solution: %v", got)
	}
}

// ---------- API tests (need Postgres) ----------

type client struct {
	t    *testing.T
	base string
	http *http.Client
}

func (c *client) do(method, path string, body any) (int, map[string]any) {
	c.t.Helper()
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = strings.NewReader(string(b))
	}
	req, _ := http.NewRequest(method, c.base+path, rd)
	req.Header.Set("Content-Type", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	var out map[string]any
	if len(raw) > 0 && raw[0] == '{' {
		json.Unmarshal(raw, &out)
	} else if len(raw) > 0 && raw[0] == '[' {
		out = map[string]any{"list": json.RawMessage(raw)}
	} else {
		out = map[string]any{"body": string(raw)}
	}
	return res.StatusCode, out
}

func TestAPI(t *testing.T) {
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

	web := fstest.MapFS{"index.html": {Data: []byte("<!doctype html><title>Tenure</title>")}}
	srv := httptest.NewServer(New(st, auth.New("test-password", "", false), Config{}, web).Routes())
	defer srv.Close()
	jar, _ := cookiejar.New(nil)
	c := &client{t: t, base: srv.URL, http: &http.Client{Jar: jar}}

	// Health and auth.
	if code, _ := c.do("GET", "/api/health", nil); code != 200 {
		t.Fatalf("health: %d", code)
	}
	if code, _ := c.do("GET", "/api/courses", nil); code != 401 {
		t.Fatalf("unauthenticated courses: %d", code)
	}
	if code, _ := c.do("POST", "/api/login", map[string]string{"password": "nope"}); code != 401 {
		t.Fatalf("wrong password: %d", code)
	}
	if code, _ := c.do("POST", "/api/login", map[string]string{"password": "test-password"}); code != 200 {
		t.Fatalf("login: %d", code)
	}
	if _, s := c.do("GET", "/api/session", nil); s["authenticated"] != true {
		t.Fatalf("session: %v", s)
	}

	// SPA fallback serves index.html for client routes.
	if code, out := c.do("GET", "/courses/123", nil); code != 200 || !strings.Contains(out["body"].(string), "<title>Tenure</title>") {
		t.Fatalf("SPA fallback: %d %v", code, out)
	}

	// A course with a lesson holding a hidden test, a quiz and a final exam.
	id, err := st.CreateCourse(ctx, &store.Course{Title: "API test course", Prompt: "api test", Provider: "claude", Status: "ready"})
	if err != nil {
		t.Fatal(err)
	}
	defer st.DeleteCourse(ctx, id)
	if err := st.AppendOutline(ctx, id, []store.OutlineModule{
		{Title: "M1", Lessons: []store.OutlineLesson{{Title: "L1", Kind: "lesson", Minutes: 240}, {Title: "Quiz", Kind: "quiz"}}},
		{Title: "Final", Lessons: []store.OutlineLesson{{Title: "Final Exam", Kind: "exam"}}},
	}); err != nil {
		t.Fatal(err)
	}
	course, _ := st.GetCourse(ctx, id)
	lessonID := course.Modules[0].Lessons[0].ID
	quizID := course.Modules[0].Lessons[1].ID
	examID := course.Modules[1].Lessons[0].ID
	if err := st.SetLessonContent(ctx, lessonID, []byte(`{"blocks":[{"type":"markdown","md":"x"},{"type":"code","id":"c","tests":[{"input":"in","output":"out","hidden":true}]}]}`), "digest"); err != nil {
		t.Fatal(err)
	}

	// Lessons never expose hidden tests, and opening one marks it in progress.
	_, l := c.do("GET", "/api/lessons/"+itoa(lessonID), nil)
	if b, _ := json.Marshal(l["content"]); strings.Contains(string(b), `"output":"out"`) || l["progress"] != "in_progress" {
		t.Fatalf("lesson: progress=%v content=%s", l["progress"], b)
	}

	// Reading position round-trips; furthest-read never goes backwards.
	c.do("POST", "/api/lessons/"+itoa(lessonID)+"/position", map[string]any{"block": 1, "offset": 0.5, "pct": 60, "read": 70})
	c.do("POST", "/api/lessons/"+itoa(lessonID)+"/position", map[string]any{"block": 0, "offset": 0.1, "pct": 5, "read": 10})
	_, l = c.do("GET", "/api/lessons/"+itoa(lessonID), nil)
	if l["readPct"] != 70.0 || l["resume"].(map[string]any)["block"] != 0.0 {
		t.Fatalf("position: readPct=%v resume=%v", l["readPct"], l["resume"])
	}

	// Resetting pulls the furthest-read mark back down.
	c.do("POST", "/api/lessons/"+itoa(lessonID)+"/position", map[string]any{"block": 0, "offset": 0, "pct": 5, "read": 25, "reset": true})
	if _, l = c.do("GET", "/api/lessons/"+itoa(lessonID), nil); l["readPct"] != 25.0 {
		t.Fatalf("reset readPct: %v", l["readPct"])
	}

	// Bookmarks come back in reading order and can be deleted.
	c.do("POST", "/api/lessons/"+itoa(lessonID)+"/bookmarks", map[string]any{"block": 1, "offset": 0.4, "label": "Later"})
	_, bm := c.do("POST", "/api/lessons/"+itoa(lessonID)+"/bookmarks", map[string]any{"block": 0, "offset": 2.5, "label": "Earlier"})
	if bm["offset"] != 1.0 {
		t.Fatalf("bookmark offset not clamped: %v", bm)
	}
	_, bl := c.do("GET", "/api/lessons/"+itoa(lessonID)+"/bookmarks", nil)
	if s := mustJSON(bl["list"]); strings.Index(s, "Earlier") > strings.Index(s, "Later") || strings.Index(s, "Earlier") < 0 {
		t.Fatalf("bookmarks order: %s", s)
	}
	if code, _ := c.do("DELETE", "/api/bookmarks/"+itoa(int64(bm["id"].(float64))), nil); code != 200 {
		t.Fatalf("delete bookmark: %d", code)
	}
	if _, bl = c.do("GET", "/api/lessons/"+itoa(lessonID)+"/bookmarks", nil); strings.Contains(mustJSON(bl["list"]), "Earlier") {
		t.Fatal("bookmark not deleted")
	}

	// Grades: one submission per quiz/exam; final once every assessment is taken.
	if code, _ := c.do("POST", "/api/lessons/"+itoa(quizID)+"/attempts", map[string]any{"score": 8, "maxScore": 10}); code != 200 {
		t.Fatalf("submit quiz: %d", code)
	}
	if code, _ := c.do("POST", "/api/lessons/"+itoa(quizID)+"/attempts", map[string]any{"score": 10, "maxScore": 10}); code != 409 {
		t.Fatalf("second quiz submission should be rejected, got %d", code)
	}
	if code, _ := c.do("POST", "/api/lessons/"+itoa(quizID)+"/generate", map[string]any{"force": true}); code != 409 {
		t.Fatalf("regenerating a submitted quiz should be rejected, got %d", code)
	}
	_, cr := c.do("GET", "/api/courses/"+itoa(id), nil)
	g := cr["grade"].(map[string]any)
	if g["final"] != false || g["percent"] != 80.0 || g["letter"] != "B-" {
		t.Fatalf("in-progress grade: %v", g)
	}
	c.do("POST", "/api/lessons/"+itoa(examID)+"/attempts", map[string]any{"score": 9, "maxScore": 10})
	_, cr = c.do("GET", "/api/courses/"+itoa(id), nil)
	g = cr["grade"].(map[string]any)
	// quizzes 80 (weight 40) + final 90 (weight 35) → (3200 + 3150) / 75 = 84.7 → B
	if g["final"] != true || g["percent"] != 84.7 || g["letter"] != "B" || g["forCredit"] != true {
		t.Fatalf("final grade: %v", g)
	}
	_, tr := c.do("GET", "/api/transcript", nil)
	if tr["gpa"] == nil || !strings.Contains(mustJSON(tr["courses"]), "API test course") {
		t.Fatalf("transcript: %v", tr)
	}

	// The code runner is reachable through the API.
	if runner.Languages()["python"] {
		_, run := c.do("POST", "/api/run", map[string]string{"language": "python", "code": "print(input()[::-1])", "stdin": "abc"})
		if got := run["run"].(map[string]any)["stdout"]; strings.TrimSpace(got.(string)) != "cba" {
			t.Fatalf("run: %v", run)
		}
	}

	// "Ask about this" threads hang under a lesson section and stay out of the main chat list.
	code, th := c.do("POST", "/api/chat/threads", map[string]any{"lessonId": lessonID, "anchor": "b0s1", "title": "Section", "section": "## Section\ntext"})
	if code != 200 || th["anchor"] != "b0s1" {
		t.Fatalf("create section thread: %d %v", code, th)
	}
	defer st.DeleteThread(ctx, int64(th["id"].(float64)))
	if code, _ := c.do("POST", "/api/chat/threads", map[string]any{"anchor": "b0s1"}); code != 400 {
		t.Fatalf("section thread without a lesson: %d", code)
	}
	_, lt := c.do("GET", "/api/lessons/"+itoa(lessonID)+"/threads", nil)
	if s := mustJSON(lt["list"]); !strings.Contains(s, `"anchor":"b0s1"`) || !strings.Contains(s, `"messages":[]`) {
		t.Fatalf("lesson threads: %s", s)
	}
	_, all := c.do("GET", "/api/chat/threads", nil)
	if strings.Contains(mustJSON(all["list"]), `"anchor":"b0s1"`) {
		t.Fatal("section thread leaked into the main chat list")
	}

	// Notes: create, list per lesson, search, edit, export, delete.
	if code, _ := c.do("POST", "/api/notes", map[string]any{"lessonId": lessonID, "body": "   "}); code != 400 {
		t.Fatalf("empty note: %d", code)
	}
	code, note := c.do("POST", "/api/notes", map[string]any{"lessonId": lessonID, "anchor": "b0s1", "heading": "Kernels", "quote": "ker T", "body": "The kernel is a **subspace**"})
	if code != 200 {
		t.Fatalf("create note: %d %v", code, note)
	}
	noteID := itoa(int64(note["id"].(float64)))
	if _, ln := c.do("GET", "/api/lessons/"+itoa(lessonID)+"/notes", nil); !strings.Contains(mustJSON(ln["list"]), "subspace") {
		t.Fatalf("lesson notes: %v", ln)
	}
	if _, hit := c.do("GET", "/api/notes?q=SUBSPACE", nil); !strings.Contains(mustJSON(hit["list"]), `"courseTitle":"API test course"`) {
		t.Fatalf("note search: %v", hit)
	}
	if _, miss := c.do("GET", "/api/notes?q=zzz-no-match", nil); mustJSON(miss["list"]) != "[]" {
		t.Fatalf("note search should miss: %v", miss)
	}
	if code, up := c.do("PUT", "/api/notes/"+noteID, map[string]string{"body": "edited note"}); code != 200 || up["body"] != "edited note" {
		t.Fatalf("edit note: %d %v", code, up)
	}
	if _, exp := c.do("GET", "/api/notes/export", nil); !strings.Contains(exp["body"].(string), "## ") ||
		!strings.Contains(exp["body"].(string), "### L1") || !strings.Contains(exp["body"].(string), "> ker T") || !strings.Contains(exp["body"].(string), "edited note") {
		t.Fatalf("export: %v", exp["body"])
	}
	if code, _ := c.do("DELETE", "/api/notes/"+noteID, nil); code != 200 {
		t.Fatalf("delete note: %d", code)
	}

	// Error log endpoints work.
	if code, _ := c.do("GET", "/api/errors", nil); code != 200 {
		t.Fatalf("errors list: %d", code)
	}
}

func itoa(n int64) string   { b, _ := json.Marshal(n); return string(b) }
func mustJSON(v any) string { b, _ := json.Marshal(v); return string(b) }
