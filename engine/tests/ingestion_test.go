package tests

import (
	"database/sql"
	"encoding/json"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"

	_ "github.com/duckdb/duckdb-go/v2"
	"github.com/jackc/pgx/v5"
	"github.com/mohmmedlahlali20/Talvex/engine/internal/adapters/objectstorage"
)

// Run against the fixture pipeline after its replay, as described in the README.
func TestFixtureArtifacts(t *testing.T) {
	if os.Getenv("TALVEX_FIXTURE_INTEGRATION") != "1" {
		t.Skip("fixture integration is opt-in")
	}
	ctx := t.Context()
	conn, err := pgx.Connect(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatal("postgres connection failed")
	}
	defer conn.Close(ctx)
	store, err := objectstorage.Open(ctx, objectstorage.Config{Endpoint: os.Getenv("S3_ENDPOINT"), Region: os.Getenv("AWS_REGION")})
	if err != nil {
		t.Fatal("object storage configuration failed")
	}

	var postings, sources, partial, distinctSnapshots int
	err = conn.QueryRow(ctx, `SELECT count(*),count(DISTINCT source_code) FROM ingestion.source_postings WHERE stream='fixture-v1'`).Scan(&postings, &sources)
	if err != nil || postings != 15 || sources != 12 {
		t.Fatalf("postings=%d sources=%d err=%v", postings, sources, err)
	}
	err = conn.QueryRow(ctx, `SELECT count(*) FROM ingestion.ingestion_runs WHERE stream='fixture-v1'
		AND source_code='SRC-01' AND phase='collect' AND status='interrupted'`).Scan(&partial)
	if err != nil || partial == 0 {
		t.Fatalf("interrupted runs=%d err=%v", partial, err)
	}
	err = conn.QueryRow(ctx, `SELECT count(DISTINCT artifact_key) FROM ingestion.ingestion_runs WHERE stream='fixture-v1'
		AND source_code='SRC-01' AND phase='process' AND status='completed'`).Scan(&distinctSnapshots)
	if err != nil || distinctSnapshots != 1 {
		t.Fatalf("artifact snapshots=%d err=%v", distinctSnapshots, err)
	}

	db, err := sql.Open("duckdb", "")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, source := range []string{"SRC-01", "SRC-02", "SRC-04"} {
		var key, quarantine string
		var total, valid, invalid, duplicates int
		var completeness []byte
		err := conn.QueryRow(ctx, `SELECT artifact_key, COALESCE(quarantine_key,''), (metrics->>'total')::int,
			(metrics->>'valid')::int, (metrics->>'invalid')::int, (metrics->>'duplicates')::int,
			metrics->'field_completeness' FROM ingestion.ingestion_runs
			WHERE stream='fixture-v1' AND phase='process' AND status='completed' AND source_code=$1
			ORDER BY id DESC LIMIT 1`, source).Scan(&key, &quarantine, &total, &valid, &invalid, &duplicates, &completeness)
		if err != nil {
			t.Fatal(err)
		}
		data, err := store.Get(ctx, "market-silver", key, strings.TrimSuffix(path.Base(key), ".parquet"))
		if err != nil {
			t.Fatal(err)
		}
		file := filepath.Join(t.TempDir(), "rows.parquet")
		if err := os.WriteFile(file, data, 0600); err != nil {
			t.Fatal(err)
		}
		var records int
		var city, region, cityState, published, fingerprint sql.NullString
		var privacyValidated sql.NullBool
		err = db.QueryRowContext(ctx, `SELECT count(*), any_value(city), any_value(region),
			any_value(provenance->>'$.city.state'), any_value(published_at),
			any_value(content_fingerprint), bool_and(privacy_validated)
			FROM read_parquet(?)`, file).Scan(&records, &city, &region, &cityState, &published, &fingerprint, &privacyValidated)
		if err != nil || records != 1 || valid != records {
			t.Fatalf("%s records=%d valid=%d err=%v", source, records, valid, err)
		}
		if !privacyValidated.Bool || len(fingerprint.String) != 64 {
			t.Fatalf("%s missing privacy validation or fingerprint", source)
		}
		var fields map[string]int
		if err := json.Unmarshal(completeness, &fields); err != nil {
			t.Fatal(err)
		}
		switch source {
		case "SRC-01":
			if total != 5 || invalid != 3 || duplicates != 1 || fields["title"] != 1 || quarantine == "" {
				t.Fatalf("unexpected quality counts %d/%d/%d, %+v", total, invalid, duplicates, fields)
			}
			data, err := store.Get(ctx, "market-silver", quarantine, strings.TrimSuffix(path.Base(quarantine), ".json"))
			var issues []struct{ Reason string }
			if err != nil || json.Unmarshal(data, &issues) != nil || len(issues) != 3 ||
				issues[0].Reason != "malformed_record" || issues[1].Reason != "missing_title" || issues[2].Reason != "malformed_record" {
				t.Fatalf("unexpected quarantine issues: %+v, %v", issues, err)
			}
		case "SRC-02":
			if city.Valid || region.Valid || cityState.String != "conflicting" || fields["city"] != 0 {
				t.Fatal("conflicting city/location was not preserved")
			}
		case "SRC-04":
			if published.Valid {
				t.Fatal("missing values should be null")
			}
		}
	}
}
