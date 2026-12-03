package httputil

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// A body labelled multipart bypasses middleware.MaxBody, so DecodeJSON must cap it.
func TestDecodeJSONEnforcesBodyLimit(t *testing.T) {
	SetMaxJSONBody(64)
	t.Cleanup(func() { SetMaxJSONBody(DefaultMaxJSONBody) })
	body := `{"a":"` + strings.Repeat("x", 1024) + `"}`
	r := httptest.NewRequest("POST", "/", strings.NewReader(body))
	r.Header.Set("Content-Type", "multipart/form-data; boundary=x")
	w := httptest.NewRecorder()
	var dst map[string]string
	if DecodeJSON(w, r, &dst) {
		t.Fatal("oversized body decoded")
	}
	if w.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("got %d, want 413", w.Code)
	}
}
