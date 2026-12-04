package llm

import (
	"context"
	"errors"
	"time"
)

const llmHTTPTimeout = 120 * time.Second

var ErrAIDisabled = errors.New("ai: provider disabled")

var ErrTokenCountUnsupported = errors.New("ai: token counting not supported by this endpoint")

type LLMProvider interface {
	Available() bool

	Complete(ctx context.Context, req CompletionRequest) (CompletionResponse, error)

	CountTokens(ctx context.Context, req CompletionRequest) (int, error)
}

type CompletionRequest struct {
	SystemPrompt string
	UserPrompt   string
	MaxTokens    int
	Temperature  float32

	JSONMode bool

	Image *ImageInput

	Feature string
}

type ImageInput struct {
	Base64 string

	MediaType string
}

type CompletionResponse struct {
	Content string
	Model   string
	Usage   UsageStats
}

type UsageStats struct {
	InputTokens  int
	OutputTokens int
}

func NewProvider(provider, apiKey, model, baseURL string) LLMProvider {
	switch provider {
	case "anthropic":
		return newAnthropicProvider(apiKey, model)
	case "gemini":
		return newGeminiProvider(apiKey, model, baseURL)
	default:
		return &NoopProvider{}
	}
}
