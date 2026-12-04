package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	chimw "github.com/go-chi/chi/v5/middleware"

	"github.com/nayanjaiswal1/kit/authtoken"
)

var okHandler = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })

func TestRealIPTrustBoundary(t *testing.T) {
	mw, err := RealIP([]string{"10.0.0.0/8", "127.0.0.1/32"})
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct{ name, remoteAddr, xff, xRealIP, want string }{
		{"untrusted peer cannot forge XFF", "203.0.113.9:5000", "1.2.3.4", "", "203.0.113.9:5000"},
		{"untrusted peer cannot forge X-Real-IP", "203.0.113.9:5000", "", "1.2.3.4", "203.0.113.9:5000"},
		{"trusted proxy forwards the client address", "10.1.2.3:5000", "198.51.100.7", "", "198.51.100.7"},
		{"client-supplied entries left of our proxy are discarded", "10.1.2.3:5000", "9.9.9.9, 198.51.100.7, 10.0.0.5", "", "198.51.100.7"},
		{"trusted peer with no forwarding header keeps RemoteAddr", "10.1.2.3:5000", "", "", "10.1.2.3:5000"},
		{"trusted peer falls back to X-Real-IP", "127.0.0.1:5000", "", "198.51.100.7", "198.51.100.7"},
		{"malformed XFF entry stops the walk", "10.1.2.3:5000", "198.51.100.7, not-an-ip", "", "10.1.2.3:5000"},
		{"an all-trusted chain yields no client address", "10.1.2.3:5000", "10.0.0.4, 10.0.0.5", "", "10.1.2.3:5000"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got string
			h := mw(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { got = r.RemoteAddr }))
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.RemoteAddr = tt.remoteAddr
			if tt.xff != "" {
				r.Header.Set("X-Forwarded-For", tt.xff)
			}
			if tt.xRealIP != "" {
				r.Header.Set("X-Real-IP", tt.xRealIP)
			}
			h.ServeHTTP(httptest.NewRecorder(), r)
			if got != tt.want {
				t.Fatalf("RemoteAddr = %q, want %q", got, tt.want)
			}
		})
	}
	if _, err := RealIP([]string{"not-a-cidr"}); err == nil {
		t.Fatal("bad CIDR accepted")
	}
}

func TestClientIP(t *testing.T) {
	for addr, want := range map[string]string{
		"192.0.2.1:443": "192.0.2.1", "192.0.2.1": "192.0.2.1", "[2001:db8::1]:443": "2001:db8::1", "2001:db8::1": "2001:db8::1",
	} {
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		r.RemoteAddr = addr
		if got := ClientIP(r); got != want {
			t.Errorf("ClientIP(%q) = %q, want %q", addr, got, want)
		}
	}
}

func TestRequestID(t *testing.T) {
	var seen string
	h := RequestID(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { seen = chimw.GetReqID(r.Context()) }))
	for name, c := range map[string]struct{ in, want string }{
		"keeps a well-formed id": {"abc-123.X_y", "abc-123.X_y"},
		"replaces log injection": {"a\nb forged", ""},
		"replaces oversize id":   {string(make([]byte, 65)), ""},
	} {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set(RequestIDHeader, c.in)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		got := rec.Header().Get(RequestIDHeader)
		if got == "" || got != seen || (c.want != "" && got != c.want) || (c.want == "" && got == c.in) {
			t.Errorf("%s: header %q, context %q", name, got, seen)
		}
	}
}

func TestRequireCSRF(t *testing.T) {
	const secret = "csrf-test-secret-csrf-test-secret-1"
	good, other := authtoken.NewCSRF(secret), authtoken.NewCSRF(secret)
	h := RequireCSRF(secret)(okHandler)
	for _, c := range []struct {
		name, method, cookie, header string
		want                         int
	}{
		{"safe method skips the check", http.MethodGet, "", "", http.StatusOK},
		{"missing cookie", http.MethodPost, "", good, http.StatusForbidden},
		{"forged cookie and header", http.MethodPost, "forged.value", "forged.value", http.StatusForbidden},
		{"valid but mismatched pair", http.MethodPost, good, other, http.StatusForbidden},
		{"matching signed pair", http.MethodPost, good, good, http.StatusOK},
	} {
		req := httptest.NewRequest(c.method, "/", nil)
		if c.cookie != "" {
			req.AddCookie(&http.Cookie{Name: CSRFCookie, Value: c.cookie})
		}
		if c.header != "" {
			req.Header.Set(CSRFHeader, c.header)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != c.want {
			t.Errorf("%s: got %d, want %d", c.name, rec.Code, c.want)
		}
	}
}

func TestRequireBearer(t *testing.T) {
	for _, c := range []struct {
		name, token, auth string
		open              bool
		want              int
	}{
		{"unset token closed", "", "", false, http.StatusNotFound},
		{"unset token open in dev", "", "", true, http.StatusOK},
		{"right token", "t0k", "Bearer t0k", false, http.StatusOK},
		{"wrong token", "t0k", "Bearer nope", false, http.StatusUnauthorized},
		{"bare token without scheme", "t0k", "t0k", false, http.StatusUnauthorized},
	} {
		req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
		if c.auth != "" {
			req.Header.Set("Authorization", c.auth)
		}
		rec := httptest.NewRecorder()
		RequireBearer(c.token, c.open, okHandler).ServeHTTP(rec, req)
		if rec.Code != c.want {
			t.Errorf("%s: got %d, want %d", c.name, rec.Code, c.want)
		}
	}
}
