package llm

import (
	"context"
	"errors"
	"testing"
)

type fakeSink struct {
	budgetErr error
	events    []UsageEvent
}

func (f *fakeSink) CheckBudget(context.Context, string) error { return f.budgetErr }
func (f *fakeSink) Record(_ context.Context, ev UsageEvent)   { f.events = append(f.events, ev) }

type stubLLM struct {
	NoopProvider
	err   error
	calls int
}

func (s *stubLLM) Available() bool { return true }
func (s *stubLLM) Complete(context.Context, CompletionRequest) (CompletionResponse, error) {
	s.calls++
	return CompletionResponse{Model: "m-1", Usage: UsageStats{InputTokens: 7, OutputTokens: 3}}, s.err
}

func TestUsageProviderBudget(t *testing.T) {
	sink := &fakeSink{budgetErr: ErrBudgetExceeded}
	inner := &stubLLM{}
	p := NewUsageProvider(inner, sink, "prov", "cfg-model")
	ctx, trip := WithQuotaUser(WithOrg(context.Background(), "org1"), "u1")
	if _, err := p.Complete(ctx, CompletionRequest{}); !errors.Is(err, ErrBudgetExceeded) {
		t.Fatalf("err = %v", err)
	}
	if inner.calls != 0 || !trip.Tripped() || !trip.BudgetTripped() {
		t.Fatalf("calls=%d tripped=%v budget=%v", inner.calls, trip.Tripped(), trip.BudgetTripped())
	}
	if len(sink.events) != 1 || sink.events[0].Outcome != OutcomeBudget || sink.events[0].Feature != UnknownFeature || sink.events[0].UserID != "u1" {
		t.Fatalf("events = %+v", sink.events)
	}
}

func TestUsageProviderOutcomes(t *testing.T) {
	sink := &fakeSink{}
	inner := &stubLLM{}
	p := NewUsageProvider(inner, sink, "prov", "cfg-model")
	ctx := WithOrg(context.Background(), "org1")
	_, _ = p.Complete(ctx, CompletionRequest{Feature: "f"})
	inner.err = errors.New("boom")
	_, _ = p.Complete(ctx, CompletionRequest{Feature: "f"})
	inner.err = ErrQuotaExceeded
	_, _ = p.Complete(ctx, CompletionRequest{Feature: "f"})
	got := []string{sink.events[0].Outcome, sink.events[1].Outcome, sink.events[2].Outcome}
	if got[0] != OutcomeOK || got[1] != OutcomeError || got[2] != OutcomeQuota {
		t.Fatalf("outcomes = %v", got)
	}
	if e := sink.events[0]; e.Model != "m-1" || e.InputTokens != 7 || e.OutputTokens != 3 || e.OrgID != "org1" || e.Feature != "f" {
		t.Fatalf("ok event = %+v", e)
	}
}

func TestUsageProviderFailsOpen(t *testing.T) {
	sink := &fakeSink{budgetErr: errors.New("db down")}
	inner := &stubLLM{}
	p := NewUsageProvider(inner, sink, "prov", "m")
	if _, err := p.Complete(WithOrg(context.Background(), "o"), CompletionRequest{}); err != nil || inner.calls != 1 {
		t.Fatalf("err=%v calls=%d", err, inner.calls)
	}
}
