package llm

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nayanjaiswal1/kit/ratelimit"
	"github.com/redis/go-redis/v9"
)

type countingAllower struct{ n, max int }

func (c *countingAllower) Allow(context.Context, string, int, time.Duration) (bool, time.Duration) {
	c.n++
	return c.n <= c.max, time.Minute
}

func TestQuotaProvider_BlocksOverBudgetAndTripsRequest(t *testing.T) {
	p := NewQuotaProvider(&NoopProvider{}, &countingAllower{max: 2}, 1, 1)
	ctx, trip := WithQuotaUser(context.Background(), "u1")

	if _, err := p.Complete(ctx, CompletionRequest{}); !errors.Is(err, ErrAIDisabled) {
		t.Fatalf("first call should reach provider, got %v", err)
	}
	if trip.Tripped() {
		t.Fatal("trip set while within budget")
	}
	if _, err := p.Complete(ctx, CompletionRequest{}); !errors.Is(err, ErrQuotaExceeded) {
		t.Fatalf("over-budget call must be rejected, got %v", err)
	}
	if !trip.Tripped() {
		t.Fatal("trip not set after rejection")
	}
}

func TestQuotaProvider_UnattributedCallsAreNotMetered(t *testing.T) {
	a := &countingAllower{max: 0}
	p := NewQuotaProvider(&NoopProvider{}, a, 1, 1)
	if _, err := p.Complete(context.Background(), CompletionRequest{}); !errors.Is(err, ErrAIDisabled) || a.n != 0 {
		t.Fatalf("background call should skip quota, err=%v spent=%d", err, a.n)
	}
}

type countingProvider struct {
	NoopProvider
	calls atomic.Int64
}

func (c *countingProvider) Complete(context.Context, CompletionRequest) (CompletionResponse, error) {
	c.calls.Add(1)
	return CompletionResponse{}, nil
}

func TestQuotaProvider_ConcurrentCallsNeverExceedLimit(t *testing.T) {
	const budget, callers = 7, 60
	rdb := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1", MaxRetries: -1, DialTimeout: time.Second})
	t.Cleanup(func() { _ = rdb.Close() })
	inner := &countingProvider{}
	p := NewQuotaProvider(inner, ratelimit.New(rdb), budget, 1000)

	var rejected atomic.Int64
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < callers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			ctx, _ := WithQuotaUser(context.Background(), "u-concurrent")
			if _, err := p.Complete(ctx, CompletionRequest{}); errors.Is(err, ErrQuotaExceeded) {
				rejected.Add(1)
			} else if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		}()
	}
	close(start)
	wg.Wait()

	if got := inner.calls.Load(); got != budget {
		t.Fatalf("model calls = %d, want exactly %d", got, budget)
	}
	if rejected.Load() != callers-budget {
		t.Fatalf("rejected = %d, want %d", rejected.Load(), callers-budget)
	}
}
