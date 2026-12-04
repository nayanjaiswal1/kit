package llm

import (
	"context"
	"errors"
	"sync/atomic"
	"time"
)

var ErrQuotaExceeded = errors.New("ai: user quota exceeded")

type Allower interface {
	Allow(ctx context.Context, key string, max int, window time.Duration) (bool, time.Duration)
}

type QuotaTrip struct {
	tripped atomic.Bool
	budget  atomic.Bool
}

func (t *QuotaTrip) Tripped() bool { return t.tripped.Load() }

func (t *QuotaTrip) BudgetTripped() bool { return t.budget.Load() }

type quotaCtxKey struct{}

type quotaCtx struct {
	userID string
	trip   *QuotaTrip
}

func WithQuotaUser(ctx context.Context, userID string) (context.Context, *QuotaTrip) {
	trip := &QuotaTrip{}
	return context.WithValue(ctx, quotaCtxKey{}, quotaCtx{userID: userID, trip: trip}), trip
}

type QuotaProvider struct {
	LLMProvider
	limiter Allower
	perHour int
	perDay  int
}

func NewQuotaProvider(inner LLMProvider, limiter Allower, perHour, perDay int) *QuotaProvider {
	return &QuotaProvider{LLMProvider: inner, limiter: limiter, perHour: perHour, perDay: perDay}
}

func (q *QuotaProvider) Complete(ctx context.Context, req CompletionRequest) (CompletionResponse, error) {
	if qc, ok := ctx.Value(quotaCtxKey{}).(quotaCtx); ok {
		hourOK, _ := q.limiter.Allow(ctx, "llm:h:"+qc.userID, q.perHour, time.Hour)
		dayOK := false
		if hourOK {
			dayOK, _ = q.limiter.Allow(ctx, "llm:d:"+qc.userID, q.perDay, 24*time.Hour)
		}
		if !hourOK || !dayOK {
			qc.trip.tripped.Store(true)
			return CompletionResponse{}, ErrQuotaExceeded
		}
	}
	return q.LLMProvider.Complete(ctx, req)
}
