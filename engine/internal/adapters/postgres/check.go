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

func RegisteredSources(ctx context.Context, databaseURL string) ([]string, error) {
	conn, err := pgx.Connect(ctx, databaseURL)
	if err != nil {
		return nil, err
	}
	defer conn.Close(context.Background())
	rows, err := conn.Query(ctx, `SELECT code FROM ingestion.sources ORDER BY code`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var codes []string
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return nil, err
		}
		codes = append(codes, code)
	}
	return codes, rows.Err()
}

func Check(ctx context.Context, databaseURL string) error {
	conn, err := pgx.Connect(ctx, databaseURL)
	if err != nil {
		return err
	}
	defer conn.Close(context.Background())

	return conn.Ping(ctx)
}
