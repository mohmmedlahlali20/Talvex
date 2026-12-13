package acquisition

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mohmmedlahlali20/Talvex/engine/internal/ports"
)

func approvedPolicy() ports.SourcePolicy {
	return ports.SourcePolicy{SourceCode: "SRC-09", Enabled: true, AssessmentStatus: "APPROVED"}
}

func TestCloudflareBrowserProviderRetriesAndMonitorsUsage(t *testing.T) {
	var attempts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-secret-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.URL.Path != "/accounts/acc-123/browser-rendering/content" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		n := attempts.Add(1)
		if n == 1 {
			w.Header().Set("X-Browser-Ms", "120")
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Browser-Ms", "340")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success": true,
			"result":  "<html><body><h1>Data Analyst</h1></body></html>",
		})
	}))
	defer srv.Close()

	p := NewCloudflareBrowserProvider(CloudflareConfig{
		AccountID: "acc-123",
		APIToken:  "test-secret-token",
		BaseURL:   srv.URL,
		Budget: BudgetConfig{
			MaxConcurrency: 2,
			Timeout:        2 * time.Second,
			Retries:        2,
			DailyRequests:  10,
			BrowserMSLimit: 5000,
		},
	}, srv.Client())

	resp, err := p.Fetch(context.Background(), ports.FetchRequest{
		Policy: approvedPolicy(),
		URL:    "https://authorized.example.test/jobs",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(string(resp.Body), "Data Analyst") || resp.Provider != "cloudflare_browser" {
		t.Fatalf("unexpected response: %+v", resp)
	}
	usage := p.Usage()
	if usage.Requests != 1 || usage.Succeeded != 1 || usage.Failed != 0 || usage.BrowserMS != 460 {
		t.Fatalf("unexpected usage snapshot: %+v", usage)
	}
}

func TestCloudflareRefusesDisabledOrRestrictedSourcesAndNeverLeaksToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer srv.Close()

	p := NewCloudflareBrowserProvider(CloudflareConfig{
		AccountID: "acc-123",
		APIToken:  "super-secret-cf-token",
		BaseURL:   srv.URL,
		Budget:    BudgetConfig{MaxConcurrency: 1, Timeout: time.Second, Retries: 2, DailyRequests: 5},
	}, srv.Client())

	_, err := p.Fetch(context.Background(), ports.FetchRequest{
		Policy: ports.SourcePolicy{SourceCode: "SRC-01", Enabled: false, AssessmentStatus: "RESTRICTED"},
		URL:    "https://restricted.example.test/jobs",
	})
	if !errors.Is(err, ports.ErrSourceNotEligible) {
		t.Fatalf("expected ErrSourceNotEligible, got %v", err)
	}

	_, err = p.Fetch(context.Background(), ports.FetchRequest{
		Policy: approvedPolicy(),
		URL:    "https://approved-but-403.example.test/jobs",
	})
	if !errors.Is(err, ports.ErrAccessRestricted) {
		t.Fatalf("expected ErrAccessRestricted, got %v", err)
	}
	if strings.Contains(err.Error(), "super-secret-cf-token") {
		t.Fatal("error leaked Cloudflare token")
	}
}

