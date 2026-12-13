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
	var status string
	err = conn.QueryRow(ctx, `SELECT enabled, COALESCE(assessment_status,'') FROM ingestion.sources WHERE code=$1`, source).Scan(&enabled, &status)
	if err != nil {
		return false, err
	}
	return enabled && status == "APPROVED", nil
}

func Check(ctx context.Context, databaseURL string) error {
	conn, err := pgx.Connect(ctx, databaseURL)
	if err != nil {
		return err
	}
	defer conn.Close(context.Background())

	return conn.Ping(ctx)
}
