package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const defaultGeminiBaseURL = "https://generativelanguage.googleapis.com/v1beta/openai"

type GeminiProvider struct {
	apiKey  string
	model   string
	baseURL string
	client  *http.Client
}

func newGeminiProvider(apiKey, model, baseURL string) *GeminiProvider {
	if model == "" {
		model = "gemini-3.8-flash"
	}
	if baseURL == "" {
		baseURL = defaultGeminiBaseURL
	}
	return &GeminiProvider{
		apiKey:  apiKey,
		model:   model,
		baseURL: strings.TrimRight(baseURL, "/"),
		client:  &http.Client{Timeout: llmHTTPTimeout},
	}
}

func (p *GeminiProvider) Available() bool {
	return p.apiKey != ""
}

type openAIMessage struct {
	Role    string `json:"role"`
	Content any    `json:"content"`
}

type openAIContentPart struct {
	Type     string          `json:"type"`
	Text     string          `json:"text,omitempty"`
	ImageURL *openAIImageURL `json:"image_url,omitempty"`
}

type openAIImageURL struct {
	URL string `json:"url"`
}

type openAIRequest struct {
	Model          string          `json:"model"`
	Messages       []openAIMessage `json:"messages"`
	MaxTokens      int             `json:"max_tokens,omitempty"`
	Temperature    float32         `json:"temperature,omitempty"`
	ResponseFormat *struct {
		Type string `json:"type"`
	} `json:"response_format,omitempty"`
}

type openAIResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Model string `json:"model"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
	} `json:"usage"`
	Error *struct {
		Message string `json:"message"`
		Type    string `json:"type"`
	} `json:"error"`
}

func (p *GeminiProvider) Complete(ctx context.Context, req CompletionRequest) (CompletionResponse, error) {
	maxTokens := req.MaxTokens
	if maxTokens <= 0 {
		maxTokens = 2048
	}

	messages := []openAIMessage{}
	if req.SystemPrompt != "" {
		messages = append(messages, openAIMessage{Role: "system", Content: req.SystemPrompt})
	}
	var userContent any = req.UserPrompt
	if req.Image != nil {
		userContent = []openAIContentPart{
			{Type: "image_url", ImageURL: &openAIImageURL{URL: "data:" + req.Image.MediaType + ";base64," + req.Image.Base64}},
			{Type: "text", Text: req.UserPrompt},
		}
	}
	messages = append(messages, openAIMessage{Role: "user", Content: userContent})

	body := openAIRequest{
		Model:       p.model,
		Messages:    messages,
		MaxTokens:   maxTokens,
		Temperature: req.Temperature,
	}
	if req.JSONMode {
		body.ResponseFormat = &struct {
			Type string `json:"type"`
		}{Type: "json_object"}
	}

	raw, err := json.Marshal(body)
	if err != nil {
		return CompletionResponse{}, fmt.Errorf("ai: gemini marshal request: %w", err)
	}

	url := p.baseURL + "/chat/completions"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return CompletionResponse{}, fmt.Errorf("ai: gemini build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+p.apiKey)

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return CompletionResponse{}, fmt.Errorf("ai: gemini request: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return CompletionResponse{}, fmt.Errorf("ai: gemini read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return CompletionResponse{}, fmt.Errorf("ai: gemini: %w", newAPIError(resp, respBytes))
	}

	var or openAIResponse
	if err := json.Unmarshal(respBytes, &or); err != nil {
		return CompletionResponse{}, fmt.Errorf("ai: gemini parse response: %w", err)
	}

	if or.Error != nil {
		return CompletionResponse{}, fmt.Errorf("ai: gemini api error [%s]: %s", or.Error.Type, or.Error.Message)
	}

	if len(or.Choices) == 0 {
		return CompletionResponse{}, fmt.Errorf("ai: gemini empty response")
	}

	return CompletionResponse{
		Content: or.Choices[0].Message.Content,
		Model:   or.Model,
		Usage: UsageStats{
			InputTokens:  or.Usage.PromptTokens,
			OutputTokens: or.Usage.CompletionTokens,
		},
	}, nil
}

const geminiOpenAISuffix = "/openai"

type geminiCountRequest struct {
	Contents []geminiContent `json:"contents"`
}

type geminiContent struct {
	Role  string       `json:"role"`
	Parts []geminiPart `json:"parts"`
}

type geminiPart struct {
	Text string `json:"text"`
}

type geminiCountResponse struct {
	TotalTokens int `json:"totalTokens"`
	Error       *struct {
		Status  string `json:"status"`
		Message string `json:"message"`
	} `json:"error"`
}

func (p *GeminiProvider) CountTokens(ctx context.Context, req CompletionRequest) (int, error) {
	nativeBase, ok := strings.CutSuffix(p.baseURL, geminiOpenAISuffix)
	if !ok || !strings.HasPrefix(p.baseURL, "https://generativelanguage.googleapis.com/") {
		return 0, ErrTokenCountUnsupported
	}
	contents := []geminiContent{}
	if req.SystemPrompt != "" {
		contents = append(contents, geminiContent{Role: "user", Parts: []geminiPart{{Text: req.SystemPrompt}}})
	}
	contents = append(contents, geminiContent{Role: "user", Parts: []geminiPart{{Text: req.UserPrompt}}})
	raw, err := json.Marshal(geminiCountRequest{Contents: contents})
	if err != nil {
		return 0, fmt.Errorf("ai: gemini count tokens: marshal: %w", err)
	}
	url := nativeBase + "/models/" + p.model + ":countTokens"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return 0, fmt.Errorf("ai: gemini count tokens: build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-goog-api-key", p.apiKey)

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return 0, fmt.Errorf("ai: gemini count tokens: request: %w", err)
	}
	defer resp.Body.Close()
	var cr geminiCountResponse
	if err := json.NewDecoder(resp.Body).Decode(&cr); err != nil {
		return 0, fmt.Errorf("ai: gemini count tokens: parse response: %w", err)
	}
	if cr.Error != nil {
		return 0, fmt.Errorf("ai: gemini count tokens: api error [%s]: %s", cr.Error.Status, cr.Error.Message)
	}
	return cr.TotalTokens, nil
}
