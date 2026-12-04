package llm

import "context"

type NoopProvider struct{}

func (n *NoopProvider) Available() bool { return false }

func (n *NoopProvider) Complete(_ context.Context, _ CompletionRequest) (CompletionResponse, error) {
	return CompletionResponse{}, ErrAIDisabled
}

func (n *NoopProvider) CountTokens(_ context.Context, _ CompletionRequest) (int, error) {
	return 0, ErrAIDisabled
}
