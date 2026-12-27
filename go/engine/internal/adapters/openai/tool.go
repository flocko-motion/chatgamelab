package openai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"engine/internal/adapters"
)

// Tool is one single-shot text call. The observer's classifier runs on it, and
// so would a rephrase or a translation — the role is the prompt, not the type.
type Tool struct {
	keys   adapters.KeyFunc
	model  string
	client *http.Client
}

func NewTool(keys adapters.KeyFunc, model string) *Tool {
	return &Tool{
		keys:  keys,
		model: model,
		// The observer runs concurrently with speech, so its latency is hidden
		// only while it stays well under one spoken utterance.
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

func (t *Tool) Query(ctx context.Context, system, user string) (string, adapters.Usage, error) {
	return t.query(ctx, system, user, nil, "")
}

// QueryEffort says how hard this one call thinks; without it, the model's
// own default applies.
func (t *Tool) QueryEffort(ctx context.Context, system, user string, effort adapters.Effort) (string, adapters.Usage, error) {
	return t.query(ctx, system, user, nil, effort)
}

// QueryImage shows the model a picture after the user's words, and asks for
// JSON of the schema.
func (t *Tool) QueryImage(ctx context.Context, system, user string, image []byte, schema adapters.Schema) (string, adapters.Usage, error) {
	input := []map[string]any{{
		"role": "user",
		"content": []map[string]any{
			{"type": "input_text", "text": user},
			{"type": "input_image", "image_url": adapters.DataURL(image)},
		},
	}}
	return t.query(ctx, system, input, &schema, "")
}

// QuerySchema asks for JSON of the schema, which the Responses API holds the
// model to in strict mode.
func (t *Tool) QuerySchema(ctx context.Context, system, user string, schema adapters.Schema) (string, adapters.Usage, error) {
	return t.query(ctx, system, user, &schema, "")
}

// query sends one input: plain words, or a list of messages with parts.
func (t *Tool) query(ctx context.Context, system string, user any, schema *adapters.Schema, effort adapters.Effort) (string, adapters.Usage, error) {
	var used adapters.Usage

	key, err := t.keys(ctx)
	if err != nil {
		return "", used, fmt.Errorf("resolve api key: %w", err)
	}

	request := map[string]any{
		"model":        t.model,
		"instructions": system,
		"input":        user,
	}
	if schema != nil {
		request["text"] = map[string]any{"format": format(schema)}
	}
	if effort != "" {
		request["reasoning"] = map[string]any{"effort": string(effort)}
	}
	body, err := json.Marshal(request)
	if err != nil {
		return "", used, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, ResponsesURL, bytes.NewReader(body))
	if err != nil {
		return "", used, err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")

	resp, err := t.client.Do(req)
	if err != nil {
		return "", used, adapters.Transient("responses api", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", used, adapters.StatusError("responses api", resp, "")
	}

	var out struct {
		Output []struct {
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
		} `json:"output"`
		Usage struct {
			InputTokens        int64 `json:"input_tokens"`
			OutputTokens       int64 `json:"output_tokens"`
			InputTokensDetails struct {
				CachedTokens int64 `json:"cached_tokens"`
			} `json:"input_tokens_details"`
		} `json:"usage"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", used, adapters.Transient("responses api", err)
	}

	cached := out.Usage.InputTokensDetails.CachedTokens
	used = adapters.Usage{
		Model: t.model,
		// Cached input is priced separately, so it is reported separately
		// rather than folded into the input total.
		InputTokens:       out.Usage.InputTokens - cached,
		CachedInputTokens: cached,
		OutputTokens:      out.Usage.OutputTokens,
	}

	for _, o := range out.Output {
		for _, c := range o.Content {
			if c.Text != "" {
				return c.Text, used, nil
			}
		}
	}
	return "", used, adapters.BadReply("responses api", "empty output")
}
