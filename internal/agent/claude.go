package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	claudeEndpoint = "https://api.anthropic.com/v1/messages"
	claudeVersion  = "2023-06-01"
	defaultModel   = "claude-sonnet-4-6"
)

type Claude struct {
	apiKey string
	client *http.Client
}

func NewClaude(apiKey string) *Claude {
	return &Claude{
		apiKey: apiKey,
		client: &http.Client{Timeout: 90 * time.Second},
	}
}

type contentBlock struct {
	Type         string            `json:"type"`
	Text         string            `json:"text,omitempty"`
	CacheControl *cacheControlMark `json:"cache_control,omitempty"`
}

type cacheControlMark struct {
	Type string `json:"type"`
}

type systemBlock struct {
	Type         string            `json:"type"`
	Text         string            `json:"text"`
	CacheControl *cacheControlMark `json:"cache_control,omitempty"`
}

type message struct {
	Role    string         `json:"role"`
	Content []contentBlock `json:"content"`
}

type request struct {
	Model     string        `json:"model"`
	MaxTokens int           `json:"max_tokens"`
	System    []systemBlock `json:"system,omitempty"`
	Messages  []message     `json:"messages"`
}

type response struct {
	ID      string         `json:"id"`
	Content []contentBlock `json:"content"`
	Usage   struct {
		InputTokens         int `json:"input_tokens"`
		OutputTokens        int `json:"output_tokens"`
		CacheReadInputTokens int `json:"cache_read_input_tokens"`
	} `json:"usage"`
	Error *struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

type CompleteResult struct {
	Text         string
	InputTokens  int
	OutputTokens int
	CacheRead    int
}

// Complete sends a message to Claude with an optional cacheable system prompt.
// The system prompt is marked with cache_control to enable prompt caching (up to ~90% cheaper on reuse).
func (c *Claude) Complete(ctx context.Context, systemPrompt, userPrompt string) (*CompleteResult, error) {
	return c.CompleteWithModel(ctx, defaultModel, systemPrompt, userPrompt, 2048)
}

func (c *Claude) CompleteWithModel(ctx context.Context, model, systemPrompt, userPrompt string, maxTokens int) (*CompleteResult, error) {
	if model == "" {
		model = defaultModel
	}
	if maxTokens <= 0 {
		maxTokens = 2048
	}

	reqBody := request{
		Model:     model,
		MaxTokens: maxTokens,
		System: []systemBlock{{
			Type:         "text",
			Text:         systemPrompt,
			CacheControl: &cacheControlMark{Type: "ephemeral"},
		}},
		Messages: []message{{
			Role: "user",
			Content: []contentBlock{{
				Type: "text",
				Text: userPrompt,
			}},
		}},
	}

	payload, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, claudeEndpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", c.apiKey)
	httpReq.Header.Set("anthropic-version", claudeVersion)

	resp, err := c.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var parsed response
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, fmt.Errorf("claude: decode response: %w (raw: %s)", err, truncate(string(raw), 500))
	}
	if resp.StatusCode >= 400 || parsed.Error != nil {
		msg := "unknown"
		if parsed.Error != nil {
			msg = parsed.Error.Message
		}
		return nil, fmt.Errorf("claude: status %d: %s", resp.StatusCode, msg)
	}

	var text string
	for _, b := range parsed.Content {
		if b.Type == "text" {
			text += b.Text
		}
	}

	return &CompleteResult{
		Text:         text,
		InputTokens:  parsed.Usage.InputTokens,
		OutputTokens: parsed.Usage.OutputTokens,
		CacheRead:    parsed.Usage.CacheReadInputTokens,
	}, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