func TestCloudflareEnforcesBoundedConcurrencyAndBudgets(t *testing.T) {
	var active atomic.Int32
	var maxActive atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cur := active.Add(1)
		for {
			prev := maxActive.Load()
			if cur <= prev || maxActive.CompareAndSwap(prev, cur) {
				break
			}
		}
		time.Sleep(40 * time.Millisecond)
		active.Add(-1)
		w.Header().Set("X-Browser-Ms", "200")
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<html>ok</html>"))
	}))
	defer srv.Close()

	p := NewCloudflareBrowserProvider(CloudflareConfig{
		AccountID: "acc-123",
		APIToken:  "token",
		BaseURL:   srv.URL,
		Budget: BudgetConfig{
			MaxConcurrency: 2,
			Timeout:        2 * time.Second,
			Retries:        0,
			DailyRequests:  4,
			BrowserMSLimit: 10000,
		},
	}, srv.Client())

	var wg sync.WaitGroup
	errs := make(chan error, 5)
	for range 5 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := p.Fetch(context.Background(), ports.FetchRequest{
				Policy: approvedPolicy(),
				URL:    "https://authorized.example.test/page",
			})
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)

	budgetErrors := 0
	for err := range errs {
		if errors.Is(err, ports.ErrBudgetExceeded) {
			budgetErrors++
		} else if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if maxActive.Load() > 2 {
		t.Fatalf("concurrency exceeded limit 2: got %d", maxActive.Load())
	}
	if budgetErrors != 1 {
		t.Fatalf("expected exactly 1 budget exceeded error, got %d", budgetErrors)
	}
	usage := p.Usage()
	if usage.BudgetBlocked != 1 || usage.Succeeded != 4 {
		t.Fatalf("unexpected budget usage: %+v", usage)
	}
}

func TestCloudflareTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(150 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	p := NewCloudflareBrowserProvider(CloudflareConfig{
		AccountID: "acc-123",
		APIToken:  "token",
		BaseURL:   srv.URL,
		Budget:    BudgetConfig{MaxConcurrency: 1, Timeout: 30 * time.Millisecond, Retries: 0, DailyRequests: 5},
	}, srv.Client())

	_, err := p.Fetch(context.Background(), ports.FetchRequest{
		Policy: approvedPolicy(),
		URL:    "https://slow.example.test/page",
	})
	if !errors.Is(err, ports.ErrProviderTimeout) {
		t.Fatalf("expected ErrProviderTimeout, got %v", err)
	}
}

func TestDirectHTTPAndRSSSanitizeTransiently(t *testing.T) {
	rssBody := `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0"><channel><title>Authorized Feed</title>
<item>
  <guid>https://source.example.test/jobs/42</guid>
  <title>Ingénieur DevOps contact ops@example.ma</title>
  <link>https://source.example.test/jobs/42</link>
  <author>Jane Recruiter</author>
  <description>Join Acme Corp! Call +212 6 11 22 33 44</description>
  <category>Technologie</category>
  <pubDate>Sun, 13 Dec 2026 10:00:00 +0000</pubDate>
</item>
</channel></rss>`

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/rss+xml")
		_, _ = w.Write([]byte(rssBody))
	}))
	defer srv.Close()

	rss := NewRSSProvider(BudgetConfig{MaxConcurrency: 1, Timeout: time.Second, DailyRequests: 5}, srv.Client())
	resp, err := rss.Fetch(context.Background(), ports.FetchRequest{Policy: approvedPolicy(), URL: srv.URL})
	if err != nil {
		t.Fatalf("rss fetch failed: %v", err)
	}
	postings, err := ParseRSSFeed("SRC-08", resp.Body)
	if err != nil || len(postings) != 1 {
		t.Fatalf("unexpected parsed rss postings: %+v, err=%v", postings, err)
	}
	p := postings[0]
	if strings.Contains(p.ID, "https://") {
		t.Fatalf("posting ID must not leak source URL: %s", p.ID)
	}
	if p.Fields["title"][0] != "Ingénieur DevOps contact" {
		t.Fatalf("unexpected sanitized title: %q", p.Fields["title"][0])
	}
	if len(p.Minimization.StrippedFields) != 3 || p.Minimization.PIIRedactions != 1 {
		t.Fatalf("unexpected minimization report: %+v", p.Minimization)
	}

	httpProvider := NewDirectHTTPProvider(BudgetConfig{MaxConcurrency: 1, Timeout: time.Second, DailyRequests: 5}, srv.Client())
	httpResp, err := httpProvider.Fetch(context.Background(), ports.FetchRequest{Policy: approvedPolicy(), URL: srv.URL})
	if err != nil || httpResp.Provider != "http" {
		t.Fatalf("http provider failed: %+v, err=%v", httpResp, err)
	}
}
