// Package ai wraps the two model providers (Claude and OpenAI/Codex) behind one interface.
package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

type Msg struct {
	Role    string `json:"role"` // user | assistant
	Content string `json:"content"`
}

// Provider streams a reply. onDelta may be nil.
type Provider interface {
	Name() string
	Model() string
	Stream(ctx context.Context, system string, msgs []Msg, maxTokens int, onDelta func(string)) (string, error)
}

var ErrNoKey = errors.New("no API key configured for this provider — add one in Settings")

// Keys resolves API keys and models at call time so Settings changes apply without a restart.
type Keys func() (anthropicKey, openaiKey, claudeModel, openaiModel string)

type Registry struct{ keys Keys }

func NewRegistry(k Keys) *Registry { return &Registry{keys: k} }

func (r *Registry) Get(name string) (Provider, error) {
	ak, ok, cm, om := r.keys()
	switch name {
	case "openai", "codex", "gpt":
		if ok == "" {
			return nil, ErrNoKey
		}
		return &OpenAI{key: ok, model: om}, nil
	default:
		if ak == "" {
			if ok != "" { // fall back to whichever provider is configured
				return &OpenAI{key: ok, model: om}, nil
			}
			return nil, ErrNoKey
		}
		return &Claude{key: ak, model: cm}, nil
	}
}

func (r *Registry) Available() map[string]bool {
	ak, ok, _, _ := r.keys()
	return map[string]bool{"claude": ak != "", "openai": ok != ""}
}

// Complete is a non-streaming convenience.
func Complete(ctx context.Context, p Provider, system, prompt string, maxTokens int) (string, error) {
	return p.Stream(ctx, system, []Msg{{Role: "user", Content: prompt}}, maxTokens, nil)
}

// ErrTruncated means the reply hit the max_tokens limit; the returned text is incomplete.
var ErrTruncated = errors.New("the reply hit the output token limit and was cut off")

// GenError is a failed structured generation. It carries the raw model output so the failure can be
// diagnosed from the error log.
type GenError struct {
	Provider, Model string
	Err             error
	Outputs         []string // raw reply of each attempt
}

func (e *GenError) Error() string { return e.Err.Error() }
func (e *GenError) Unwrap() error { return e.Err }

// Raw joins every attempt's output for logging.
func (e *GenError) Raw() string {
	var b strings.Builder
	for i, o := range e.Outputs {
		fmt.Fprintf(&b, "===== attempt %d (%d chars) =====\n%s\n", i+1, len(o), o)
	}
	return b.String()
}

// CompleteJSON asks for JSON, extracts it, and retries once with the parse error if it's malformed.
func CompleteJSON(ctx context.Context, p Provider, system, prompt string, maxTokens int, out any) error {
	system += "\n\nRespond with a single JSON object and nothing else — no prose, no markdown fences."
	msgs := []Msg{{Role: "user", Content: prompt}}
	ge := &GenError{Provider: p.Name(), Model: p.Model()}
	for attempt := 0; attempt < 2; attempt++ {
		text, err := p.Stream(ctx, system, msgs, maxTokens, nil)
		ge.Outputs = append(ge.Outputs, text)
		if err != nil {
			ge.Err = err
			return ge
		}
		perr := json.Unmarshal([]byte(ExtractJSON(text)), out)
		if perr == nil {
			return nil
		}
		ge.Err = fmt.Errorf("model returned invalid JSON: %w", perr)
		msgs = append(msgs, Msg{Role: "assistant", Content: text},
			Msg{Role: "user", Content: fmt.Sprintf("That was not valid JSON (%v). Reply again with ONLY the complete, valid JSON object.", perr)})
	}
	return ge
}

// ExtractJSON returns the JSON object in a reply, tolerating a wrapping code fence or surrounding prose.
// Lesson content itself contains ``` fences inside JSON strings, so a fence only counts as a wrapper
// when the reply starts with one.
func ExtractJSON(s string) string {
	s = strings.TrimSpace(s)
	if json.Valid([]byte(s)) {
		return s
	}
	if strings.HasPrefix(s, "```") {
		rest := s[3:]
		if nl := strings.IndexByte(rest, '\n'); nl >= 0 {
			rest = rest[nl+1:]
		}
		rest = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(rest), "```"))
		if json.Valid([]byte(rest)) {
			return rest
		}
		s = rest
	}
	start := strings.IndexByte(s, '{')
	end := strings.LastIndexByte(s, '}')
	if start >= 0 && end > start {
		return s[start : end+1]
	}
	return s
}
