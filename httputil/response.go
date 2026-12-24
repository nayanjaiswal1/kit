package httputil

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"sync/atomic"

	"github.com/jackc/pgx/v5/pgconn"
)

func writeEnvelope(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Error("httputil: write response", "error", err)
	}
}

func WriteJSON(w http.ResponseWriter, status int, data any) {
	writeEnvelope(w, status, map[string]any{"data": data})
}

func WriteError(w http.ResponseWriter, status int, message string) {
	writeEnvelope(w, status, map[string]any{"error": message})
}

func WriteMultipartParseError(w http.ResponseWriter, err error, tooLargeMessage string) {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		WriteError(w, http.StatusRequestEntityTooLarge, tooLargeMessage)
		return
	}
	WriteError(w, http.StatusBadRequest, "Failed to parse multipart form.")
}

func WriteErrorCode(w http.ResponseWriter, status int, code, message string) {
	writeEnvelope(w, status, map[string]any{"error": message, "code": code})
}

const DefaultMaxJSONBody = 1 << 20

var maxJSONBody atomic.Int64

func init() { maxJSONBody.Store(DefaultMaxJSONBody) }

func SetMaxJSONBody(n int64) { maxJSONBody.Store(n) }

func limitBody(w http.ResponseWriter, r *http.Request) io.Reader {
	if n := maxJSONBody.Load(); n > 0 {
		return http.MaxBytesReader(w, r.Body, n)
	}
	return r.Body
}

func writeDecodeError(w http.ResponseWriter, err error) {
	var tooBig *http.MaxBytesError
	if errors.As(err, &tooBig) {
		WriteError(w, http.StatusRequestEntityTooLarge, "Request body is too large.")
		return
	}
	WriteError(w, http.StatusBadRequest, "Invalid request body.")
}

func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	if err := json.NewDecoder(limitBody(w, r)).Decode(dst); err != nil {
		writeDecodeError(w, err)
		return false
	}
	return true
}

func DecodeJSONAllowEmpty(w http.ResponseWriter, r *http.Request, dst any) bool {
	if err := json.NewDecoder(limitBody(w, r)).Decode(dst); err != nil && !errors.Is(err, io.EOF) {
		writeDecodeError(w, err)
		return false
	}
	return true
}

func WriteFieldErrors(w http.ResponseWriter, status int, fields map[string]string) {
	writeEnvelope(w, status, map[string]any{
		"error":  "validation failed",
		"fields": fields,
	})
}

type ErrSpec struct {
	Status  int
	Message string
	Code    string
	Fields  map[string]string
}

type ErrHook func(w http.ResponseWriter, err error) bool

func DomainErrorWriter(specs map[error]ErrSpec, fallbackMessage string, hooks ...ErrHook) func(http.ResponseWriter, error) {
	return func(w http.ResponseWriter, err error) {
		WriteDomainError(w, err, specs, fallbackMessage, hooks...)
	}
}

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
	if IsMalformedID(err) {
		WriteError(w, http.StatusNotFound, "Not found.")
		return
	}
	slog.Error("httputil: unhandled domain error", "error", err)
	WriteError(w, http.StatusInternalServerError, fallbackMessage)
}

func IsMalformedID(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "22P02"
}

func NotFound(w http.ResponseWriter, _ *http.Request) {
	WriteError(w, http.StatusNotFound, "Not found.")
}

func MethodNotAllowed(w http.ResponseWriter, _ *http.Request) {
	WriteError(w, http.StatusMethodNotAllowed, "Method not allowed.")
}

func WriteErrorWithData(w http.ResponseWriter, status int, message string, data any) {
	writeEnvelope(w, status, map[string]any{"error": message, "data": data})
}

func WriteErrorCodeWithData(w http.ResponseWriter, status int, code, message string, data any) {
	writeEnvelope(w, status, map[string]any{"error": message, "code": code, "data": data})
}

func CSVCell(s string) string {
	if len(s) > 0 {
		switch s[0] {
		case '=', '+', '-', '@', '\t', '\r':
			return "'" + s
		}
	}
	return s
}
