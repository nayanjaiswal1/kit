package ratelimit

import (
	"context"
	"fmt"
	"math/rand/v2"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

const slidingWindowScript = `
local key    = KEYS[1]
local now    = tonumber(ARGV[1])
local window = tonumber(ARGV[2])
local max    = tonumber(ARGV[3])
local member = ARGV[4]
local cutoff = now - window
redis.call('ZREMRANGEBYSCORE', key, 0, cutoff)
local count = redis.call('ZCARD', key)
if count < max then
    redis.call('ZADD', key, now, member)
    redis.call('PEXPIRE', key, window)
    return 0
end
local oldest = redis.call('ZRANGE', key, 0, 0, 'WITHSCORES')
return (tonumber(oldest[2]) + window) - now
`

type Limiter struct {
	rdb      *redis.Client
	script   *redis.Script
	fallback *inMemorySlidingWindow
}

func New(rdb *redis.Client) *Limiter {
	return &Limiter{
		rdb:      rdb,
		script:   redis.NewScript(slidingWindowScript),
		fallback: newInMemorySlidingWindow(),
	}
}

func (l *Limiter) Allow(ctx context.Context, key string, max int, window time.Duration) (bool, time.Duration) {
	now := time.Now()
	windowMs := window.Milliseconds()

	member := fmt.Sprintf("%d-%d", now.UnixNano(), rand.Uint64())

	result, err := l.script.Run(ctx, l.rdb, []string{key},
		now.UnixMilli(), windowMs, max, member,
	).Int64()
	if err != nil {
		return l.fallback.allow(key, max, windowMs)
	}
	if result == 0 {
		return true, 0
	}
	return false, time.Duration(result) * time.Millisecond
}

func RetryAfterSeconds(wait time.Duration) int {
	if wait <= 0 {
		return 1
	}
	secs := int(wait / time.Second)
	if wait%time.Second != 0 {
		secs++
	}
	return secs
}

type inMemorySlidingWindow struct {
	mu      sync.Mutex
	buckets map[string][]int64
	lastGC  time.Time
}

func newInMemorySlidingWindow() *inMemorySlidingWindow {
	return &inMemorySlidingWindow{buckets: make(map[string][]int64), lastGC: time.Now()}
}

func (s *inMemorySlidingWindow) allow(key string, max int, windowMs int64) (bool, time.Duration) {
	now := time.Now().UnixMilli()
	cutoff := now - windowMs
	s.mu.Lock()
	defer s.mu.Unlock()

	s.gcLocked(now, windowMs)

	ts := s.buckets[key]

	i := 0
	for i < len(ts) && ts[i] <= cutoff {
		i++
	}
	ts = ts[i:]
	if len(ts) >= max {
		s.buckets[key] = ts
		waitMs := ts[0] + windowMs - now
		return false, time.Duration(waitMs) * time.Millisecond
	}
	s.buckets[key] = append(ts, now)
	return true, 0
}

func (s *inMemorySlidingWindow) gcLocked(nowMs, windowMs int64) {
	now := time.Now()
	if now.Sub(s.lastGC) < time.Minute {
		return
	}
	s.lastGC = now
	cutoff := nowMs - windowMs
	for k, ts := range s.buckets {
		if len(ts) == 0 || ts[len(ts)-1] <= cutoff {
			delete(s.buckets, k)
		}
	}
}
