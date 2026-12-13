package application

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mohmmedlahlali20/Talvex/engine/internal/adapters/duckdb"
	"github.com/mohmmedlahlali20/Talvex/engine/internal/adapters/objectstorage"
	"github.com/mohmmedlahlali20/Talvex/engine/internal/adapters/postgres"
)

func Run(name string, args []string) int {
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	check := flags.Bool("check", false, "verify the configured PostgreSQL, S3, DuckDB and Parquet integrations")
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if !*check || flags.NArg() != 0 {
		flags.Usage()
		return 2
	}

	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil)).With("command", name)
	cfg, err := loadConfig()
	if err != nil {
		logger.Error("invalid configuration", "error", err)
		return 2
	}

	signals, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ctx, cancel := context.WithTimeout(signals, 30*time.Second)
	defer cancel()

	probes := []struct {
		name string
		run  func() error
	}{
		{"postgres", func() error { return postgres.Check(ctx, cfg.databaseURL) }},
		{"object-storage", func() error { return objectstorage.Check(ctx, cfg.storage) }},
		{"duckdb-parquet", func() error { return duckdb.Check(ctx) }},
	}
	for _, probe := range probes {
		if err := probe.run(); err != nil {
			logger.Error("integration check failed", "integration", probe.name)
			return 1
		}
		logger.Info("integration check passed", "integration", probe.name)
	}

	return 0
}
