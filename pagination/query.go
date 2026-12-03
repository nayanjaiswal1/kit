package pagination

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// Querier is satisfied by *pgxpool.Pool, pgx.Tx and any DBTX wrapper.
type Querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// Keyset describes one paged list query. Select is a complete SELECT ... WHERE
// (it must already contain a WHERE, even if only "TRUE") using its own $1..$n
// placeholders for Args; Query appends the cursor condition, the newest-first
// ORDER BY and the LIMIT. TimeCol and IDCol are the (already table-qualified)
// sort columns; IDCast is the SQL type of IDCol ("uuid" when empty).
type Keyset[T any] struct {
	Select  string
	Args    []any
	TimeCol string
	IDCol   string
	IDCast  string
	Scan    func(pgx.Rows) (T, error)
	Key     func(T) (time.Time, string)
}

// Query runs the keyset page for p. This is the single place that knows how a
// cursor becomes SQL, so list endpoints only supply their query and row scanner.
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
