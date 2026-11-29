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

// CompleteJSON asks for JSON, extracts it, and retries once with the parse error if it's malformed.
func CompleteJSON(ctx context.Context, p Provider, system, prompt string, maxTokens int, out any) error {
	system += "\n\nRespond with a single JSON object and nothing else — no prose, no markdown fences."
	msgs := []Msg{{Role: "user", Content: prompt}}
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		text, err := p.Stream(ctx, system, msgs, maxTokens, nil)
		if err != nil {
			return err
		}
		raw := ExtractJSON(text)
		if err := json.Unmarshal([]byte(raw), out); err == nil {
			return nil
		} else {
			lastErr = err
		}
		msgs = append(msgs, Msg{Role: "assistant", Content: text},
			Msg{Role: "user", Content: fmt.Sprintf("That was not valid JSON (%v). Reply again with ONLY the complete, valid JSON object.", lastErr)})
	}
	return fmt.Errorf("model returned invalid JSON: %w", lastErr)
}

// ExtractJSON strips code fences / surrounding prose and returns the outermost {...}.
func ExtractJSON(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.Index(s, "```"); i >= 0 {
		rest := s[i+3:]
		if nl := strings.IndexByte(rest, '\n'); nl >= 0 {
			rest = rest[nl+1:]
		}
		if j := strings.LastIndex(rest, "```"); j >= 0 {
			s = strings.TrimSpace(rest[:j])
		}
	}
	start := strings.IndexByte(s, '{')
	end := strings.LastIndexByte(s, '}')
	if start >= 0 && end > start {
		return s[start : end+1]
	}
	return s
}
