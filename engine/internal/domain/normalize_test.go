package domain

import (
	"testing"
	"time"
)

func TestNormalizeAndPreserveEvidence(t *testing.T) {
	raw := RawJobPosting{
		Source:  "SRC-01",
		ID:      "abc",
		Version: Version,
		Minimization: MinimizationReport{
			Provider:       "fixture",
			StrippedFields: []string{"canonical_url", "company"},
			PIIRedactions:  0,
		},
		Fields: map[string][]string{
			"title":        {"  Analyste    données "},
			"location":     {"Fès", "Rabat"},
			"published_at": {"22/11/2026"},
			"salary":       {"10 000 - 14 000 MAD / mois brut"},
		},
	}
	job, err := Normalize(raw, time.Unix(10, 0))
	if err != nil {
		t.Fatal(err)
	}
	if job.Title == nil || *job.Title != "Analyste données" || job.City != nil || job.Region != nil {
		t.Fatalf("unexpected normalized fields: %+v", job)
	}
	if job.Occupation == nil || *job.Occupation != "Data analyst" || job.Provenance["occupation"].State != Inferred {
		t.Fatalf("expected inferred occupation, got %+v (%+v)", job.Occupation, job.Provenance["occupation"])
	}
	if job.Provenance["city"].State != Conflicting || len(job.Provenance["city"].Input) != 2 ||
		job.Provenance["region"].State != Missing || job.Provenance["title"].State != Observed {
		t.Fatalf("unexpected provenance: %+v", job.Provenance)
	}
	if _, leaked := job.Provenance["company"]; leaked {
		t.Fatal("prohibited field company must not appear in provenance")
	}
	if _, leaked := job.Provenance["canonical_url"]; leaked {
		t.Fatal("prohibited field canonical_url must not appear in provenance")
	}
	if job.PublishedAt == nil || *job.PublishedAt != "2026-11-22" || job.Salary == nil ||
		*job.Salary.Min != 10000 || *job.Salary.Max != 14000 || *job.Salary.Currency != "MAD" ||
		*job.Salary.Period != "month" || *job.Salary.Basis != "gross" {
		t.Fatalf("unexpected date or salary: %+v, %+v", job.PublishedAt, job.Salary)
	}
	if !job.PrivacyValidated || len(job.ContentFingerprint) != 64 || len(job.SemanticSignature) != 64 {
		t.Fatalf("expected validated privacy & fingerprints: %+v", job)
	}
}

func TestCityAndRegionInference(t *testing.T) {
	raw := RawJobPosting{
		Source:       "SRC-01",
		ID:           "casa-1",
		Version:      Version,
		Minimization: MinimizationReport{Provider: "fixture"},
		Fields: map[string][]string{
			"title":    {"Développeur Go"},
			"location": {"Casablanca"},
		},
	}
	job, err := Normalize(raw, time.Unix(10, 0))
	if err != nil {
		t.Fatal(err)
	}
	if job.City == nil || *job.City != "Casablanca" || job.Region == nil || *job.Region != "Casablanca-Settat" {
		t.Fatalf("unexpected city/region: %v / %v", job.City, job.Region)
	}
	if job.Provenance["region"].State != Inferred {
		t.Fatalf("expected inferred region provenance, got %+v", job.Provenance["region"])
	}
}

