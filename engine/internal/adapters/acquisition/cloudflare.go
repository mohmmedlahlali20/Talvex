package acquisition

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/mohmmedlahlali20/Talvex/engine/internal/ports"
)

const maxResponseBytes = 4 << 20 // 4 MiB transient cap

type CloudflareBrowserProvider struct {
	cfg    CloudflareConfig
	client *http.Client
	guard  *Guard
}

func NewCloudflareBrowserProvider(cfg CloudflareConfig, client *http.Client) *CloudflareBrowserProvider {
	if client == nil {
		client = &http.Client{}
	}
	return &CloudflareBrowserProvider{
		cfg:    cfg,
		client: client,
		guard:  NewGuard("cloudflare_browser", cfg.Budget),
	}
}

func (p *CloudflareBrowserProvider) Name() string { return "cloudflare_browser" }

func (p *CloudflareBrowserProvider) Usage() ports.UsageSnapshot { return p.guard.Usage() }

func (p *CloudflareBrowserProvider) Fetch(ctx context.Context, req ports.FetchRequest) (ports.FetchResponse, error) {
	if p.cfg.AccountID == "" || p.cfg.APIToken == "" {
		return ports.FetchResponse{}, ports.ErrCredentialsMissing
	}
	parsed, err := url.Parse(req.URL)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Hostname() == "" {
		return ports.FetchResponse{}, errors.New("invalid_target_url")
	}
	endpoint := fmt.Sprintf("%s/accounts/%s/browser-run/content", strings.TrimRight(p.cfg.BaseURL, "/"), url.PathEscape(p.cfg.AccountID))
	timeoutMS := p.cfg.Budget.Timeout.Milliseconds()
	if timeoutMS <= 0 {
		timeoutMS = 15000
	}
	payload := map[string]any{
		"url":                 req.URL,
		"rejectResourceTypes": []string{"image", "stylesheet", "font", "media"},
		"gotoOptions": map[string]any{
			"waitUntil": waitUntilOrDefault(req.WaitUntil),
			"timeout":   timeoutMS,
		},
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return ports.FetchResponse{}, err
	}

	return p.guard.Execute(ctx, req.Policy, func(attemptCtx context.Context) (ports.FetchResponse, error) {
		started := time.Now()
		httpReq, err := http.NewRequestWithContext(attemptCtx, http.MethodPost, endpoint, bytes.NewReader(encoded))
		if err != nil {
			return ports.FetchResponse{}, errors.New("cloudflare_request_build_failed")
		}
		httpReq.Header.Set("Authorization", "Bearer "+p.cfg.APIToken)
		httpReq.Header.Set("Content-Type", "application/json")
		httpReq.Header.Set("Accept", "application/json, text/html")

		resp, err := p.client.Do(httpReq)
		elapsed := time.Since(started).Milliseconds()
		if err != nil {
			if errors.Is(attemptCtx.Err(), context.DeadlineExceeded) {
				return ports.FetchResponse{BrowserMS: elapsed}, fmt.Errorf("%w: %w", errTransient, ports.ErrProviderTimeout)
			}
			// Never wrap raw net/url errors that could echo credentials or internal endpoints verbatim.
			return ports.FetchResponse{BrowserMS: elapsed}, fmt.Errorf("%w: cloudflare_transport_error", errTransient)
		}
		defer resp.Body.Close()

		browserMS := parseBrowserMS(resp.Header.Get("X-Browser-Ms"), elapsed)

		if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusUnavailableForLegalReasons {
			return ports.FetchResponse{BrowserMS: browserMS}, ports.ErrAccessRestricted
		}
		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
			return ports.FetchResponse{BrowserMS: browserMS}, fmt.Errorf("%w: cloudflare_status_%d", errTransient, resp.StatusCode)
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return ports.FetchResponse{BrowserMS: browserMS}, fmt.Errorf("cloudflare_status_%d", resp.StatusCode)
		}

		body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
		if err != nil {
			return ports.FetchResponse{BrowserMS: browserMS}, fmt.Errorf("%w: cloudflare_body_read_failed", errTransient)
		}

		// Cloudflare /browser-rendering/content returns JSON {"success":true,"result":"<html>..."} or raw HTML.
		content := body
		contentType := resp.Header.Get("Content-Type")
		if strings.Contains(strings.ToLower(contentType), "application/json") {
			var envelope struct {
				Success bool   `json:"success"`
				Result  string `json:"result"`
			}
			if json.Unmarshal(body, &envelope) == nil && envelope.Success && envelope.Result != "" {
				content = []byte(envelope.Result)
				contentType = "text/html; charset=utf-8"
			}
		}

		return ports.FetchResponse{
			Provider:    p.Name(),
			StatusCode:  resp.StatusCode,
			ContentType: contentType,
			Body:        content,
			DurationMS:  elapsed,
			BrowserMS:   browserMS,
			FetchedAt:   time.Now().UTC(),
		}, nil
	})
}

func waitUntilOrDefault(v string) string {
	switch v {
	case "load", "domcontentloaded", "networkidle0", "networkidle2":
		return v
	default:
		return "domcontentloaded"
	}
}

func parseBrowserMS(header string, fallback int64) int64 {
	if header != "" {
		if v, err := strconv.ParseInt(strings.TrimSpace(header), 10, 64); err == nil && v >= 0 {
			return v
		}
	}
	if fallback < 1 {
		return 1
	}
	return fallback
}

