package duckdb

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/mohmmedlahlali20/Talvex/engine/internal/domain"
)

const columns = `{version:'INTEGER', source:'VARCHAR', id:'VARCHAR', canonical_url:'VARCHAR',
	title:'VARCHAR', company:'VARCHAR', location:'VARCHAR', occupation:'VARCHAR', sector:'VARCHAR',
	contract_type:'VARCHAR', work_mode:'VARCHAR', experience:'VARCHAR', education:'VARCHAR',
	skills:'VARCHAR[]', languages:'VARCHAR[]',
	salary:'STRUCT(min DOUBLE, max DOUBLE, currency VARCHAR, period VARCHAR, basis VARCHAR)',
	published_at:'VARCHAR', collected_at:'TIMESTAMPTZ', provenance:'JSON'}`

func WriteSilver(ctx context.Context, jobs []domain.NormalizedJobPosting) ([]byte, error) {
	dir, err := os.MkdirTemp("", "talvex-silver-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	input := filepath.Join(dir, "rows.ndjson")
	rows, err := os.Create(input)
	if err != nil {
		return nil, err
	}
	encoder := json.NewEncoder(rows)
	for _, job := range jobs {
		if err := encoder.Encode(job); err != nil {
			rows.Close()
			return nil, err
		}
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}

	db, err := sql.Open("duckdb", "")
	if err != nil {
		return nil, err
	}
	defer db.Close()
	output := filepath.Join(dir, "silver.parquet")
	query := "COPY (SELECT * FROM read_json(" + sqlPath(input) + ", format='newline_delimited', columns=" + columns +
		") ORDER BY source, id) TO " + sqlPath(output) + " (FORMAT PARQUET)"
	if _, err := db.ExecContext(ctx, query); err != nil {
		return nil, err
	}
	return os.ReadFile(output)
}

func sqlPath(path string) string {
	return "'" + strings.ReplaceAll(filepath.ToSlash(path), "'", "''") + "'"
}
