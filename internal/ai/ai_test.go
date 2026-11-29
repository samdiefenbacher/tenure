package ai

import (
	"encoding/json"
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
