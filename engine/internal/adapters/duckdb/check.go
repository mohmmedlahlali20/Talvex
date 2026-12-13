package duckdb

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	_ "github.com/duckdb/duckdb-go/v2"
)

func Check(ctx context.Context) error {
	db, err := sql.Open("duckdb", "")
	if err != nil {
		return err
	}
	defer db.Close()

	dir, err := os.MkdirTemp("", "talvex-parquet-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := strings.ReplaceAll(filepath.ToSlash(filepath.Join(dir, "check.parquet")), "'", "''")
	if _, err := db.ExecContext(ctx, "COPY (SELECT 6 * 7 AS value, NULL::VARCHAR AS optional) TO '"+path+"' (FORMAT PARQUET)"); err != nil {
		return err
	}
	var value int
	var optional sql.NullString
	if err := db.QueryRowContext(ctx, "SELECT value, optional FROM read_parquet(?)", filepath.Join(dir, "check.parquet")).Scan(&value, &optional); err != nil {
		return err
	}
	if value != 42 || optional.Valid {
		return fmt.Errorf("unexpected values in Parquet round trip")
	}

	return nil
}
