package captcha

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/nayanjaiswal1/kit/httputil"
	"github.com/nayanjaiswal1/kit/middleware"
	"github.com/nayanjaiswal1/kit/netguard"
)

const (
	TokenHeader  = "X-Captcha-Token"
	BypassHeader = "X-Captcha-Bypass"

	turnstileVerifyURL = "https://challenges.cloudflare.com/turnstile/v0/siteverify"
	turnstileTimeout   = 5 * time.Second
	maxTokenLen        = 2048
)

type TurnstileVerifier struct {
	secret    string
	verifyURL string
	client    *http.Client
}

func NewTurnstileVerifier(secret string) *TurnstileVerifier {
	return &TurnstileVerifier{secret: secret, verifyURL: turnstileVerifyURL, client: netguard.NewHTTPClient(turnstileTimeout)}
}

func (v *TurnstileVerifier) Verify(ctx context.Context, token, remoteIP string) (bool, error) {
	form := url.Values{"secret": {v.secret}, "response": {token}}
	if remoteIP != "" {
		form.Set("remoteip", remoteIP)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, v.verifyURL, strings.NewReader(form.Encode()))
	if err != nil {
		return false, fmt.Errorf("turnstile: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := v.client.Do(req)
	if err != nil {
		return false, fmt.Errorf("turnstile: siteverify: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("turnstile: siteverify status %d", resp.StatusCode)
	}
	var out struct {
		Success bool `json:"success"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(nil, resp.Body, 1<<16)).Decode(&out); err != nil {
		return false, fmt.Errorf("turnstile: decode response: %w", err)
	}
	return out.Success, nil
}

func SiteKeyHandler(siteKey string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		httputil.WriteJSON(w, http.StatusOK, map[string]string{"site_key": siteKey})
	}
}

type Config struct {
	SecretKey    string
	BypassSecret string
}

func Require(c Config) func(http.Handler) http.Handler {
	return require(c, NewTurnstileVerifier(c.SecretKey))
}

func require(c Config, v *TurnstileVerifier) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		if c.SecretKey == "" {
			return next
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if b := r.Header.Get(BypassHeader); c.BypassSecret != "" &&
				subtle.ConstantTimeCompare([]byte(b), []byte(c.BypassSecret)) == 1 {
				next.ServeHTTP(w, r)
				return
			}
			token := r.Header.Get(TokenHeader)
			if token == "" || len(token) > maxTokenLen {
				httputil.WriteError(w, http.StatusBadRequest, "Captcha verification required.")
				return
			}
			ok, err := v.Verify(r.Context(), token, middleware.ClientIP(r))
			if err != nil {
				slog.Error("captcha verification unavailable", "error", err)
				httputil.WriteError(w, http.StatusServiceUnavailable, "Captcha verification unavailable. Please try again.")
				return
			}
			if !ok {
				httputil.WriteError(w, http.StatusBadRequest, "Captcha verification failed. Please try again.")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
