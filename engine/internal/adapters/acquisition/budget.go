package acquisition

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/mohmmedlahlali20/Talvex/engine/internal/ports"
)

// Guard enforces bounded concurrency, request/browser budgets, retry/backoff, and usage tracking.
type Guard struct {
	provider string
	budget   BudgetConfig
	sem      chan struct{}
	mu       sync.Mutex
	usage    ports.UsageSnapshot
	dayKey   string
}

func NewGuard(provider string, budget BudgetConfig) *Guard {
	conc := budget.MaxConcurrency
	if conc < 1 {
		conc = 1
	}
	if budget.Timeout <= 0 {
		budget.Timeout = 15 * time.Second
	}
	if budget.Retries < 0 {
		budget.Retries = 0
	}
	return &Guard{
		provider: provider,
		budget:   budget,
		sem:      make(chan struct{}, conc),
		usage:    ports.UsageSnapshot{Provider: provider},
		dayKey:   time.Now().UTC().Format(time.DateOnly),
	}
}

func (g *Guard) resetIfNewDay() {
	today := time.Now().UTC().Format(time.DateOnly)
	if g.dayKey != today {
		g.dayKey = today
		g.usage = ports.UsageSnapshot{Provider: g.provider}
	}
}

func (g *Guard) acquire(ctx context.Context) error {
	select {
	case g.sem <- struct{}{}:
	case <-ctx.Done():
		return ctx.Err()
	}

	g.mu.Lock()
	g.resetIfNewDay()
	if (g.budget.DailyRequests > 0 && g.usage.Requests >= g.budget.DailyRequests) ||
		(g.budget.BrowserMSLimit > 0 && g.usage.BrowserMS >= g.budget.BrowserMSLimit) {
		g.usage.BudgetBlocked++
		g.mu.Unlock()
		<-g.sem
		return ports.ErrBudgetExceeded
	}
	g.usage.Requests++
	g.mu.Unlock()
	return nil
}

func (g *Guard) release() {
	<-g.sem
}

func (g *Guard) recordSuccess(browserMS int64) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.usage.Succeeded++
	g.usage.BrowserMS += browserMS
}

func (g *Guard) recordFailure(browserMS int64) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.usage.Failed++
	g.usage.BrowserMS += browserMS
}

func (g *Guard) Usage() ports.UsageSnapshot {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.usage
}

var errTransient = errors.New("transient_provider_error")

func (g *Guard) Execute(ctx context.Context, policy ports.SourcePolicy, op func(attemptCtx context.Context) (ports.FetchResponse, error)) (ports.FetchResponse, error) {
	if !policy.Eligible() {
		return ports.FetchResponse{}, ports.ErrSourceNotEligible
	}
	if err := g.acquire(ctx); err != nil {
		return ports.FetchResponse{}, err
	}
	defer g.release()

	var lastErr error
	var totalBrowserMS int64
	for attempt := 0; attempt <= g.budget.Retries; attempt++ {
		attemptCtx, cancel := context.WithTimeout(ctx, g.budget.Timeout)
		resp, err := op(attemptCtx)
		cancel()
		totalBrowserMS += resp.BrowserMS
		if err == nil {
			g.recordSuccess(totalBrowserMS)
			return resp, nil
		}
		lastErr = err
		if !errors.Is(err, errTransient) || attempt == g.budget.Retries {
			break
		}
		backoff := time.Duration(1<<attempt) * 100 * time.Millisecond
		timer := time.NewTimer(backoff)
		select {
		case <-ctx.Done():
			timer.Stop()
			g.recordFailure(totalBrowserMS)
			return ports.FetchResponse{}, ctx.Err()
		case <-timer.C:
		}
	}
	g.recordFailure(totalBrowserMS)
	return ports.FetchResponse{}, lastErr
}

