package acquisition

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/mohmmedlahlali20/Talvex/engine/internal/domain"
	"github.com/mohmmedlahlali20/Talvex/engine/internal/ports"
)

const talvexUserAgent = "TalvexBot/1.0 (+authorized-analytics-only)"

type DirectHTTPProvider struct {
	client *http.Client
	guard  *Guard
}

func NewDirectHTTPProvider(budget BudgetConfig, client *http.Client) *DirectHTTPProvider {
	if client == nil {
		client = &http.Client{}
	}
	return &DirectHTTPProvider{
		client: client,
		guard:  NewGuard("http", budget),
	}
}

func (p *DirectHTTPProvider) Name() string { return "http" }

func (p *DirectHTTPProvider) Usage() ports.UsageSnapshot { return p.guard.Usage() }

func (p *DirectHTTPProvider) Fetch(ctx context.Context, req ports.FetchRequest) (ports.FetchResponse, error) {
	return fetchDirect(ctx, p.Name(), p.client, p.guard, req, "text/html, application/json;q=0.9")
}

type RSSProvider struct {
	client *http.Client
	guard  *Guard
}

func NewRSSProvider(budget BudgetConfig, client *http.Client) *RSSProvider {
	if client == nil {
		client = &http.Client{}
	}
	return &RSSProvider{
		client: client,
		guard:  NewGuard("rss", budget),
	}
}

func (p *RSSProvider) Name() string { return "rss" }

func (p *RSSProvider) Usage() ports.UsageSnapshot { return p.guard.Usage() }

func (p *RSSProvider) Fetch(ctx context.Context, req ports.FetchRequest) (ports.FetchResponse, error) {
	return fetchDirect(ctx, p.Name(), p.client, p.guard, req, "application/rss+xml, application/atom+xml, application/xml, text/xml")
}

func fetchDirect(ctx context.Context, name string, client *http.Client, guard *Guard, req ports.FetchRequest, accept string) (ports.FetchResponse, error) {
	parsed, err := url.Parse(req.URL)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Hostname() == "" {
		return ports.FetchResponse{}, errors.New("invalid_target_url")
	}

	return guard.Execute(ctx, req.Policy, func(attemptCtx context.Context) (ports.FetchResponse, error) {
		started := time.Now()
		httpReq, err := http.NewRequestWithContext(attemptCtx, http.MethodGet, req.URL, nil)
		if err != nil {
			return ports.FetchResponse{}, errors.New("http_request_build_failed")
		}
		httpReq.Header.Set("User-Agent", talvexUserAgent)
		httpReq.Header.Set("Accept", accept)
		for k, v := range req.Headers {
			httpReq.Header.Set(k, v)
		}

		resp, err := client.Do(httpReq)
		elapsed := time.Since(started).Milliseconds()
		if err != nil {
			if errors.Is(attemptCtx.Err(), context.DeadlineExceeded) {
				return ports.FetchResponse{}, fmt.Errorf("%w: %w", errTransient, ports.ErrProviderTimeout)
			}
			return ports.FetchResponse{}, fmt.Errorf("%w: http_transport_error", errTransient)
		}
		defer resp.Body.Close()

		if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusUnavailableForLegalReasons {
			return ports.FetchResponse{}, ports.ErrAccessRestricted
		}
		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
			return ports.FetchResponse{}, fmt.Errorf("%w: http_status_%d", errTransient, resp.StatusCode)
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return ports.FetchResponse{}, fmt.Errorf("http_status_%d", resp.StatusCode)
		}

		body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
		if err != nil {
			return ports.FetchResponse{}, fmt.Errorf("%w: http_body_read_failed", errTransient)
		}
		return ports.FetchResponse{
			Provider:    name,
			StatusCode:  resp.StatusCode,
			ContentType: resp.Header.Get("Content-Type"),
			Body:        body,
			DurationMS:  elapsed,
			FetchedAt:   time.Now().UTC(),
			Headers:     map[string]string{"X-Talvex-Next-Page": resp.Header.Get("X-Talvex-Next-Page")},
		}, nil
	})
}

// ParseRSSFeed transiently parses an RSS 2.0 feed and yields privacy-minimized RawJobPosting envelopes.
func ParseRSSFeed(source string, xmlBytes []byte) ([]domain.RawJobPosting, error) {
	var feed struct {
		Channel struct {
			Items []struct {
				GUID        string   `xml:"guid"`
				Title       string   `xml:"title"`
				Link        string   `xml:"link"`
				Author      string   `xml:"author"`
				Description string   `xml:"description"`
				PubDate     string   `xml:"pubDate"`
				Categories  []string `xml:"category"`
			} `xml:"item"`
		} `xml:"channel"`
	}
	if err := xml.Unmarshal(xmlBytes, &feed); err != nil {
		return nil, errors.New("invalid_rss_feed")
	}

	out := make([]domain.RawJobPosting, 0, len(feed.Channel.Items))
	for idx, item := range feed.Channel.Items {
		idSource := strings.TrimSpace(item.GUID)
		if idSource == "" {
			idSource = fmt.Sprintf("%s-%d-%s", source, idx, strings.TrimSpace(item.Title))
		}
		// Never persist URLs or GUID URLs as posting IDs; hash deterministically if URL-shaped.
		id := idSource
		if strings.Contains(idSource, "://") || strings.Contains(idSource, "@") {
			id = "rss-" + domain.Hash([]byte(idSource))[:16]
		}

		rawFields := map[string][]string{
			"title": {item.Title},
		}
		if item.Link != "" {
			rawFields["canonical_url"] = []string{item.Link}
		}
		if item.Author != "" {
			rawFields["recruiter"] = []string{item.Author}
		}
		if item.Description != "" {
			rawFields["description"] = []string{item.Description}
		}
		if pub := parseRSSDate(item.PubDate); pub != "" {
			rawFields["published_at"] = []string{pub}
		}
		if len(item.Categories) > 0 {
			rawFields["sector"] = item.Categories[:1]
		}

		sanitized, report := domain.SanitizeFields(rawFields, []byte(item.Title+"|"+item.PubDate), "rss")
		out = append(out, domain.RawJobPosting{
			Version:      domain.Version,
			Source:       source,
			ID:           id,
			Fields:       sanitized,
			Minimization: report,
		})
	}
	return out, nil
}

func parseRSSDate(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	for _, layout := range []string{time.RFC1123Z, time.RFC1123, time.RFC3339, time.DateOnly} {
		if t, err := time.Parse(layout, value); err == nil {
			return t.UTC().Format(time.DateOnly)
		}
	}
	return ""
}
