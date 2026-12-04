package metrics

import (
	"context"
	"net"
	"net/http"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/redis/go-redis/v9"
)

var ioBuckets = []float64{.001, .0025, .005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5}

type Set struct {
	factory   promauto.Factory
	namespace string

	dbQuery, dbConnect, redisCmd, redisDial prometheus.Histogram

	httpRequests *prometheus.CounterVec
	httpDuration *prometheus.HistogramVec
	jobRuns      *prometheus.CounterVec
	jobDuration  *prometheus.HistogramVec

	pool     atomic.Pointer[pgxpool.Pool]
	poolOnce sync.Once
}

func New(namespace string, reg prometheus.Registerer) *Set {
	f := promauto.With(reg)
	h := func(name, help string) prometheus.Histogram {
		return f.NewHistogram(prometheus.HistogramOpts{Namespace: namespace, Name: name, Help: help, Buckets: ioBuckets})
	}
	return &Set{
		factory:   f,
		namespace: namespace,
		dbQuery:   h("db_query_duration_seconds", "Postgres query round-trip time as seen by pgx (excludes waiting for a pool connection)."),
		dbConnect: h("db_connect_duration_seconds", "Time to open one new Postgres connection (TCP + TLS + auth)."),
		redisCmd:  h("redis_cmd_duration_seconds", "Redis command or pipeline round-trip time."),
		redisDial: h("redis_dial_duration_seconds", "Time to open one new Redis connection (TCP + TLS)."),
		httpRequests: f.NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace, Name: "http_requests_total",
			Help: "Total HTTP requests, by method, route pattern, and status code.",
		}, []string{"method", "route", "status"}),
		httpDuration: f.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: namespace, Name: "http_request_duration_seconds",
			Help: "HTTP request duration in seconds, by method and route pattern.", Buckets: prometheus.DefBuckets,
		}, []string{"method", "route"}),
		jobRuns: f.NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace, Name: "job_runs_total",
			Help: "Total background job runs, by handler and final status.",
		}, []string{"handler", "status"}),
		jobDuration: f.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: namespace, Name: "job_duration_seconds",
			Help:    "Background job execution duration in seconds, by handler.",
			Buckets: []float64{.1, .5, 1, 2, 5, 10, 30, 60, 120, 300},
		}, []string{"handler"}),
	}
}

func Handler() http.Handler { return promhttp.Handler() }

func (s *Set) RecordJobRun(handler, status string, d time.Duration) {
	s.jobRuns.WithLabelValues(handler, status).Inc()
	s.jobDuration.WithLabelValues(handler).Observe(d.Seconds())
}

func (s *Set) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		route := "unmatched"
		if rc := chi.RouteContext(r.Context()); rc != nil && rc.RoutePattern() != "" {
			route = rc.RoutePattern()
		}
		s.httpDuration.WithLabelValues(r.Method, route).Observe(time.Since(start).Seconds())
		s.httpRequests.WithLabelValues(r.Method, route, strconv.Itoa(rec.status)).Inc()
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (r *statusRecorder) Flush() {
	if f, ok := r.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (r *statusRecorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

func (s *Set) Pool() *pgxpool.Pool { return s.pool.Load() }

func (s *Set) RegisterPool(pool *pgxpool.Pool) {
	s.pool.Store(pool)
	s.poolOnce.Do(func() {
		stat := func(f func(*pgxpool.Stat) float64) func() float64 {
			return func() float64 {
				if p := s.pool.Load(); p != nil {
					return f(p.Stat())
				}
				return 0
			}
		}
		counter := func(name, help string, f func(*pgxpool.Stat) float64) {
			s.factory.NewCounterFunc(prometheus.CounterOpts{Namespace: s.namespace, Name: name, Help: help}, stat(f))
		}
		gauge := func(name, help string, f func(*pgxpool.Stat) float64) {
			s.factory.NewGaugeFunc(prometheus.GaugeOpts{Namespace: s.namespace, Name: name, Help: help}, stat(f))
		}
		counter("db_pool_acquire_total", "Pool connection acquires.", func(st *pgxpool.Stat) float64 { return float64(st.AcquireCount()) })
		counter("db_pool_acquire_seconds_total", "Total time spent waiting to acquire a pool connection.", func(st *pgxpool.Stat) float64 { return st.AcquireDuration().Seconds() })
		counter("db_pool_empty_acquire_total", "Acquires that had to wait because no idle connection existed.", func(st *pgxpool.Stat) float64 { return float64(st.EmptyAcquireCount()) })
		counter("db_pool_new_conns_total", "Connections opened over the pool's lifetime.", func(st *pgxpool.Stat) float64 { return float64(st.NewConnsCount()) })
		gauge("db_pool_idle_conns", "Idle pool connections.", func(st *pgxpool.Stat) float64 { return float64(st.IdleConns()) })
		gauge("db_pool_acquired_conns", "Pool connections currently in use.", func(st *pgxpool.Stat) float64 { return float64(st.AcquiredConns()) })
	})
}

type startKey struct{}

type dbTracer struct{ s *Set }

func (s *Set) Tracer() pgx.QueryTracer { return dbTracer{s} }

func (t dbTracer) TraceQueryStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryStartData) context.Context {
	return context.WithValue(ctx, startKey{}, time.Now())
}

func (t dbTracer) TraceQueryEnd(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryEndData) {
	if start, ok := ctx.Value(startKey{}).(time.Time); ok {
		t.s.dbQuery.Observe(time.Since(start).Seconds())
	}
}

func (t dbTracer) TraceConnectStart(ctx context.Context, _ pgx.TraceConnectStartData) context.Context {
	return context.WithValue(ctx, startKey{}, time.Now())
}

func (t dbTracer) TraceConnectEnd(ctx context.Context, _ pgx.TraceConnectEndData) {
	if start, ok := ctx.Value(startKey{}).(time.Time); ok {
		t.s.dbConnect.Observe(time.Since(start).Seconds())
	}
}

type redisHook struct{ s *Set }

func (s *Set) RedisHook() redis.Hook { return redisHook{s} }

func (h redisHook) DialHook(next redis.DialHook) redis.DialHook {
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		start := time.Now()
		conn, err := next(ctx, network, addr)
		h.s.redisDial.Observe(time.Since(start).Seconds())
		return conn, err
	}
}

func (h redisHook) ProcessHook(next redis.ProcessHook) redis.ProcessHook {
	return func(ctx context.Context, cmd redis.Cmder) error {
		start := time.Now()
		err := next(ctx, cmd)
		h.s.redisCmd.Observe(time.Since(start).Seconds())
		return err
	}
}

func (h redisHook) ProcessPipelineHook(next redis.ProcessPipelineHook) redis.ProcessPipelineHook {
	return func(ctx context.Context, cmds []redis.Cmder) error {
		start := time.Now()
		err := next(ctx, cmds)
		h.s.redisCmd.Observe(time.Since(start).Seconds())
		return err
	}
}
