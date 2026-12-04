package httputil

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/nayanjaiswal1/kit/pagination"
)

func URLParam(r *http.Request, key string) string {
	return chi.URLParam(r, key)
}

func QueryStr(r *http.Request, key string) string {
	return r.URL.Query().Get(key)
}

func QueryStrDef(r *http.Request, key, def string) string {
	if v := r.URL.Query().Get(key); v != "" {
		return v
	}
	return def
}

func QueryStrPtr(r *http.Request, key string) *string {
	v := r.URL.Query().Get(key)
	if v == "" {
		return nil
	}
	return &v
}

func QueryInt(r *http.Request, key string, def int) int {
	if v := r.URL.Query().Get(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func QueryIntPositive(r *http.Request, key string, def int) int {
	s := r.URL.Query().Get(key)
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil || n <= 0 {
		return def
	}
	return n
}

func QueryLimit(r *http.Request, def, max int) int {
	if n := QueryIntPositive(r, "limit", def); n <= max {
		return n
	}
	return def
}

func QueryIntNonNegative(r *http.Request, key string, def int) int {
	if v := r.URL.Query().Get(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			return n
		}
	}
	return def
}

func QueryBool(r *http.Request, key string) bool {
	return r.URL.Query().Get(key) == "true"
}

func QueryFloatPositive(r *http.Request, key string, def float64) float64 {
	s := r.URL.Query().Get(key)
	if s == "" {
		return def
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || f <= 0 {
		return def
	}
	return f
}

func PageParams(w http.ResponseWriter, r *http.Request) (pagination.Params, bool) {
	p, err := pagination.ParseParams(r.URL.Query())
	if err != nil {
		WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"cursor": "invalid cursor"})
		return pagination.Params{}, false
	}
	return p, true
}
