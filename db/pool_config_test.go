package db

import (
	"testing"
	"time"
)

func TestPoolConfig(t *testing.T) {
	for _, tc := range []struct {
		url, timeout string
		maxConns     int32
	}{
		{"postgres://u:p@localhost/d", defaultStatementTimeout, defaultMaxConns},
		{"postgres://u:p@localhost/d?pool_max_conns=7&statement_timeout=5000", "5000", 7},
	} {
		cfg, err := poolConfig(tc.url)
		if err != nil {
			t.Fatal(err)
		}
		if got := cfg.ConnConfig.RuntimeParams["statement_timeout"]; got != tc.timeout || cfg.MaxConns != tc.maxConns {
			t.Errorf("%s: statement_timeout=%s max=%d, want %s and %d", tc.url, got, cfg.MaxConns, tc.timeout, tc.maxConns)
		}
	}
}

func TestPoolConfigKeepsURLPoolSettings(t *testing.T) {
	cfg, err := poolConfig("postgres://u:p@localhost/d?pool_min_conns=5&pool_max_conn_lifetime=10m&pool_max_conn_idle_time=1m")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.MinConns != 5 || cfg.MaxConnLifetime != 10*time.Minute || cfg.MaxConnIdleTime != time.Minute {
		t.Errorf("min=%d lifetime=%s idle=%s, want 5, 10m, 1m", cfg.MinConns, cfg.MaxConnLifetime, cfg.MaxConnIdleTime)
	}
	def, err := poolConfig("postgres://u:p@localhost/d")
	if err != nil {
		t.Fatal(err)
	}
	if def.MinConns != defaultMinConns || def.MaxConnLifetime != defaultMaxConnLifetime || def.MaxConnIdleTime != defaultMaxConnIdleTime {
		t.Errorf("defaults not applied: %+v", def)
	}
}
