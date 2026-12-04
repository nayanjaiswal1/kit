package llm

import (
	"context"
	"errors"
	"log/slog"
	"time"
)

var ErrBudgetExceeded = errors.New("ai: org monthly budget exceeded")

const (
	OutcomeOK     = "ok"
	OutcomeError  = "error"
	OutcomeQuota  = "quota"
	OutcomeBudget = "budget"
)

const UnknownFeature = "unknown"

type UsageEvent struct {
	OrgID, UserID, Provider, Model, Feature, Outcome string
	InputTokens, OutputTokens                        int
	Latency                                          time.Duration
}

type UsageSink interface {
	CheckBudget(ctx context.Context, orgID string) error

	Record(ctx context.Context, ev UsageEvent)
}

type orgCtxKey struct{}

func WithOrg(ctx context.Context, orgID string) context.Context {
	return context.WithValue(ctx, orgCtxKey{}, orgID)
}

func OrgFrom(ctx context.Context) string {
	id, _ := ctx.Value(orgCtxKey{}).(string)
	return id
}

type UsageProvider struct {
	LLMProvider
	sink     UsageSink
	provider string
	model    string
}

func NewUsageProvider(inner LLMProvider, sink UsageSink, provider, model string) *UsageProvider {
	return &UsageProvider{LLMProvider: inner, sink: sink, provider: provider, model: model}
}

func (u *UsageProvider) Complete(ctx context.Context, req CompletionRequest) (CompletionResponse, error) {
	if !u.LLMProvider.Available() {
		return u.LLMProvider.Complete(ctx, req)
	}
	ev := UsageEvent{OrgID: OrgFrom(ctx), Provider: u.provider, Model: u.model, Feature: req.Feature}
	if qc, ok := ctx.Value(quotaCtxKey{}).(quotaCtx); ok {
		ev.UserID = qc.userID
	}
	if ev.Feature == "" {
		ev.Feature = UnknownFeature
	}

	if ev.OrgID != "" {
		if err := u.sink.CheckBudget(ctx, ev.OrgID); err != nil {
			if !errors.Is(err, ErrBudgetExceeded) {
				slog.ErrorContext(ctx, "ai: budget check failed", "org_id", ev.OrgID, "error", err)
			} else {
				if qc, ok := ctx.Value(quotaCtxKey{}).(quotaCtx); ok {
					qc.trip.tripped.Store(true)
					qc.trip.budget.Store(true)
				}
				ev.Outcome = OutcomeBudget
				u.sink.Record(ctx, ev)
				return CompletionResponse{}, err
			}
		}
	}

	start := time.Now()
	resp, err := u.LLMProvider.Complete(ctx, req)
	ev.Latency = time.Since(start)
	switch {
	case errors.Is(err, ErrQuotaExceeded):
		ev.Outcome = OutcomeQuota
		ev.Latency = 0
	case err != nil:
		ev.Outcome = OutcomeError
	default:
		ev.Outcome = OutcomeOK
		ev.InputTokens, ev.OutputTokens = resp.Usage.InputTokens, resp.Usage.OutputTokens
		if resp.Model != "" {
			ev.Model = resp.Model
		}
	}
	u.sink.Record(ctx, ev)
	return resp, err
}
