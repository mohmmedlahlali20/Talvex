package domain

import (
	"testing"
	"time"
)

func TestNormalizeAndPreserveEvidence(t *testing.T) {
	raw := RawJobPosting{Source: "SRC-01", ID: "abc", Version: Version, Fields: map[string][]string{
		"title":        {"  Analyste    données "},
		"location":     {"Fès", "Rabat"},
		"published_at": {"22/11/2026"},
		"salary":       {"10 000 - 14 000 MAD / mois brut"},
	}}
	job, err := Normalize(raw, time.Unix(10, 0))
	if err != nil {
		t.Fatal(err)
	}
	if job.Title == nil || *job.Title != "Analyste données" || job.Company != nil || job.Location != nil {
		t.Fatalf("unexpected normalized fields: %+v", job)
	}
	if job.Provenance["company"].State != Missing || job.Provenance["location"].State != Conflicting ||
		len(job.Provenance["location"].Input) != 2 || job.Provenance["title"].State != Observed {
		t.Fatalf("unexpected provenance: %+v", job.Provenance)
	}
	if job.PublishedAt == nil || *job.PublishedAt != "2026-11-22" || job.Salary == nil ||
		*job.Salary.Min != 10000 || *job.Salary.Max != 14000 || *job.Salary.Currency != "MAD" ||
		*job.Salary.Period != "month" || *job.Salary.Basis != "gross" {
		t.Fatalf("unexpected date or salary: %+v, %+v", job.PublishedAt, job.Salary)
	}
}

func TestSalaryFormats(t *testing.T) {
	for _, tc := range []struct {
		input string
		min   float64
	}{
		{"6.500,50 MAD / mois net", 6500.5},
		{"MAD 72000 - 96000 / year gross", 72000},
		{"8500 DH / mois", 8500},
	} {
		got := parseSalary(tc.input)
		if got == nil || got.Min == nil || *got.Min != tc.min {
			t.Errorf("%q: unexpected salary %+v", tc.input, got)
		}
	}
	for _, input := range []string{"competitive", "14000 - 10000 MAD", "8 50 MAD", "1,000 MAD"} {
		if parseSalary(input) != nil {
			t.Errorf("%q: expected ambiguity", input)
		}
	}
}
