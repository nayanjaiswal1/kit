package db

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestPingUntilReady(t *testing.T) {
	t.Run("retries until the database answers", func(t *testing.T) {
		calls := 0
		ping := func(context.Context) error {
			calls++
			if calls < 3 {
				return errors.New("no such host")
			}
			return nil
		}
		if err := pingUntilReady(context.Background(), ping, time.Millisecond, time.Second); err != nil {
			t.Fatalf("want success after retries, got %v", err)
		}
		if calls != 3 {
			t.Fatalf("want 3 pings, got %d", calls)
		}
	})

	t.Run("gives up with the last error after the timeout", func(t *testing.T) {
		want := errors.New("no such host")
		err := pingUntilReady(context.Background(), func(context.Context) error { return want }, time.Millisecond, 20*time.Millisecond)
		if !errors.Is(err, want) {
			t.Fatalf("want %v, got %v", want, err)
		}
	})
}
