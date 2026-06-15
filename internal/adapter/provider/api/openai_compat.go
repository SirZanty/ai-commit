package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"ggit/internal/domain"
)

// DashScope (Alibaba) exposes an OpenAI-compatible endpoint, so OpenAI and
// Alibaba share one client that differs only by base URL and key.
const (
	openAIBaseURL  = "https://api.openai.com/v1"
	alibabaBaseURL = "https://dashscope-intl.aliyuncs.com/compatible-mode/v1"
)

// OpenAICompat calls any OpenAI-compatible /chat/completions endpoint.
type OpenAICompat struct {
	name    string
	apiKey  string
	model   string
	baseURL string
	client  *http.Client
}

// NewOpenAI builds the OpenAI provider.
func NewOpenAI(apiKey, model string) *OpenAICompat {
	return newOpenAICompat("openai", apiKey, model, openAIBaseURL)
}

// NewAlibaba builds the Alibaba/Qwen (DashScope) provider.
func NewAlibaba(apiKey, model string) *OpenAICompat {
	return newOpenAICompat("alibaba", apiKey, model, alibabaBaseURL)
}

func newOpenAICompat(name, apiKey, model, baseURL string) *OpenAICompat {
	return &OpenAICompat{
		name:    name,
		apiKey:  apiKey,
		model:   model,
		baseURL: baseURL,
		client:  &http.Client{Timeout: 60 * time.Second},
	}
}

func (o *OpenAICompat) Name() string { return o.name }

func (o *OpenAICompat) Suggest(ctx context.Context, d domain.Diff) (string, error) {
	if o.apiKey == "" {
		return "", fmt.Errorf("%s: API key is not set", o.name)
	}

	payload := map[string]any{
		"model":       o.model,
		"max_tokens":  120,
		"temperature": 0.3,
		"messages": []map[string]any{
			{"role": "system", "content": domain.SystemPrompt},
			{"role": "user", "content": domain.BuildUserPrompt(d)},
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("content-type", "application/json")
	req.Header.Set("authorization", "Bearer "+o.apiKey)

	resp, err := o.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return "", err
	}
	if parsed.Error != nil {
		return "", fmt.Errorf("%s: %s", o.name, parsed.Error.Message)
	}
	if len(parsed.Choices) == 0 {
		return "", fmt.Errorf("%s: empty response (status %d)", o.name, resp.StatusCode)
	}
	return parsed.Choices[0].Message.Content, nil
}
