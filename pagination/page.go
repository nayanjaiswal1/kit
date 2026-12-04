package pagination

import (
	"errors"
	"net/url"
	"strconv"
	"time"
)

const (
	DefaultLimit = 50
	MaxLimit     = 200
)

var ErrBadCursor = errors.New("pagination: malformed cursor")

type Params struct {
	Limit   int
	After   *time.Time
	AfterID string
}

func ParseParams(q url.Values) (Params, error) {
	limit, err := strconv.Atoi(q.Get("limit"))
	if err != nil || limit <= 0 {
		limit = DefaultLimit
	}
	p := Params{Limit: min(limit, MaxLimit)}
	at, id, err := DecodeCursor(q.Get("cursor"), "pagination")
	if err != nil {
		return Params{}, ErrBadCursor
	}
	if id != "" {
		p.After, p.AfterID = &at, id
	}
	return p, nil
}

func (p Params) Fetch() int { return p.Limit + 1 }

type Page[T any] struct {
	Items      []T    `json:"items"`
	NextCursor string `json:"next_cursor,omitempty"`
}

func NewPage[T any](rows []T, p Params, key func(T) (time.Time, string)) Page[T] {
	if rows == nil {
		rows = []T{}
	}
	if len(rows) <= p.Limit {
		return Page[T]{Items: rows}
	}
	rows = rows[:p.Limit]
	at, id := key(rows[len(rows)-1])
	return Page[T]{Items: rows, NextCursor: EncodeCursor(at, id)}
}
