package duckdb

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mohmmedlahlali20/Talvex/engine/internal/domain"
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

func TestSilverParquetExcludesProhibitedColumnsAndStoresPrivacyFields(t *testing.T) {
	raw := domain.RawJobPosting{
		Version: domain.Version,
		Source:  "SRC-01",
		ID:      "p-1",
		Minimization: domain.MinimizationReport{
			Provider:       "fixture",
			StrippedFields: []string{"canonical_url", "company"},
			PIIRedactions:  0,
		},
		Fields: map[string][]string{
			"title":  {"Data Analyst"},
			"city":   {"Casablanca"},
			"sector": {"Technologie"},
		},
	}
	job, err := domain.Normalize(raw, time.Unix(100, 0))
	if err != nil {
		t.Fatal(err)
	}
	data, err := WriteSilver(t.Context(), []domain.NormalizedJobPosting{job})
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "silver.parquet")
	if err := os.WriteFile(file, data, 0600); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("duckdb", "")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	rows, err := db.QueryContext(t.Context(), "DESCRIBE SELECT * FROM read_parquet(?)", file)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	cols := map[string]bool{}
	for rows.Next() {
		var name, colType, null, key, def, extra sql.NullString
		if err := rows.Scan(&name, &colType, &null, &key, &def, &extra); err != nil {
			t.Fatal(err)
		}
		cols[name.String] = true
	}
	for _, forbidden := range []string{"company", "canonical_url", "raw_payload", "description"} {
		if cols[forbidden] {
			t.Fatalf("prohibited column %q found in Silver Parquet", forbidden)
		}
	}
	for _, required := range []string{"city", "region", "content_fingerprint", "semantic_signature", "dedup_status", "privacy_validated"} {
		if !cols[required] {
			t.Fatalf("required column %q missing from Silver Parquet", required)
		}
	}
}
