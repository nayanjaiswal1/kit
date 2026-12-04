package middleware

import (
	"crypto/subtle"
	"net/http"

	"github.com/nayanjaiswal1/kit/authtoken"
	"github.com/nayanjaiswal1/kit/httputil"
)

const (
	CSRFCookie = "csrf_token"
	CSRFHeader = "X-CSRF-Token"
)

func RequireCSRF(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodGet, http.MethodHead, http.MethodOptions:
				next.ServeHTTP(w, r)
				return
			}
			cookie, err := r.Cookie(CSRFCookie)
			if err != nil || cookie.Value == "" {
				httputil.WriteError(w, http.StatusForbidden, "CSRF token missing.")
				return
			}
			header := r.Header.Get(CSRFHeader)
			if !authtoken.ValidCSRF(secret, cookie.Value) || !authtoken.ValidCSRF(secret, header) ||
				subtle.ConstantTimeCompare([]byte(header), []byte(cookie.Value)) != 1 {
				httputil.WriteError(w, http.StatusForbidden, "CSRF token invalid.")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
