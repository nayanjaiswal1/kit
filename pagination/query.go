package pagination

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

type Querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

type Keyset[T any] struct {
	Select  string
	Args    []any
	TimeCol string
	IDCol   string
	IDCast  string
	Scan    func(pgx.Rows) (T, error)
	Key     func(T) (time.Time, string)
}

func Query[T any](ctx context.Context, db Querier, p Params, k Keyset[T]) (Page[T], error) {
	sql, args := k.Select, append([]any(nil), k.Args...)
	if p.After != nil {
		cast := k.IDCast
		if cast == "" {
			cast = "uuid"
		}
		args = append(args, *p.After, p.AfterID)
		n := len(args)
		sql += fmt.Sprintf(" AND (%s, %s) < ($%d::timestamptz, $%d::%s)", k.TimeCol, k.IDCol, n-1, n, cast)
	}
	args = append(args, p.Fetch())
	sql += fmt.Sprintf(" ORDER BY %s DESC, %s DESC LIMIT $%d", k.TimeCol, k.IDCol, len(args))

	rows, err := db.Query(ctx, sql, args...)
	if err != nil {
		return Page[T]{}, fmt.Errorf("pagination: query: %w", err)
	}
	defer rows.Close()

	var items []T
	for rows.Next() {
		item, err := k.Scan(rows)
		if err != nil {
			return Page[T]{}, fmt.Errorf("pagination: scan: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return Page[T]{}, fmt.Errorf("pagination: rows: %w", err)
	}
	return NewPage(items, p, k.Key), nil
}
