package duckdb

import "testing"

func TestParquetRoundTrip(t *testing.T) {
	if err := Check(t.Context()); err != nil {
		t.Fatal(err)
	}
}
