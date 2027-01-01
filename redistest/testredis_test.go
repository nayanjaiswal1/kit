package redistest

import (
	"context"
	"testing"
)

func TestEachTestGetsAnEmptyPrivateDatabase(t *testing.T) {
	ctx := context.Background()
	a, b := New(t), New(t)
	if a.Options().DB == b.Options().DB || a.Options().DB == 0 {
		t.Fatalf("databases a=%d b=%d, want distinct and not 0", a.Options().DB, b.Options().DB)
	}
	if err := a.Set(ctx, "k", "a", 0).Err(); err != nil {
		t.Fatal(err)
	}
	if n, err := b.Exists(ctx, "k").Result(); err != nil || n != 0 {
		t.Fatalf("b sees a's key: n=%d err=%v", n, err)
	}
	if n, err := b.DBSize(ctx).Result(); err != nil || n != 0 {
		t.Fatalf("b not empty: n=%d err=%v", n, err)
	}
}

func TestEnvURLMustBeLocal(t *testing.T) {
	t.Setenv(EnvURL, "redis://cache.example.com:6379/0")
	if _, _, err := connect(context.Background()); err == nil {
		t.Fatal("remote TESTREDIS_URL accepted")
	}
}
