package duckdb

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
)

func TestEmptySilverStillHasSchema(t *testing.T) {
	data, err := WriteSilver(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "empty.parquet")
	if err := os.WriteFile(file, data, 0600); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("duckdb", "")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var count int
	if err := db.QueryRowContext(t.Context(), "SELECT count(title) FROM read_parquet(?)", file).Scan(&count); err != nil || count != 0 {
		t.Fatalf("empty Parquet count %d, error %v", count, err)
	}
}
