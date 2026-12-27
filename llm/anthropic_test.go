package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestAnthropicReadsTheAnswerAfterThinking(t *testing.T) {
	for model, want := range map[string]struct {
		maxTokens int
		effort    string
	}{
		"claude-sonnet-5-6":         {512 + anthropicThinkingRoom, "low"},
		"claude-sonnet-5":           {512 + anthropicThinkingRoom, "low"},
		"claude-sonnet-4-6":         {512, ""},
		"claude-haiku-4-5-20251001": {512, ""},
	} {
		t.Run(model, func(t *testing.T) {
			var sent anthropicRequest
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := json.NewDecoder(r.Body).Decode(&sent); err != nil {
					t.Error(err)
				}
				_, _ = w.Write([]byte(`{"model":"m","content":[{"type":"thinking","thinking":""},{"type":"text","text":"one "},{"type":"text","text":"two"}]}`))
			}))
			defer srv.Close()
			target, err := url.Parse(srv.URL)
			if err != nil {
				t.Fatal(err)
			}
			p := newAnthropicProvider("k", model)
			p.client = &http.Client{Transport: redirectTransport{target}}
			resp, err := p.Complete(context.Background(), CompletionRequest{UserPrompt: "hi", MaxTokens: 512})
			if err != nil || resp.Content != "one two" {
				t.Fatalf("got %q, %v; want the text blocks joined", resp.Content, err)
			}
			effort := ""
			if sent.OutputConfig != nil {
				effort = sent.OutputConfig.Effort
			}
			if sent.MaxTokens != want.maxTokens || effort != want.effort {
				t.Errorf("sent max_tokens %d effort %q, want %d %q", sent.MaxTokens, effort, want.maxTokens, want.effort)
			}
		})
	}
}
