// Package httputil writes the JSON envelopes every API handler shares:
// {"data": ...} on success, {"error": ...} (plus "code"/"fields") on failure,
// and decodes request bodies under a size cap.
package httputil

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"sync/atomic"
)

func writeEnvelope(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Error("httputil: write response", "error", err)
	}
}

// WriteJSON writes a JSON response envelope: {"data": data}.
func WriteJSON(w http.ResponseWriter, status int, data any) {
	writeEnvelope(w, status, map[string]any{"data": data})
}

// WriteError writes a JSON error envelope: {"error": message}.
func WriteError(w http.ResponseWriter, status int, message string) {
	writeEnvelope(w, status, map[string]any{"error": message})
}

// WriteMultipartParseError answers a failed ParseMultipartForm. A body that
// hit the http.MaxBytesReader limit is 413 with tooLargeMessage; any other
// parse failure is a malformed request, 400.
func WriteMultipartParseError(w http.ResponseWriter, err error, tooLargeMessage string) {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		WriteError(w, http.StatusRequestEntityTooLarge, tooLargeMessage)
		return
	}
	WriteError(w, http.StatusBadRequest, "Failed to parse multipart form.")
}

// WriteErrorCode writes an error envelope with a stable machine-readable code:
// {"error": message, "code": code}. Clients switch on code, never on the
// message text or on a status that several conditions share. Codes are
// snake_case and owned by the domain package that emits them.
func WriteErrorCode(w http.ResponseWriter, status int, code, message string) {
	writeEnvelope(w, status, map[string]any{"error": message, "code": code})
}

// DefaultMaxJSONBody is the cap DecodeJSON applies until SetMaxJSONBody is
// called, so an app that forgets to configure it is still bounded.
const DefaultMaxJSONBody = 1 << 20

var maxJSONBody atomic.Int64

func init() { maxJSONBody.Store(DefaultMaxJSONBody) }

// SetMaxJSONBody sets the byte cap DecodeJSON enforces itself, independent of
// middleware.MaxBody, which skips requests that merely claim a multipart
// Content-Type. 0 means no cap.
func SetMaxJSONBody(n int64) { maxJSONBody.Store(n) }

func limitBody(w http.ResponseWriter, r *http.Request) io.Reader {
	if n := maxJSONBody.Load(); n > 0 {
		return http.MaxBytesReader(w, r.Body, n)
	}
	return r.Body
}

// writeDecodeError answers a failed body decode: 413 when the body cap was hit
// (so oversized abuse is visible in logs), 400 for anything malformed.
func writeDecodeError(w http.ResponseWriter, err error) {
	var tooBig *http.MaxBytesError
	if errors.As(err, &tooBig) {
		WriteError(w, http.StatusRequestEntityTooLarge, "Request body is too large.")
		return
	}
	WriteError(w, http.StatusBadRequest, "Invalid request body.")
}

// DecodeJSON decodes the request body as JSON into dst. On failure it writes
// a 400 {"error": "Invalid request body."} envelope (413 when over the body
// cap) and returns false, so handlers can
// `if !DecodeJSON(w, r, &req) { return }`.
func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	if err := json.NewDecoder(limitBody(w, r)).Decode(dst); err != nil {
		writeDecodeError(w, err)
		return false
	}
	return true
}

// DecodeJSONAllowEmpty is DecodeJSON for endpoints whose body is optional: an
// empty body decodes to dst's zero value instead of a 400. Malformed JSON is
// still rejected the same way.
func DecodeJSONAllowEmpty(w http.ResponseWriter, r *http.Request, dst any) bool {
	if err := json.NewDecoder(limitBody(w, r)).Decode(dst); err != nil && !errors.Is(err, io.EOF) {
		writeDecodeError(w, err)
		return false
	}
	return true
}

// WriteFieldErrors writes a validation error envelope:
// {"error": "validation failed", "fields": {"field": "message"}}.
func WriteFieldErrors(w http.ResponseWriter, status int, fields map[string]string) {
	writeEnvelope(w, status, map[string]any{
		"error":  "validation failed",
		"fields": fields,
	})
}

// ErrSpec maps a domain sentinel error to an HTTP response. When Fields is
// set, the response is a field-validation error; otherwise a plain message.
// An empty Message falls back to err.Error() at write time. A non-empty Code
// is added to the envelope as "code" (see WriteErrorCode); empty keeps the
// envelope exactly as before.
type ErrSpec struct {
	Status  int
	Message string
	Code    string
	Fields  map[string]string
}

// ErrHook handles errors that need more than a static ErrSpec (typed errors
// carrying fields, headers or payloads). It returns true once it has written
// the response.
type ErrHook func(w http.ResponseWriter, err error) bool

// DomainErrorWriter binds specs, fallbackMessage and optional hooks into a
// per-package writeDomainError(w, err) function.
func DomainErrorWriter(specs map[error]ErrSpec, fallbackMessage string, hooks ...ErrHook) func(http.ResponseWriter, error) {
	return func(w http.ResponseWriter, err error) {
		WriteDomainError(w, err, specs, fallbackMessage, hooks...)
	}
}

// WriteDomainError runs hooks first, then looks up err against specs (via
// errors.Is on each key) and writes the matching response, or a generic 500
// with fallbackMessage on no match.
func WriteDomainError(w http.ResponseWriter, err error, specs map[error]ErrSpec, fallbackMessage string, hooks ...ErrHook) {
	for _, hook := range hooks {
		if hook(w, err) {
			return
		}
	}
	for sentinel, spec := range specs {
		if !errors.Is(err, sentinel) {
			continue
		}
		if spec.Fields != nil {
			WriteFieldErrors(w, spec.Status, spec.Fields)
			return
		}
		msg := spec.Message
		if msg == "" {
			msg = err.Error()
		}
		if spec.Code != "" {
			WriteErrorCode(w, spec.Status, spec.Code, msg)
			return
		}
		WriteError(w, spec.Status, msg)
		return
	}
	slog.Error("httputil: unhandled domain error", "error", err)
	WriteError(w, http.StatusInternalServerError, fallbackMessage)
}

// WriteErrorWithData writes an error envelope that also carries a payload:
// {"error": message, "data": data}. Used for 409 optimistic-lock conflicts so
// the client can show the current row next to its stale edit.
func WriteErrorWithData(w http.ResponseWriter, status int, message string, data any) {
	writeEnvelope(w, status, map[string]any{"error": message, "data": data})
}

// WriteErrorCodeWithData writes an error envelope carrying both a stable
// machine-readable code and a payload: {"error": message, "code": code,
// "data": data}. Used where the client needs structured detail with the
// failure (e.g. a recipe's validation issues).
func WriteErrorCodeWithData(w http.ResponseWriter, status int, code, message string, data any) {
	writeEnvelope(w, status, map[string]any{"error": message, "code": code, "data": data})
}

// CSVCell guards against formula injection when a spreadsheet app opens an
// export: a cell whose first character would launch a formula in
// Excel/Sheets/LibreOffice gets a leading apostrophe, which every one of them
// renders as literal text instead of evaluating it. Tab and carriage return
// are included per OWASP's CSV-injection guidance.
func CSVCell(s string) string {
	if len(s) > 0 {
		switch s[0] {
		case '=', '+', '-', '@', '\t', '\r':
			return "'" + s
		}
	}
	return s
}
