package httputil

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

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

func TestWriteDomainErrorMalformedIDIsNotFound(t *testing.T) {
	rec := httptest.NewRecorder()
	err := fmt.Errorf("get course: %w", &pgconn.PgError{Code: "22P02"})
	WriteDomainError(rec, err, nil, "Something went wrong.")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("content type = %q, want JSON", ct)
	}
}
