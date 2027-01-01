package db

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"log/slog"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MigrateConfig struct {
	FS          fs.FS
	Table       string
	LockID      int64
	LockTimeout string
}

func Hash(fsys fs.FS) string {
	h := sha256.New()
	_ = fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(fsys, path)
		if err != nil {
			return err
		}
		h.Write([]byte(path))
		h.Write(b)
		return nil
	})
	return hex.EncodeToString(h.Sum(nil))
}

func Migrate(ctx context.Context, pool *pgxpool.Pool, mc MigrateConfig) error {
	if mc.LockTimeout == "" {
		mc.LockTimeout = "10s"
	}
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return fmt.Errorf("migrate: acquire: %w", err)
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, `SET statement_timeout = 0`); err != nil {
		return fmt.Errorf("migrate: clear statement_timeout: %w", err)
	}
	defer func() { _, _ = conn.Exec(context.WithoutCancel(ctx), `RESET statement_timeout`) }()
	if _, err := conn.Exec(ctx, `SELECT pg_advisory_lock($1)`, mc.LockID); err != nil {
		return fmt.Errorf("migrate: lock: %w", err)
	}
	defer func() { _, _ = conn.Exec(context.WithoutCancel(ctx), `SELECT pg_advisory_unlock($1)`, mc.LockID) }()

	table := pgx.Identifier{mc.Table}.Sanitize()
	var tracked bool
	if err := conn.QueryRow(ctx, `SELECT to_regclass($1) IS NOT NULL`, table).Scan(&tracked); err != nil {
		return fmt.Errorf("migrate: find tracking table: %w", err)
	}
	if !tracked {
		if _, err := conn.Exec(ctx, `CREATE TABLE IF NOT EXISTS `+table+` (
			version TEXT PRIMARY KEY, applied_at TIMESTAMPTZ NOT NULL DEFAULT now())`); err != nil {
			return fmt.Errorf("migrate: tracking table: %w", err)
		}
	}
	entries, err := fs.ReadDir(mc.FS, ".")
	if err != nil {
		return fmt.Errorf("migrate: read dir: %w", err)
	}
	var names []string
	for _, e := range entries {
		n := e.Name()
		if strings.HasSuffix(n, ".sql") && !strings.HasSuffix(n, ".down.sql") {
			names = append(names, n)
		}
	}
	sort.Strings(names)

	applied, err := appliedVersions(ctx, conn, table)
	if err != nil {
		return err
	}
	if d := Diverged(applied, names); len(d) > 0 {
		return fmt.Errorf("migrate: database has migrations this release does not ship (%s): it was built from a different migration chain; deploy the matching release or recreate the database", strings.Join(d, ", "))
	}
	done := make(map[string]bool, len(applied))
	for _, a := range applied {
		done[a] = true
	}
	for _, name := range names {
		if done[name] {
			continue
		}
		if err := apply(ctx, conn, mc, table, name); err != nil {
			return err
		}
		slog.Info("migration applied", "version", name)
	}
	return nil
}

func appliedVersions(ctx context.Context, conn *pgxpool.Conn, table string) ([]string, error) {
	rows, err := conn.Query(ctx, `SELECT version FROM `+table)
	if err != nil {
		return nil, fmt.Errorf("migrate: list applied: %w", err)
	}
	applied, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("migrate: list applied: %w", err)
	}
	return applied, nil
}

func Diverged(applied, known []string) []string {
	if len(known) == 0 {
		return nil
	}
	have := make(map[string]bool, len(known))
	for _, k := range known {
		have[k] = true
	}
	newest := known[len(known)-1]
	var out []string
	for _, a := range applied {
		if !have[a] && a <= newest {
			out = append(out, a)
		}
	}
	sort.Strings(out)
	return out
}

func apply(ctx context.Context, conn *pgxpool.Conn, mc MigrateConfig, table, name string) error {
	sql, err := fs.ReadFile(mc.FS, name)
	if err != nil {
		return fmt.Errorf("migrate: read %s: %w", name, err)
	}
	tx, err := conn.Begin(ctx)
	if err != nil {
		return fmt.Errorf("migrate: begin %s: %w", name, err)
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	if _, err := tx.Exec(ctx, `SELECT set_config('lock_timeout', $1, true)`, mc.LockTimeout); err != nil {
		return fmt.Errorf("migrate: set lock_timeout for %s: %w", name, err)
	}
	if _, err := tx.Exec(ctx, string(sql)); err != nil {
		return fmt.Errorf("migrate: apply %s: %w", name, err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO `+table+` (version) VALUES ($1)`, name); err != nil {
		return fmt.Errorf("migrate: record %s: %w", name, err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("migrate: commit %s: %w", name, err)
	}
	return nil
}
