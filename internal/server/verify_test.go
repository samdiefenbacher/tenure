package server

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/samdiefenbacher/tenure/internal/ai"
)

// scripted answers the solver and reviewer calls with canned replies, in order.
type scripted struct {
	solves, reviews []string
	calls           []string
}

func (s *scripted) Name() string  { return "fake" }
func (s *scripted) Model() string { return "fake-1" }
func (s *scripted) Stream(_ context.Context, system string, msgs []ai.Msg, _ int, _ func(string)) (string, error) {
	var out string
	switch {
	case strings.HasPrefix(system, ai.SolverSystem):
		out, s.solves = s.solves[0], s.solves[1:]
		s.calls = append(s.calls, "solve")
		if strings.Contains(msgs[0].Content, "2,4,5,8") && strings.Contains(msgs[0].Content, "Answer key") {
			panic("the solver must never see answer keys")
		}
	case strings.HasPrefix(system, ai.ReviewerSystem):
		out, s.reviews = s.reviews[0], s.reviews[1:]
		s.calls = append(s.calls, "review")
	}
	return out, nil
}

func lessonWith(blocks string) map[string]any {
	var c map[string]any
	if err := json.Unmarshal([]byte(`{"blocks":`+blocks+`}`), &c); err != nil {
		panic(err)
	}
	return c
}

// The bug from the screenshot: the key marked {2,4,8} while the explanation worked out {2,4,5,8}.
const wrongKey = `[
 {"type":"markdown","md":"Set difference removes elements."},
 {"type":"mcq","id":"q2","question":"U = {1..8}, A = {1,2,5,8}, B = {2,3,4}, C = {1,3,6}. What is (A ∪ B) \\ C?",
  "options":["{1,2,3,4,5,8}","{2,4,5,8}","{1,2,4,5,8}","{2,4,8}","{2,5,8}"],
  "explanation":"... re-check: {1,2,3,4,5,8} minus {1,3,6} = {2,4,5,8}. Option {2,4,8} mistakenly omits 5.","answer":[3],"points":1},
 {"type":"math","id":"q3","question":"How many subsets does a 5-element set have?","solution":"2^5","answer":"32","points":2}
]`

func TestVerifyFixesWrongKey(t *testing.T) {
	p := &scripted{
		solves: []string{
			`{"answers":[{"id":"q2","work":"…","choice":["B"]},{"id":"q3","work":"2^5","answer":"2^5"}]}`,
			`{"answers":[{"id":"q2","work":"…","choice":["B"]}]}`,
		},
		reviews: []string{`{"reviews":[
			{"id":"q2","verdict":"fix","issues":"key marks D but the answer is B","replacement":{"type":"mcq","question":"U = {1..8}, A = {1,2,5,8}, B = {2,3,4}, C = {1,3,6}. What is (A ∪ B) \\ C?",
			 "options":["{1,2,3,4,5,8}","{2,4,5,8}","{1,2,4,5,8}","{2,4,8}"],"explanation":"A ∪ B = {1,2,3,4,5,8}; removing 1 and 3 leaves {2,4,5,8}.","answer":[1]}},
			{"id":"q3","verdict":"ok","issues":""}],"proseFixes":[]}`},
	}
	c := lessonWith(wrongKey)
	if err := verifyContent(context.Background(), p, verifyInfo{"Discrete Math", "intermediate", "lesson"}, c); err != nil {
		t.Fatal(err)
	}
	q := blockByID(c["blocks"].([]any), "q2")
	if q == nil || intSet(q["answer"])[0] != 1 || q["points"] != float64(1) {
		t.Fatalf("q2 should be replaced with the corrected key and keep its points, got %v", q)
	}
	v := c["verification"].(*Verification)
	if v.Fixed != 1 || v.Dropped != 0 || v.Checked != 2 {
		t.Fatalf("verification = %+v", v)
	}
	if strings.Join(p.calls, ",") != "solve,review,solve" {
		t.Fatalf("calls = %v", p.calls)
	}
}

func TestVerifyDropsWhatTheRecheckRejects(t *testing.T) {
	p := &scripted{
		solves: []string{
			`{"answers":[{"id":"q2","work":"…","choice":["B"]},{"id":"q3","work":"","answer":"31"}]}`,
			// the editor wrongly backed both keys; the second blind solve still disagrees, so both go
			`{"answers":[{"id":"q2","work":"…","choice":["B"]},{"id":"q3","work":"","answer":"31"}]}`,
		},
		reviews: []string{`{"reviews":[{"id":"q2","verdict":"ok"},{"id":"q3","verdict":"ok"}]}`},
	}
	c := lessonWith(wrongKey)
	if err := verifyContent(context.Background(), p, verifyInfo{"Discrete Math", "intermediate", "lesson"}, c); err != nil {
		t.Fatal(err)
	}
	if got := questionIDs(c["blocks"].([]any)); len(got) != 0 {
		t.Fatalf("both contested questions should be dropped, left %v", got)
	}
}

func TestVerifyKeepsAgreedQuestionsWithoutRecheck(t *testing.T) {
	p := &scripted{
		solves:  []string{`{"answers":[{"id":"q3","work":"","answer":"2^5"}]}`},
		reviews: []string{`{"reviews":[{"id":"q3","verdict":"ok"}],"proseFixes":[{"find":"removes elements","replace":"removes the elements of the second set","why":"clarity"}]}`},
	}
	c := lessonWith(`[{"type":"markdown","md":"Set difference removes elements."},
		{"type":"math","id":"q3","question":"How many subsets does a 5-element set have?","solution":"2^5","answer":"32"}]`)
	if err := verifyContent(context.Background(), p, verifyInfo{"Discrete Math", "intermediate", "lesson"}, c); err != nil {
		t.Fatal(err)
	}
	blocks := c["blocks"].([]any)
	if len(questionIDs(blocks)) != 1 || len(p.calls) != 2 {
		t.Fatalf("an agreed question needs no recheck: ids=%v calls=%v", questionIDs(blocks), p.calls)
	}
	if md := blocks[0].(map[string]any)["md"]; md != "Set difference removes the elements of the second set." {
		t.Fatalf("prose fix not applied: %v", md)
	}
}

func TestStudentViewHidesKeys(t *testing.T) {
	v := studentView(lessonWith(wrongKey)["blocks"].([]any))
	for _, leak := range []string{"re-check", "mistakenly", "2^5", `"answer"`} {
		if strings.Contains(v, leak) {
			t.Errorf("student view leaks %q:\n%s", leak, v)
		}
	}
	if !strings.Contains(v, "B. {2,4,5,8}") {
		t.Errorf("options should be lettered:\n%s", v)
	}
}

func TestStructuralProblems(t *testing.T) {
	bad := []string{
		`{"type":"math","question":"Which set is A ∩ B?","answer":"{1,2}"}`,
		`{"type":"mcq","question":"?","options":["a","b","c"],"answer":[5],"explanation":"x"}`,
		`{"type":"mcq","question":"?","options":["a","a","c"],"answer":[0],"explanation":"x"}`,
		`{"type":"math","question":"?","answer":"(2+"}`,
	}
	for _, b := range bad {
		var m map[string]any
		json.Unmarshal([]byte(b), &m)
		if len(structuralProblems(m)) == 0 {
			t.Errorf("expected a problem with %s", b)
		}
	}
}
