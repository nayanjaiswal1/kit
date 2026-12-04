package redistest

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

const (
	redisStartTimeout = 2 * time.Minute

	startAttempts = 3

	pingTimeout = 10 * time.Second
)

func New(t *testing.T) *redis.Client {
	t.Helper()
	var lastErr error
	for attempt := 1; attempt <= startAttempts; attempt++ {
		rdb, cleanup, err := start()
		if err == nil {
			t.Cleanup(cleanup)
			return rdb
		}
		lastErr = err
		t.Logf("testredis: attempt %d/%d: %v", attempt, startAttempts, err)
	}
	t.Fatalf("testredis: redis unreachable after %d attempts: %v", startAttempts, lastErr)
	return nil
}

func start() (*redis.Client, func(), error) {
	ctx := context.Background()
	ctr, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "redis:7-alpine",
			ExposedPorts: []string{"6379/tcp"},
			WaitingFor: wait.ForAll(
				wait.ForLog("Ready to accept connections"),
				wait.ForListeningPort("6379/tcp"),
			).WithStartupTimeoutDefault(redisStartTimeout),
		},
		Started: true,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("start container: %w", err)
	}
	terminate := func() { _ = ctr.Terminate(context.Background()) }

	host, err := ctr.Host(ctx)
	if err != nil {
		terminate()
		return nil, nil, fmt.Errorf("host: %w", err)
	}
	port, err := ctr.MappedPort(ctx, "6379/tcp")
	if err != nil {
		terminate()
		return nil, nil, fmt.Errorf("port: %w", err)
	}
	rdb := redis.NewClient(&redis.Options{Addr: fmt.Sprintf("%s:%s", host, port.Port()), MaxRetries: 3})
	pingCtx, cancel := context.WithTimeout(ctx, pingTimeout)
	defer cancel()
	if err := rdb.Ping(pingCtx).Err(); err != nil {
		_ = rdb.Close()
		terminate()
		return nil, nil, fmt.Errorf("ping: %w", err)
	}
	return rdb, func() { _ = rdb.Close(); terminate() }, nil
}
