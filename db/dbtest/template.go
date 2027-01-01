package dbtest

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/nayanjaiswal1/kit/db"
)

const (
	EnvTemplateURL    = "TESTDB_URL"
	postgresImage     = "postgres:16-alpine"
	windowsDockerHost = "npipe:////./pipe/docker_engine"
)

type Template struct {
	Container string
	Hash      string
	LockKey   int64
	Migrate   func(ctx context.Context, pool *pgxpool.Pool) error

	once  sync.Once
	err   error
	maint string
	seq   atomic.Int64
}

func (tp *Template) name() string  { return "testdb_template_" + tp.Hash[:min(12, len(tp.Hash))] }
func (tp *Template) build() string { return tp.name() + "_build" }

func (tp *Template) New(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()
	tp.once.Do(func() { tp.err = tp.setup(ctx) })
	if tp.err != nil {
		t.Fatalf("dbtest: setup: %v", tp.err)
	}
	name := fmt.Sprintf("test_%d_%d", os.Getpid(), tp.seq.Add(1))
	if err := tp.exec(ctx, `CREATE DATABASE `+pgx.Identifier{name}.Sanitize()+` TEMPLATE `+pgx.Identifier{tp.name()}.Sanitize()); err != nil {
		t.Fatalf("dbtest: create database %s: %v", name, err)
	}
	dsn, err := withDatabase(tp.maint, name)
	if err != nil {
		t.Fatalf("dbtest: dsn for %s: %v", name, err)
	}
	pool, err := db.Connect(ctx, dsn)
	if err != nil {
		t.Fatalf("dbtest: connect to %s: %v", name, err)
	}
	t.Cleanup(func() {
		pool.Close()
		if err := tp.exec(context.Background(), `DROP DATABASE IF EXISTS `+pgx.Identifier{name}.Sanitize()+` WITH (FORCE)`); err != nil {
			t.Errorf("dbtest: drop database %s: %v", name, err)
		}
	})
	return pool
}

func (tp *Template) exec(ctx context.Context, sql string, args ...any) error {
	conn, err := pgx.Connect(ctx, tp.maint)
	if err != nil {
		return fmt.Errorf("connect to maintenance db: %w", err)
	}
	defer conn.Close(ctx)
	_, err = conn.Exec(ctx, sql, args...)
	return err
}

func (tp *Template) setup(ctx context.Context) error {
	if raw := os.Getenv(EnvTemplateURL); raw != "" {
		if err := CheckURL(EnvTemplateURL, raw); err != nil {
			return err
		}
		tp.maint = raw
		return tp.ensureTemplate(ctx)
	}
	PrepareDocker()
	c, err := tcpostgres.Run(ctx, postgresImage,
		testcontainers.WithReuseByName(tp.Container),
		tcpostgres.BasicWaitStrategies(),
		testcontainers.WithTmpfs(map[string]string{"/var/lib/postgresql/data": ""}),
		testcontainers.WithCmd("postgres",
			"-c", "fsync=off",
			"-c", "full_page_writes=off",
			"-c", "synchronous_commit=off",
			"-c", "max_connections=500",
		),
	)
	if err != nil {
		return fmt.Errorf("start postgres container: %w", err)
	}
	if tp.maint, err = c.ConnectionString(ctx, "sslmode=disable"); err != nil {
		return fmt.Errorf("container connection string: %w", err)
	}
	return tp.ensureTemplate(ctx)
}

func (tp *Template) ensureTemplate(ctx context.Context) error {
	conn, err := pgx.Connect(ctx, tp.maint)
	if err != nil {
		return fmt.Errorf("connect to maintenance db: %w", err)
	}
	defer conn.Close(ctx)
	if _, err := conn.Exec(ctx, `SELECT pg_advisory_lock($1)`, tp.LockKey); err != nil {
		return fmt.Errorf("template lock: %w", err)
	}
	defer func() { _, _ = conn.Exec(context.Background(), `SELECT pg_advisory_unlock($1)`, tp.LockKey) }()

	var exists bool
	if err := conn.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = $1)`, tp.name()).Scan(&exists); err != nil {
		return fmt.Errorf("check template: %w", err)
	}
	if exists {
		return nil
	}
	build := pgx.Identifier{tp.build()}.Sanitize()
	if _, err := conn.Exec(ctx, `DROP DATABASE IF EXISTS `+build+` WITH (FORCE)`); err != nil {
		return fmt.Errorf("drop stale build database: %w", err)
	}
	if _, err := conn.Exec(ctx, `CREATE DATABASE `+build); err != nil {
		return fmt.Errorf("create build database: %w", err)
	}
	dsn, err := withDatabase(tp.maint, tp.build())
	if err != nil {
		return err
	}
	pool, err := db.Connect(ctx, dsn)
	if err != nil {
		return fmt.Errorf("connect to build database: %w", err)
	}
	err = tp.Migrate(ctx, pool)
	pool.Close()
	if err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	if _, err := conn.Exec(ctx, `ALTER DATABASE `+build+` RENAME TO `+pgx.Identifier{tp.name()}.Sanitize()); err != nil {
		return fmt.Errorf("publish template: %w", err)
	}
	return nil
}

func PrepareDocker() {
	if _, set := os.LookupEnv("TESTCONTAINERS_RYUK_DISABLED"); !set {
		_ = os.Setenv("TESTCONTAINERS_RYUK_DISABLED", "true")
	}
	if _, set := os.LookupEnv("DOCKER_HOST"); !set && runtime.GOOS == "windows" {
		_ = os.Setenv("DOCKER_HOST", windowsDockerHost)
	}
}

func withDatabase(dsn, name string) (string, error) {
	u, err := url.Parse(dsn)
	if err != nil {
		return "", fmt.Errorf("parse dsn: %w", err)
	}
	u.Path = "/" + name
	return u.String(), nil
}

var localHosts = map[string]bool{"localhost": true, "127.0.0.1": true, "::1": true, "host.docker.internal": true}

func CheckURL(env, raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("%s is not a valid URL: %w", env, err)
	}
	if !localHosts[u.Hostname()] {
		return fmt.Errorf("%s host %q is not local; refusing to run destructive tests against it", env, u.Hostname())
	}
	if app, err := url.Parse(os.Getenv("DATABASE_URL")); err == nil && app.Hostname() == u.Hostname() && u.Port() == app.Port() && u.Path == app.Path {
		return fmt.Errorf("%s points at the same database as DATABASE_URL", env)
	}
	return nil
}
