package application

import (
	"errors"
	"net/url"
	"os"

	"github.com/mohmmedlahlali20/Talvex/engine/internal/adapters/objectstorage"
)

type config struct {
	databaseURL string
	storage     objectstorage.Config
}

func loadConfig() (config, error) {
	cfg := config{
		databaseURL: os.Getenv("DATABASE_URL"),
		storage: objectstorage.Config{
			Endpoint: os.Getenv("S3_ENDPOINT"),
			Region:   os.Getenv("AWS_REGION"),
		},
	}
	database, err := url.Parse(cfg.databaseURL)
	if err != nil || database.Hostname() == "" || database.Path == "" ||
		(database.Scheme != "postgres" && database.Scheme != "postgresql") {
		return config{}, errors.New("DATABASE_URL must be a PostgreSQL URL with a host and database")
	}
	endpoint, err := url.Parse(cfg.storage.Endpoint)
	if err != nil || endpoint.Hostname() == "" || endpoint.User != nil ||
		(endpoint.Scheme != "https" && endpoint.Scheme != "http") {
		return config{}, errors.New("S3_ENDPOINT must be an HTTP or HTTPS URL")
	}
	if cfg.storage.Region == "" {
		return config{}, errors.New("AWS_REGION is required")
	}

	return cfg, nil
}
