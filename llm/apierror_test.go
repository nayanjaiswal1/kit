package llm

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestProviderErrorBodies(t *testing.T) {
	for name, tc := range map[string]struct {
		status    int
		body      string
		message   string
		throttled bool
	}{
		"gemini array": {429, `[{"error":{"code":429,"message":"quota exceeded"}}]`, "quota exceeded", true},
		"object":       {400, `{"error":{"message":"bad model"}}`, "bad model", false},
		"html page":    {502, `<html>bad gateway</html>`, "<html>bad gateway</html>", true},
		"empty body":   {503, ``, "Service Unavailable", true},
		"empty array":  {500, `[]`, "[]", false},
		"long body":    {500, strings.Repeat("x", 2000), strings.Repeat("x", maxAPIErrorLen), false},
	} {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()

			_, err := newGeminiProvider("k", "m", srv.URL).Complete(context.Background(), CompletionRequest{UserPrompt: "hi"})
			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("err = %v, want *APIError", err)
			}
			if apiErr.StatusCode != tc.status || apiErr.Message != tc.message || apiErr.Throttled() != tc.throttled {
				t.Fatalf("got %+v", apiErr)
			}
		})
	}
}

func TestParseRetryAfter(t *testing.T) {
	for header, want := range map[string]time.Duration{"30": 30 * time.Second, "": 0, "-5": 0, "soon": 0,
		"Mon, 02 Jan 2006 15:04:05 GMT": 0} {
		if got := parseRetryAfter(header); got != want {
			t.Errorf("parseRetryAfter(%q) = %s, want %s", header, got, want)
		}
	}
	future := time.Now().Add(time.Hour).UTC().Format(http.TimeFormat)
	if got := parseRetryAfter(future); got < 59*time.Minute || got > time.Hour {
		t.Errorf("parseRetryAfter(date) = %s, want about 1h", got)
	}
}
