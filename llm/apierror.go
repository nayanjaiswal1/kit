package llm

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const maxAPIErrorLen = 500

const statusOverloaded = 529

type APIError struct {
	StatusCode int
	Message    string
	RetryAfter time.Duration
}

func (e *APIError) Error() string {
	return fmt.Sprintf("ai: api error (status %d): %s", e.StatusCode, e.Message)
}

func (e *APIError) Throttled() bool {
	switch e.StatusCode {
	case http.StatusTooManyRequests, http.StatusBadGateway, http.StatusServiceUnavailable,
		http.StatusGatewayTimeout, statusOverloaded:
		return true
	}
	return false
}

type apiErrorBody struct {
	Error struct {
		Message string `json:"message"`
	} `json:"error"`
}

func newAPIError(resp *http.Response, body []byte) *APIError {
	e := &APIError{StatusCode: resp.StatusCode, RetryAfter: parseRetryAfter(resp.Header.Get("Retry-After"))}
	var one apiErrorBody
	var many []apiErrorBody
	switch {
	case json.Unmarshal(body, &one) == nil && one.Error.Message != "":
		e.Message = one.Error.Message
	case json.Unmarshal(body, &many) == nil && len(many) > 0 && many[0].Error.Message != "":
		e.Message = many[0].Error.Message
	default:
		e.Message = strings.TrimSpace(string(body))
	}
	if e.Message == "" {
		e.Message = http.StatusText(resp.StatusCode)
	}
	if len(e.Message) > maxAPIErrorLen {
		e.Message = e.Message[:maxAPIErrorLen]
	}

	e.Message = strings.ReplaceAll(strings.ToValidUTF8(e.Message, ""), "\x00", "")
	return e
}

func parseRetryAfter(header string) time.Duration {
	if secs, err := strconv.Atoi(header); err == nil {
		return max(time.Duration(secs)*time.Second, 0)
	}
	if at, err := http.ParseTime(header); err == nil {
		return max(time.Until(at), 0)
	}
	return 0
}
