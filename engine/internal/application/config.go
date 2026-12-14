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
	mode        string
	sources     map[string]string
}

func loadConfig() (config, error) {
	cfg := config{
		databaseURL: os.Getenv("DATABASE_URL"),
		mode:        os.Getenv("TALVEX_ACQUISITION_MODE"),
		sources:     map[string]string{},
		storage: objectstorage.Config{
			Endpoint: os.Getenv("S3_ENDPOINT"),
			Region:   os.Getenv("AWS_REGION"),
		},
	}
	for _, code := range []string{"SRC-01", "SRC-02", "SRC-03", "SRC-04", "SRC-05", "SRC-06", "SRC-07", "SRC-08", "SRC-09", "SRC-10", "SRC-11", "SRC-12", "WADIFA", "TST01"} {
		cfg.sources[code] = os.Getenv("TALVEX_SOURCE_" + code + "_URL")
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
