package acquisition

import (
	"os"
	"strconv"
	"strings"
	"time"
)

type BudgetConfig struct {
	MaxConcurrency int
	Timeout        time.Duration
	Retries        int
	DailyRequests  int
	BrowserMSLimit int64
}

type CloudflareConfig struct {
	AccountID string
	APIToken  string
	BaseURL   string
	Budget    BudgetConfig
}

type Config struct {
	Cloudflare CloudflareConfig
	HTTP       BudgetConfig
	RSS        BudgetConfig
}

func LoadConfigFromEnv() Config {
	baseURL := strings.TrimRight(os.Getenv("CLOUDFLARE_BROWSER_BASE_URL"), "/")
	if baseURL == "" {
		baseURL = "https://api.cloudflare.com/client/v4"
	}
	return Config{
		Cloudflare: CloudflareConfig{
			AccountID: strings.TrimSpace(os.Getenv("CLOUDFLARE_ACCOUNT_ID")),
			APIToken:  strings.TrimSpace(os.Getenv("CLOUDFLARE_API_TOKEN")),
			BaseURL:   baseURL,
			Budget: BudgetConfig{
				MaxConcurrency: envInt("CLOUDFLARE_BROWSER_MAX_CONCURRENCY", 2),
				Timeout:        envDuration("CLOUDFLARE_BROWSER_TIMEOUT", 20*time.Second),
				Retries:        envInt("CLOUDFLARE_BROWSER_RETRIES", 2),
				DailyRequests:  envInt("CLOUDFLARE_BROWSER_DAILY_BUDGET", 100),
				BrowserMSLimit: int64(envInt("CLOUDFLARE_BROWSER_MS_BUDGET", 600000)),
			},
		},
		HTTP: BudgetConfig{
			MaxConcurrency: envInt("HTTP_PROVIDER_MAX_CONCURRENCY", 4),
			Timeout:        envDuration("HTTP_PROVIDER_TIMEOUT", 15*time.Second),
			Retries:        envInt("HTTP_PROVIDER_RETRIES", 2),
			DailyRequests:  envInt("HTTP_PROVIDER_DAILY_BUDGET", 500),
		},
		RSS: BudgetConfig{
			MaxConcurrency: envInt("RSS_PROVIDER_MAX_CONCURRENCY", 2),
			Timeout:        envDuration("RSS_PROVIDER_TIMEOUT", 15*time.Second),
			Retries:        envInt("RSS_PROVIDER_RETRIES", 2),
			DailyRequests:  envInt("RSS_PROVIDER_DAILY_BUDGET", 200),
		},
	}
}

func envInt(name string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return fallback
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v <= 0 {
		return fallback
	}
	return v
}

func envDuration(name string, fallback time.Duration) time.Duration {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return fallback
	}
	d, err := time.ParseDuration(raw)
	if err != nil || d <= 0 {
		return fallback
	}
	return d
}

