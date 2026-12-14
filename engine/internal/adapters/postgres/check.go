package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
)

func SourceEligible(ctx context.Context, databaseURL, source string) (bool, error) {
	conn, err := pgx.Connect(ctx, databaseURL)
	if err != nil {
		return false, err
	}
	defer conn.Close(context.Background())
	var enabled bool
	err = conn.QueryRow(ctx, `SELECT enabled FROM ingestion.sources WHERE code=$1`, source).Scan(&enabled)
	if err != nil {
		return false, err
	}
	return enabled, nil
}

func Check(ctx context.Context, databaseURL string) error {
	conn, err := pgx.Connect(ctx, databaseURL)
	if err != nil {
		return err
	}
	defer conn.Close(context.Background())

	return conn.Ping(ctx)
}
