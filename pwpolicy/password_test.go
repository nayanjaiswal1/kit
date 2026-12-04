package pwpolicy

import (
	"context"
	"crypto/sha1" //nolint:gosec // mirrors the production index
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func rangeStub(t *testing.T, body string, status int) Policy {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return Policy{BreachCheck: true, BreachAPI: srv.URL + "/", Timeout: 2 * time.Second, UserAgent: "kit-test"}
}

func suffixOf(pw string) string {
	sum := sha1.Sum([]byte(pw)) //nolint:gosec
	return strings.ToUpper(hex.EncodeToString(sum[:]))[5:]
}

func TestBreachCorpus(t *testing.T) {
	ctx := context.Background()
	pw := "correct horse battery staple"
	if Validate(ctx, rangeStub(t, "0011223344556677889900AABBCCDDEEFF0:5\r\n"+suffixOf(pw)+":42\r\n", 200), pw) == nil {
		t.Error("breached password accepted")
	}
	if r := Validate(ctx, rangeStub(t, "0011223344556677889900AABBCCDDEEFF0:5\r\n", 200), pw); r != nil {
		t.Errorf("unlisted password rejected: %s", r.Reason)
	}

	if r := Validate(ctx, rangeStub(t, suffixOf(pw)+":0\r\n", 200), pw); r != nil {
		t.Errorf("padding entry counted as a breach: %s", r.Reason)
	}
	off := rangeStub(t, suffixOf(pw)+":99\r\n", 200)
	off.BreachCheck = false
	if Validate(ctx, off, pw) != nil {
		t.Error("check ran while disabled")
	}
}

func TestBreachCorpusFailsOpen(t *testing.T) {
	ctx := context.Background()
	if r := Validate(ctx, rangeStub(t, "upstream exploded", 500), "anything"); r != nil {
		t.Fatalf("failing upstream must fail open: %s", r.Reason)
	}

	unreachable := Policy{BreachCheck: true, BreachAPI: "http://192.0.2.1:9/", Timeout: 100 * time.Millisecond}
	if r := Validate(ctx, unreachable, "anything"); r != nil {
		t.Fatalf("unreachable upstream must fail open: %s", r.Reason)
	}
}

func TestContextTerms(t *testing.T) {
	tests := []struct {
		name, password string
		terms          []string
		rejected       bool
	}{
		{"password is the email", "jane@example.com", []string{"jane@example.com", "Jane"}, true},
		{"password is the email local part", "jane", []string{"jane@example.com"}, true},
		{"password is the name, different case", "JANE DOE", []string{"jane@example.com", "Jane Doe"}, true},
		{"unrelated password", "an unrelated passphrase", []string{"jane@example.com", "Jane Doe"}, false},
		{"empty terms are ignored", "whatever", []string{"", "  "}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Validate(context.Background(), Policy{}, tt.password, tt.terms...); (got != nil) != tt.rejected {
				t.Fatalf("rejected=%v, want %v", got != nil, tt.rejected)
			}
		})
	}
}
