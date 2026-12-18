package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/exec"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
)

const lockKey int64 = 847291503

func main() {
	logger := slog.Default()
	interval := durationEnv("TALVEX_MARKET_WORKER_INTERVAL", 24*time.Hour)
	for {
		if err := runOnce(logger); err != nil {
			logger.Error("market_worker_run_failed", "error", err.Error())
		}
		time.Sleep(interval)
	}
}

func runOnce(logger *slog.Logger) error {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL is required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), durationEnv("TALVEX_MARKET_WORKER_TIMEOUT", 2*time.Hour))
	defer cancel()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		return err
	}
	defer conn.Close(ctx)
	var locked bool
	if err := conn.QueryRow(ctx, "select pg_try_advisory_lock($1)", lockKey).Scan(&locked); err != nil {
		return err
	}
	if !locked {
		logger.Info("market_worker_skipped", "reason", "another worker is running")
		return nil
	}
	defer conn.Exec(context.Background(), "select pg_advisory_unlock($1)", lockKey)
	var runID int64
	_ = conn.QueryRow(ctx, `insert into market_worker_runs(status,started_at,next_run_at,created_at,updated_at) values('running',now(),now()+$1::interval,now(),now()) returning id`, durationEnv("TALVEX_MARKET_WORKER_INTERVAL", 24*time.Hour).String()).Scan(&runID)
	defer func() {
		_, _ = conn.Exec(context.Background(), `update market_worker_runs set status='completed',finished_at=now(),updated_at=now() where id=$1`, runID)
	}()
	binDir := os.Getenv("TALVEX_ENGINE_BIN_DIR")
	collector := os.Getenv("TALVEX_COLLECTOR_BIN")
	if collector == "" {
		collector = "collector"
	}
	processor := os.Getenv("TALVEX_PROCESSOR_BIN")
	if processor == "" {
		processor = "processor"
	}
	if binDir != "" {
		collector = binDir + string(os.PathSeparator) + collector
		processor = binDir + string(os.PathSeparator) + processor
	}
	for _, command := range [][]string{{collector, "--live", "--source", "all"}, {processor, "--live", "--source", "all"}} {
		cmd := exec.CommandContext(ctx, command[0], command[1:]...)
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if err := cmd.Run(); err != nil {
			logger.Error("market_worker_step_failed", "command", command[0])
			continue
		}
	}
	logger.Info("market_worker_completed")
	return nil
}

func durationEnv(name string, fallback time.Duration) time.Duration {
	value := os.Getenv(name)
	if value == "" {
		return fallback
	}
	d, err := time.ParseDuration(value)
	if err != nil {
		_, _ = strconv.Atoi(value)
		return fallback
	}
	return d
}
