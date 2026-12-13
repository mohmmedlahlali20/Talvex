package ports

import (
	"context"
	"errors"
	"time"
)

var (
	ErrSourceNotEligible  = errors.New("source_not_eligible")
	ErrBudgetExceeded     = errors.New("provider_budget_exceeded")
	ErrAccessRestricted   = errors.New("source_access_restricted")
	ErrProviderTimeout    = errors.New("provider_timeout")
	ErrCredentialsMissing = errors.New("provider_credentials_missing")
)

type SourcePolicy struct {
	SourceCode       string
	Enabled          bool
	AssessmentStatus string
}

func (p SourcePolicy) Eligible() bool {
	return p.Enabled && p.AssessmentStatus == "APPROVED"
}

type FetchRequest struct {
	Policy    SourcePolicy
	URL       string
	Headers   map[string]string
	RenderJS  bool
	WaitUntil string
}

type FetchResponse struct {
	Provider    string
	StatusCode  int
	ContentType string
	Body        []byte
	DurationMS  int64
	BrowserMS   int64
	FetchedAt   time.Time
	Headers     map[string]string
}

type UsageSnapshot struct {
	Provider      string `json:"provider"`
	Requests      int    `json:"requests"`
	Succeeded     int    `json:"succeeded"`
	Failed        int    `json:"failed"`
	BudgetBlocked int    `json:"budget_blocked"`
	BrowserMS     int64  `json:"browser_ms"`
}

type AcquisitionProvider interface {
	Name() string
	Fetch(ctx context.Context, req FetchRequest) (FetchResponse, error)
	Usage() UsageSnapshot
}
