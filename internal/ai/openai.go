package ai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// OpenAI talks to the Responses API (GPT / Codex models).
type OpenAI struct {
	key   string
	model string
}

func (o *OpenAI) Name() string  { return "openai" }
func (o *OpenAI) Model() string { return o.model }

func (o *OpenAI) Stream(ctx context.Context, system string, msgs []Msg, maxTokens int, onDelta func(string)) (string, error) {
	type inMsg struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}
	input := make([]inMsg, 0, len(msgs))
	for _, m := range msgs {
		input = append(input, inMsg{Role: m.Role, Content: m.Content})
	}
	body, _ := json.Marshal(map[string]any{
		"model":             o.model,
		"instructions":      system,
		"input":             input,
		"max_output_tokens": maxTokens,
		"stream":            true,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.openai.com/v1/responses", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+o.key)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return "", fmt.Errorf("openai API %d: %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}

	var sb strings.Builder
	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 1024*1024), 16*1024*1024)
	for sc.Scan() {
		line := sc.Text()
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "[DONE]" {
			break
		}
		var ev struct {
			Type     string `json:"type"`
			Delta    string `json:"delta"`
			Message  string `json:"message"`
			Response struct {
				Error *struct {
					Message string `json:"message"`
				} `json:"error"`
				IncompleteDetails *struct {
					Reason string `json:"reason"`
				} `json:"incomplete_details"`
			} `json:"response"`
		}
		if json.Unmarshal([]byte(data), &ev) != nil {
			continue
		}
		switch ev.Type {
		case "response.output_text.delta":
			sb.WriteString(ev.Delta)
			if onDelta != nil {
				onDelta(ev.Delta)
			}
		case "response.failed":
			msg := "response failed"
			if ev.Response.Error != nil {
				msg = ev.Response.Error.Message
			}
			return sb.String(), fmt.Errorf("openai: %s", msg)
		case "error":
			return sb.String(), fmt.Errorf("openai: %s", ev.Message)
		case "response.incomplete":
			reason := "unknown"
			if ev.Response.IncompleteDetails != nil {
				reason = ev.Response.IncompleteDetails.Reason
			}
			if reason == "max_output_tokens" {
				return sb.String(), fmt.Errorf("%w (max_output_tokens %d)", ErrTruncated, maxTokens)
			}
			return sb.String(), fmt.Errorf("openai: response incomplete (%s)", reason)
		}
	}
	return sb.String(), sc.Err()
}
