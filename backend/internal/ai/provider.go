package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Provider is the AI adapter boundary. Provider API keys stay server-side.
type Provider interface {
	Name() string
	Chat(ctx context.Context, modelIdentifier string, messages []Message) (content string, inputTokens, outputTokens int, err error)
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

func EstimateTokens(messages []Message) int {
	// Rough estimate: ~4 chars per token, minimum 1 per message.
	n := 0
	for _, m := range messages {
		n += len(m.Content)/4 + 1
	}
	if n < 1 {
		n = 1
	}
	return n
}

// ---------- Mock provider (default) ----------
type MockProvider struct{}

func (MockProvider) Name() string { return "mock" }
func (MockProvider) Chat(ctx context.Context, modelIdentifier string, messages []Message) (string, int, int, error) {
	in := EstimateTokens(messages)
	last := ""
	for i := len(messages) - 1; i >= 0; i-- {
		if messages[i].Role == "user" {
			last = messages[i].Content
			break
		}
	}
	if last == "" {
		last = "hello"
	}
	if len(last) > 200 {
		last = last[:200]
	}
	content := fmt.Sprintf("[MOCK %s] Summary of your request: %q. This is a deterministic mock response from Nexora Mock AI; configure OPENAI_API_KEY to use a real provider. No real model was called.", modelIdentifier, last)
	out := len(content)/4 + 1
	return content, in, out, nil
}

// ---------- OpenAI-compatible provider ----------
type OpenAIProvider struct {
	BaseURL string
	APIKey  string
	Client  *http.Client
}

func NewOpenAI(baseURL, apiKey string) *OpenAIProvider {
	return &OpenAIProvider{BaseURL: strings.TrimSuffix(baseURL, "/"), APIKey: apiKey, Client: &http.Client{Timeout: 60 * time.Second}}
}
func (p *OpenAIProvider) Name() string { return "openai_compatible" }
func (p *OpenAIProvider) Chat(ctx context.Context, modelIdentifier string, messages []Message) (string, int, int, error) {
	body, _ := json.Marshal(map[string]interface{}{"model": modelIdentifier, "messages": messages, "stream": false})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.BaseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", 0, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+p.APIKey)
	resp, err := p.Client.Do(req)
	if err != nil {
		return "", 0, 0, fmt.Errorf("ai provider request failed: %w", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", 0, 0, fmt.Errorf("ai provider returned %d: %s", resp.StatusCode, string(raw))
	}
	var parsed struct {
		Choices []struct {
			Message Message `json:"message"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", 0, 0, err
	}
	if len(parsed.Choices) == 0 {
		return "", 0, 0, fmt.Errorf("ai provider returned no choices")
	}
	in, out := parsed.Usage.PromptTokens, parsed.Usage.CompletionTokens
	if in == 0 {
		in = EstimateTokens(messages)
	}
	if out == 0 {
		out = len(parsed.Choices[0].Message.Content)/4 + 1
	}
	return parsed.Choices[0].Message.Content, in, out, nil
}
