package ai

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestExtractJSON(t *testing.T) {
	body := `{"blocks":[{"type":"markdown","md":"Read it like an API:\n` + "```python" + `\nS = {i for i in range(5)}\n` + "```" + `\n"}]}`
	cases := map[string]string{
		"bare object with fenced code inside strings": body,
		"wrapped in a json fence":                     "```json\n" + body + "\n```",
		"prose around a fence":                        "Here it is:\n```json\n" + body + "\n```\nEnjoy.",
		"prose around a bare object":                  "Sure! " + body + " Done.",
	}
	for name, in := range cases {
		var v map[string]any
		if err := json.Unmarshal([]byte(ExtractJSON(in)), &v); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// Lessons get the lesson-plan structure, the prose style guide and a length target scaled to their minutes.
func TestLessonPromptStructure(t *testing.T) {
	p := LessonPrompt(LessonInput{CourseTitle: "C", Kind: "lesson", Title: "T", Minutes: 25})
	for _, want := range []string{"## What you'll learn", "Common misconceptions", "## Summary", "about 2500 words", "full paragraphs of 3-6 sentences"} {
		if !strings.Contains(p, want) {
			t.Errorf("lesson prompt missing %q", want)
		}
	}
	if q := LessonPrompt(LessonInput{Kind: "quiz", Minutes: 20}); strings.Contains(q, "What you'll learn") {
		t.Error("quiz prompt should not use the lesson structure")
	}
}
