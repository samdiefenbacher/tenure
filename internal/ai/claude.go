package ai

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

type Claude struct {
	key   string
	model string
}

func (c *Claude) Name() string  { return "claude" }
func (c *Claude) Model() string { return c.model }

func (c *Claude) Stream(ctx context.Context, system string, msgs []Msg, maxTokens int, onDelta func(string)) (string, error) {
	client := anthropic.NewClient(option.WithAPIKey(c.key))

	params := anthropic.MessageNewParams{
		Model:     anthropic.Model(c.model),
		MaxTokens: int64(maxTokens),
		System:    []anthropic.TextBlockParam{{Text: system}},
	}
	for _, m := range msgs {
		if m.Role == "assistant" {
			params.Messages = append(params.Messages, anthropic.NewAssistantMessage(anthropic.NewTextBlock(m.Content)))
		} else {
			params.Messages = append(params.Messages, anthropic.NewUserMessage(anthropic.NewTextBlock(m.Content)))
		}
	}

	opts := []option.RequestOption{option.WithJSONSet("output_config.effort", "high")}
	if strings.HasPrefix(c.model, "claude-opus-5") || strings.HasPrefix(c.model, "claude-fable-5") || strings.HasPrefix(c.model, "claude-sonnet-5-5") {
		// Server-side refusal fallback: a declined request is re-served by a fallback model in the same call.
		opts = append(opts,
			option.WithHeaderAdd("anthropic-beta", "server-side-fallback-2026-07-01"),
			option.WithJSONSet("fallbacks", "default"))
	}

	stream := client.Messages.NewStreaming(ctx, params, opts...)
	defer stream.Close()
	message := anthropic.Message{}
	var sb strings.Builder
	for stream.Next() {
		ev := stream.Current()
		if err := message.Accumulate(ev); err != nil {
			return "", err
		}
		if d, ok := ev.AsAny().(anthropic.ContentBlockDeltaEvent); ok {
			if t, ok := d.Delta.AsAny().(anthropic.TextDelta); ok {
				sb.WriteString(t.Text)
				if onDelta != nil {
					onDelta(t.Text)
				}
			}
		}
	}
	if err := stream.Err(); err != nil {
		var apierr *anthropic.Error
		if errors.As(err, &apierr) {
			return sb.String(), fmt.Errorf("claude API %d: %s", apierr.StatusCode, apierr.Error())
		}
		return sb.String(), err
	}
	if message.StopReason == anthropic.StopReasonRefusal {
		return sb.String(), errors.New("claude declined this request")
	}
	if message.StopReason == anthropic.StopReasonMaxTokens {
		return sb.String(), fmt.Errorf("%w (max_tokens %d)", ErrTruncated, maxTokens)
	}
	return sb.String(), nil
}
