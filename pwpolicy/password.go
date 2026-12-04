package pwpolicy

import (
	"bufio"
	"context"
	"crypto/sha1" //nolint:gosec // not a security primitive; the range API's index is defined in terms of SHA-1
	"encoding/hex"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

const DefaultBreachAPI = "https://api.pwnedpasswords.com/range/"

type Policy struct {
	BreachCheck bool
	BreachAPI   string
	Timeout     time.Duration
	UserAgent   string
}

type Rejection struct{ Reason string }

func Validate(ctx context.Context, p Policy, password string, terms ...string) *Rejection {
	if r := checkContextTerms(password, terms...); r != nil {
		return r
	}
	if !p.BreachCheck {
		return nil
	}
	return checkBreachCorpus(ctx, p, password)
}

var contextTermRejection = &Rejection{Reason: "Your password must not be your name or email address."}

func checkContextTerms(password string, terms ...string) *Rejection {
	lowered := strings.ToLower(strings.TrimSpace(password))
	if lowered == "" {
		return nil
	}
	for _, term := range terms {
		term = strings.ToLower(strings.TrimSpace(term))
		if term == "" {
			continue
		}
		if lowered == term {
			return contextTermRejection
		}

		if local, _, found := strings.Cut(term, "@"); found && local != "" && lowered == local {
			return contextTermRejection
		}
	}
	return nil
}

func checkBreachCorpus(ctx context.Context, p Policy, password string) *Rejection {
	api, timeout := p.BreachAPI, p.Timeout
	if api == "" {
		api = DefaultBreachAPI
	}
	if timeout == 0 {
		timeout = 3 * time.Second
	}
	sum := sha1.Sum([]byte(password)) //nolint:gosec // the range API indexes by SHA-1
	digest := strings.ToUpper(hex.EncodeToString(sum[:]))
	prefix, suffix := digest[:5], digest[5:]

	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, api+prefix, nil)
	if err != nil {
		slog.Error("password: breach check request", "error", err)
		return nil
	}
	req.Header.Set("User-Agent", p.UserAgent)
	req.Header.Set("Add-Padding", "true")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		slog.Warn("password: breach check unavailable, allowing password", "error", err)
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		slog.Warn("password: breach check non-200, allowing password", "status", resp.StatusCode)
		return nil
	}

	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		lineSuffix, count, found := strings.Cut(scanner.Text(), ":")
		if !found || !strings.EqualFold(strings.TrimSpace(lineSuffix), suffix) || strings.TrimSpace(count) == "0" {
			continue
		}
		return &Rejection{Reason: "This password has appeared in a public data breach. Please choose a different one."}
	}
	if err := scanner.Err(); err != nil {
		slog.Warn("password: breach check read failed, allowing password", "error", err)
	}
	return nil
}
