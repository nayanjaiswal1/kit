package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
)

const anthropicAPIURL = "https://api.anthropic.com/v1/messages"
const anthropicCountTokensURL = anthropicAPIURL + "/count_tokens"
const anthropicVersion = "2023-06-01"

const anthropicThinkingRoom = 4096

var anthropicGeneration = regexp.MustCompile(`^claude-[a-z]+-(\d+)(?:-|$)`)

func anthropicThinks(model string) bool {
	m := anthropicGeneration.FindStringSubmatch(model)
	if m == nil {
		return false
	}
	major, err := strconv.Atoi(m[1])
	return err == nil && major >= 5
}

type AnthropicProvider struct {
	apiKey string
	model  string
	client *http.Client
}

func newAnthropicProvider(apiKey, model string) *AnthropicProvider {
	if model == "" {
		model = "claude-sonnet-4-6"
	}
	return &AnthropicProvider{
		apiKey: apiKey,
		model:  model,
		client: &http.Client{Timeout: llmHTTPTimeout},
	}
}

func (p *AnthropicProvider) Available() bool {
	return p.apiKey != ""
}

type anthropicMessage struct {
	Role    string `json:"role"`
	Content any    `json:"content"`
}

type anthropicContentBlock struct {
	Type   string                `json:"type"`
	Text   string                `json:"text,omitempty"`
	Source *anthropicImageSource `json:"source,omitempty"`
}

type anthropicImageSource struct {
	Type      string `json:"type"`
	MediaType string `json:"media_type"`
	Data      string `json:"data"`
}

type anthropicRequest struct {
	Model        string                 `json:"model"`
	MaxTokens    int                    `json:"max_tokens"`
	System       string                 `json:"system,omitempty"`
	Messages     []anthropicMessage     `json:"messages"`
	OutputConfig *anthropicOutputConfig `json:"output_config,omitempty"`
}

type anthropicOutputConfig struct {
	Effort string `json:"effort"`
}

type anthropicResponse struct {
	Content []struct {
		Text string `json:"text"`
		Type string `json:"type"`
	} `json:"content"`
	Model string `json:"model"`
	Usage struct {
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
	} `json:"usage"`
	Error *struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	} `json:"error"`
}

func (p *AnthropicProvider) Complete(ctx context.Context, req CompletionRequest) (CompletionResponse, error) {
	maxTokens := req.MaxTokens
	if maxTokens <= 0 {
		maxTokens = 2048
	}

	system := req.SystemPrompt
	if req.JSONMode {
		system += "\n\nYou must respond with valid JSON only. Do not include markdown code blocks or any text outside the JSON."
	}

	var content any = req.UserPrompt
	if req.Image != nil {
		content = []anthropicContentBlock{
			{Type: "image", Source: &anthropicImageSource{Type: "base64", MediaType: req.Image.MediaType, Data: req.Image.Base64}},
			{Type: "text", Text: req.UserPrompt},
		}
	}

	body := anthropicRequest{
		Model:     p.model,
		MaxTokens: maxTokens,
		System:    system,
		Messages: []anthropicMessage{
			{Role: "user", Content: content},
		},
	}
	if anthropicThinks(p.model) {
		body.MaxTokens += anthropicThinkingRoom
		body.OutputConfig = &anthropicOutputConfig{Effort: "low"}
	}

	raw, err := json.Marshal(body)
	if err != nil {
		return CompletionResponse{}, fmt.Errorf("ai: anthropic marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, anthropicAPIURL, bytes.NewReader(raw))
	if err != nil {
		return CompletionResponse{}, fmt.Errorf("ai: anthropic build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", p.apiKey)
	httpReq.Header.Set("anthropic-version", anthropicVersion)

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return CompletionResponse{}, fmt.Errorf("ai: anthropic request: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return CompletionResponse{}, fmt.Errorf("ai: anthropic read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return CompletionResponse{}, fmt.Errorf("ai: anthropic: %w", newAPIError(resp, respBytes))
	}

	var ar anthropicResponse
	if err := json.Unmarshal(respBytes, &ar); err != nil {
		return CompletionResponse{}, fmt.Errorf("ai: anthropic parse response: %w", err)
	}

	if ar.Error != nil {
		return CompletionResponse{}, fmt.Errorf("ai: anthropic api error [%s]: %s", ar.Error.Type, ar.Error.Message)
	}

	var text strings.Builder
	for _, block := range ar.Content {
		if block.Type == "text" {
			text.WriteString(block.Text)
		}
	}
	if text.Len() == 0 {
		return CompletionResponse{}, fmt.Errorf("ai: anthropic empty response")
	}

	return CompletionResponse{
		Content: text.String(),
		Model:   ar.Model,
		Usage: UsageStats{
			InputTokens:  ar.Usage.InputTokens,
			OutputTokens: ar.Usage.OutputTokens,
		},
	}, nil
}

type anthropicCountRequest struct {
	Model    string             `json:"model"`
	System   string             `json:"system,omitempty"`
	Messages []anthropicMessage `json:"messages"`
}

type anthropicCountResponse struct {
	InputTokens int `json:"input_tokens"`
	Error       *struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	} `json:"error"`
}

func (p *AnthropicProvider) CountTokens(ctx context.Context, req CompletionRequest) (int, error) {
	raw, err := json.Marshal(anthropicCountRequest{
		Model:    p.model,
		System:   req.SystemPrompt,
		Messages: []anthropicMessage{{Role: "user", Content: req.UserPrompt}},
	})
	if err != nil {
		return 0, fmt.Errorf("ai: anthropic count tokens: marshal: %w", err)
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, anthropicCountTokensURL, bytes.NewReader(raw))
	if err != nil {
		return 0, fmt.Errorf("ai: anthropic count tokens: build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", p.apiKey)
	httpReq.Header.Set("anthropic-version", anthropicVersion)

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return 0, fmt.Errorf("ai: anthropic count tokens: request: %w", err)
	}
	defer resp.Body.Close()
	var cr anthropicCountResponse
	if err := json.NewDecoder(resp.Body).Decode(&cr); err != nil {
		return 0, fmt.Errorf("ai: anthropic count tokens: parse response: %w", err)
	}
	if cr.Error != nil {
		return 0, fmt.Errorf("ai: anthropic count tokens: api error [%s]: %s", cr.Error.Type, cr.Error.Message)
	}
	return cr.InputTokens, nil
}
