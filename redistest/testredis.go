package redistest

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/nayanjaiswal1/kit/db/dbtest"
)

const (
	EnvURL = "TESTREDIS_URL"

	containerName     = "kit-testredis"
	containerDBs      = 1024
	redisStartTimeout = 2 * time.Minute
	startAttempts     = 3
	pingTimeout       = 10 * time.Second
	counterKey        = "redistest:next_db"
)

var server struct {
	once sync.Once
	url  string
	dbs  int64
	err  error
}

func New(t *testing.T) *redis.Client {
	t.Helper()
	server.once.Do(func() { server.url, server.dbs, server.err = connect(context.Background()) })
	if server.err != nil {
		t.Fatalf("testredis: %v", server.err)
	}
	rdb, err := open(context.Background(), server.url, server.dbs)
	if err != nil {
		t.Fatalf("testredis: %v", err)
	}
	t.Cleanup(func() {
		_ = rdb.FlushDB(context.Background()).Err()
		_ = rdb.Close()
	})
	return rdb
}

func open(ctx context.Context, url string, dbs int64) (*redis.Client, error) {
	opts, err := redis.ParseURL(url)
	if err != nil {
		return nil, fmt.Errorf("parse url: %w", err)
	}
	admin := redis.NewClient(opts)
	n, err := admin.Incr(ctx, counterKey).Result()
	_ = admin.Close()
	if err != nil {
		return nil, fmt.Errorf("allocate database: %w", err)
	}
	opts.DB = 1 + int((n-1)%(dbs-1))
	opts.MaxRetries = 3
	rdb := redis.NewClient(opts)
	if err := rdb.FlushDB(ctx).Err(); err != nil {
		_ = rdb.Close()
		return nil, fmt.Errorf("flush database %d: %w", opts.DB, err)
	}
	return rdb, nil
}

func connect(ctx context.Context) (string, int64, error) {
	url := os.Getenv(EnvURL)
	if url != "" {
		if err := dbtest.CheckURL(EnvURL, url); err != nil {
			return "", 0, err
		}
	} else {
		var err error
		if url, err = startContainer(ctx); err != nil {
			return "", 0, err
		}
	}
	opts, err := redis.ParseURL(url)
	if err != nil {
		return "", 0, fmt.Errorf("parse %s: %w", EnvURL, err)
	}
	rdb := redis.NewClient(opts)
	defer func() { _ = rdb.Close() }()
	pingCtx, cancel := context.WithTimeout(ctx, pingTimeout)
	defer cancel()
	if err := rdb.Ping(pingCtx).Err(); err != nil {
		return "", 0, fmt.Errorf("ping: %w", err)
	}
	cfg, err := rdb.ConfigGet(ctx, "databases").Result()
	if err != nil {
		return "", 0, fmt.Errorf("read databases setting: %w", err)
	}
	dbs, err := strconv.ParseInt(cfg["databases"], 10, 64)
	if err != nil || dbs < 2 {
		return "", 0, fmt.Errorf("redis needs at least 2 databases, has %q", cfg["databases"])
	}
	return url, dbs, nil
}

func startContainer(ctx context.Context) (string, error) {
	dbtest.PrepareDocker()
	var errs []error
	for attempt := 1; attempt <= startAttempts; attempt++ {
		url, err := runContainer(ctx)
		if err == nil {
			return url, nil
		}
		errs = append(errs, fmt.Errorf("attempt %d: %w", attempt, err))
	}
	return "", fmt.Errorf("redis unreachable after %d attempts: %w", startAttempts, errors.Join(errs...))
}

func runContainer(ctx context.Context) (string, error) {
	ctr, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Name:         containerName,
			Image:        "redis:7-alpine",
			Cmd:          []string{"redis-server", "--databases", strconv.Itoa(containerDBs), "--save", "", "--appendonly", "no"},
			ExposedPorts: []string{"6379/tcp"},
			WaitingFor: wait.ForAll(
				wait.ForLog("Ready to accept connections"),
				wait.ForListeningPort("6379/tcp"),
			).WithStartupTimeoutDefault(redisStartTimeout),
		},
		Started: true,
		Reuse:   true,
	})
	if err != nil {
		return "", fmt.Errorf("start container: %w", err)
	}
	host, err := ctr.Host(ctx)
	if err != nil {
		return "", fmt.Errorf("host: %w", err)
	}
	port, err := ctr.MappedPort(ctx, "6379/tcp")
	if err != nil {
		return "", fmt.Errorf("port: %w", err)
	}
	return fmt.Sprintf("redis://%s:%s/0", host, port.Port()), nil
}
