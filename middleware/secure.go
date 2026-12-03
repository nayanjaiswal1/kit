// Package middleware holds HTTP middleware shared by API servers.
package middleware

import (
	"net/http"
	"strings"
)

// hstsValue is two years with subdomains; sent only over HTTPS.
const hstsValue = "max-age=63072000; includeSubDomains"

// apiCSP denies everything: the API serves JSON, downloads and one static text
// page, so a response that ever carries markup (error body, reflected value)
// cannot load or run anything.
const apiCSP = "default-src 'none'; frame-ancestors 'none'"

// SecureHeaders sets X-Content-Type-Options: nosniff on every response and
// Strict-Transport-Security when the request arrived over TLS (directly or via
// a proxy reporting X-Forwarded-Proto: https) — audit M-18.
func SecureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Content-Security-Policy", apiCSP)
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
			h.Set("Strict-Transport-Security", hstsValue)
		}
		next.ServeHTTP(w, r)
	})
}

// RequireJSON rejects state-changing requests that carry a body but are not
// application/json. A cross-site HTML form can only send form encodings, so
// this closes login-CSRF on endpoints that have no CSRF token.
func RequireJSON(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
			if r.ContentLength != 0 && !strings.HasPrefix(strings.ToLower(r.Header.Get("Content-Type")), "application/json") {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnsupportedMediaType)
				_, _ = w.Write([]byte(`{"error":"Content-Type must be application/json."}`))
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// MaxBody caps every non-multipart request body at limit bytes,
// so httputil.DecodeJSON and friends can never buffer an unbounded payload.
// Multipart endpoints (uploads) are skipped: each sets its own, larger cap.
// Handlers that install a stricter http.MaxBytesReader keep it.
func MaxBody(limit int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Body != nil && !strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/") {
				r.Body = http.MaxBytesReader(w, r.Body, limit)
			}
			next.ServeHTTP(w, r)
		})
	}
}
