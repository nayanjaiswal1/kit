package db

import "testing"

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
