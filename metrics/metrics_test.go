package metrics

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

func TestMiddlewarePreservesFlusher(t *testing.T) {
	s := New("t", prometheus.NewRegistry())
	var flushable bool
	h := s.Middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, flushable = w.(http.Flusher)
	}))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
	if !flushable {
		t.Fatal("middleware hides http.Flusher from handlers (SSE endpoints return 500)")
	}
}

func TestRegisterPoolTwiceDoesNotPanicAndReplacesPool(t *testing.T) {
	s := New("t", prometheus.NewRegistry())
	first, second := &pgxpool.Pool{}, &pgxpool.Pool{}
	s.RegisterPool(first)
	s.RegisterPool(second)
	if s.Pool() != second {
		t.Fatal("RegisterPool did not replace the pool")
	}
}

func TestNamesKeepNamespace(t *testing.T) {
	reg := prometheus.NewRegistry()
	s := New("mindforge", reg)
	s.RecordJobRun("h", "ok", 0)
	n, err := testutil.GatherAndCount(reg, "mindforge_job_runs_total")
	if err != nil || n != 1 {
		t.Fatalf("mindforge_job_runs_total count=%d err=%v", n, err)
	}
}