func TestPrivacySanitizationAndRejection(t *testing.T) {
	fields, report := SanitizeFields(map[string][]string{
		"title":         {"Data Analyst contact hr@acme.ma +212 6 12 34 56 78 https://acme.ma/apply"},
		"company":       {"Acme SARL"},
		"canonical_url": {"https://acme.ma/jobs/1"},
		"description":   {"Full raw description"},
		"city":          {"Rabat"},
	}, []byte(`{"company":"Acme"}`), "fixture")

	if _, exists := fields["company"]; exists {
		t.Fatal("company should be stripped")
	}
	if _, exists := fields["canonical_url"]; exists {
		t.Fatal("canonical_url should be stripped")
	}
	if _, exists := fields["description"]; exists {
		t.Fatal("description should be stripped")
	}
	if report.PIIRedactions != 3 || len(report.StrippedFields) != 3 {
		t.Fatalf("unexpected minimization report: %+v", report)
	}
	if fields["title"][0] != "Data Analyst contact" {
		t.Fatalf("unexpected scrubbed title: %q", fields["title"][0])
	}

	// Direct Normalize rejection when prohibited field or PII bypasses Bronze
	_, err := Normalize(RawJobPosting{
		Source:  "SRC-01",
		ID:      "bad-pii",
		Version: Version,
		Fields: map[string][]string{
			"title": {"Contact recruiter@company.ma"},
		},
	}, time.Unix(10, 0))
	if err == nil || err.Error() != "privacy_violation_pii" {
		t.Fatalf("expected privacy_violation_pii, got %v", err)
	}

	_, err = Normalize(RawJobPosting{
		Source:  "SRC-01",
		ID:      "bad-employer-title",
		Version: Version,
		Fields: map[string][]string{
			"title": {"Data Analyst chez Acme SARL"},
		},
	}, time.Unix(10, 0))
	if err == nil || err.Error() != "privacy_violation_employer_in_title" {
		t.Fatalf("expected privacy_violation_employer_in_title, got %v", err)
	}

	sanitizedFields, titleReport := SanitizeFields(map[string][]string{
		"title": {"Data Analyst chez Acme SARL"},
	}, []byte(`{}`), "fixture")
	if sanitizedFields["title"][0] != "Data Analyst" || titleReport.PIIRedactions == 0 {
		t.Fatalf("expected employer suffix stripped from title, got %+v (%+v)", sanitizedFields, titleReport)
	}

	_, err = Normalize(RawJobPosting{
		Source:  "SRC-01",
		ID:      "bad-company",
		Version: Version,
		Fields: map[string][]string{
			"title":   {"Analyst"},
			"company": {"Secret Corp"},
		},
	}, time.Unix(10, 0))
	if err == nil || err.Error() != "privacy_violation_prohibited_field" {
		t.Fatalf("expected privacy_violation_prohibited_field, got %v", err)
	}
}

func TestFingerprintsDistinguishExactAndSemanticWithoutCompany(t *testing.T) {
	base := RawJobPosting{
		Source: "SRC-01", ID: "1", Version: Version,
		Fields: map[string][]string{
			"title": {"Data Analyst"}, "occupation": {"Data analyst"}, "sector": {"Technologie"},
			"city": {"Casablanca"}, "contract_type": {"CDI"}, "skills": {"SQL", "Python"},
			"salary": {"12000 MAD / mois"}, "published_at": {"2026-12-01"},
		},
	}
	exactClone := RawJobPosting{
		Source: "SRC-02", ID: "99", Version: Version,
		Fields: map[string][]string{
			"title": {"Data Analyst"}, "occupation": {"Data analyst"}, "sector": {"Technologie"},
			"city": {"Casablanca"}, "contract_type": {"CDI"}, "skills": {"Python", "SQL"},
			"salary": {"12000 MAD / mois"}, "published_at": {"2026-12-01"},
		},
	}
	distinctVacancy := RawJobPosting{
		Source: "SRC-02", ID: "100", Version: Version,
		Fields: map[string][]string{
			"title": {"Data Analyst"}, "occupation": {"Data analyst"}, "sector": {"Technologie"},
			"city": {"Casablanca"}, "contract_type": {"CDI"}, "skills": {"Python", "SQL"},
			"salary": {"18000 MAD / mois"}, "published_at": {"2026-12-10"},
		},
	}

	j1, err := Normalize(base, time.Unix(10, 0))
	if err != nil {
		t.Fatal(err)
	}
	j2, err := Normalize(exactClone, time.Unix(20, 0))
	if err != nil {
		t.Fatal(err)
	}
	j3, err := Normalize(distinctVacancy, time.Unix(20, 0))
	if err != nil {
		t.Fatal(err)
	}

	if j1.ContentFingerprint != j2.ContentFingerprint {
		t.Fatal("exact content fingerprint should match across identical minimized fields")
	}
	if j1.ContentFingerprint == j3.ContentFingerprint {
		t.Fatal("distinct vacancies with different salary/date must not share exact content fingerprint")
	}
	if j1.SemanticSignature != j3.SemanticSignature {
		t.Fatal("distinct vacancies with matching role/location/sector/contract/skills should share semantic signature")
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
