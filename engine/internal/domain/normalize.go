package domain

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var salaryPattern = regexp.MustCompile(`(?i)^(?:(MAD|DH) )?([0-9][0-9 .,]*?)(?: *[-–] *([0-9][0-9 .,]*?))?(?: +(MAD|DH))?(?: */ *(mois|month|an|year|heure|hour))?(?: +(brut|gross|net))?$`)
var groupedDot = regexp.MustCompile(`^[0-9]{1,3}(\.[0-9]{3})+$`)
var amountPattern = regexp.MustCompile(`^(?:[0-9]+|[0-9]{1,3}(?: [0-9]{3})+|[0-9]{1,3}(?:\.[0-9]{3})+)(?:,[0-9]{1,2})?$|^[0-9]+\.[0-9]{1,2}$`)

func Normalize(raw RawJobPosting, collected time.Time) (NormalizedJobPosting, error) {
	if raw.Malformed || raw.Version != Version || raw.Source == "" || raw.ID == "" {
		return NormalizedJobPosting{}, errors.New("malformed_record")
	}
	for field := range raw.Fields {
		if ProhibitedFieldNames[strings.ToLower(strings.TrimSpace(field))] {
			return NormalizedJobPosting{}, errors.New("privacy_violation_prohibited_field")
		}
	}

	job := NormalizedJobPosting{
		Version:      Version,
		Source:       raw.Source,
		ID:           raw.ID,
		CollectedAt:  collected.UTC(),
		DedupStatus:  DedupUnique,
		Minimization: raw.Minimization,
		Provenance:   make(map[string]Provenance),
	}
	for _, field := range []string{"source", "id", "collected_at"} {
		job.Provenance[field] = Provenance{State: Observed, Source: raw.Source}
	}

	text := func(field string) *string {
		values := clean(raw.Fields[field])
		p := Provenance{State: Missing, Source: raw.Source, Input: values}
		var value *string
		switch len(values) {
		case 0:
		case 1:
			p.State = Observed
			value = &values[0]
		default:
			p.State = Conflicting
		}
		job.Provenance[field] = p
		return value
	}
	list := func(field string) []string {
		values := clean(raw.Fields[field])
		state := Missing
		if len(values) > 0 {
			state = Observed
		}
		job.Provenance[field] = Provenance{State: state, Source: raw.Source, Input: values}
		return values
	}

	job.Title = text("title")
	if job.Title == nil {
		if job.Provenance["title"].State == Conflicting {
			return job, errors.New("conflicting_title")
		}
		return job, errors.New("missing_title")
	}

	job.Occupation = text("occupation")
	if job.Occupation == nil && job.Provenance["occupation"].State == Missing {
		if inferred, ok := InferOccupation(*job.Title); ok {
			job.Occupation = &inferred
			job.Provenance["occupation"] = Provenance{State: Inferred, Source: "talvex.occupation_rules", Input: []string{*job.Title}}
		}
	}

	job.Sector = text("sector")

	// City resolves from explicit "city" field, or falls back to "location".
	var inferredRegionFromCity string
	cityValues := clean(raw.Fields["city"])
	cityInputField := "city"
	if len(cityValues) == 0 {
		cityValues = clean(raw.Fields["location"])
		if len(cityValues) > 0 {
			cityInputField = "location"
		}
	}
	cityProv := Provenance{State: Missing, Source: raw.Source, Input: cityValues}
	switch len(cityValues) {
	case 0:
	case 1:
		canonicalCity, reg, _ := NormalizeCity(cityValues[0])
		cityProv.State = Observed
		if cityInputField == "location" {
			cityProv.State = Observed
		}
		job.City = &canonicalCity
		inferredRegionFromCity = reg
	default:
		cityProv.State = Conflicting
	}
	job.Provenance["city"] = cityProv

	// Region resolves from explicit "region" field, or is inferred from verified Moroccan city mapping.
	regionValues := clean(raw.Fields["region"])
	regionProv := Provenance{State: Missing, Source: raw.Source, Input: regionValues}
	switch len(regionValues) {
	case 0:
		if inferredRegionFromCity != "" {
			reg := inferredRegionFromCity
			job.Region = &reg
			regionProv = Provenance{State: Inferred, Source: "talvex.morocco_geo", Input: []string{*job.City}}
		}
	case 1:
		if canonicalRegion, ok := NormalizeRegion(regionValues[0]); ok {
			job.Region = &canonicalRegion
			regionProv.State = Observed
		} else {
			regionProv.State = Ambiguous
		}
	default:
		regionProv.State = Conflicting
	}
	job.Provenance["region"] = regionProv

	job.ContractType = text("contract_type")
	job.WorkMode = text("work_mode")
	job.Experience = text("experience")
	job.Education = text("education")
	job.Skills = list("skills")
	job.Languages = list("languages")
	job.PublishedAt = text("published_at")
	if job.PublishedAt != nil {
		job.PublishedAt = normalizeDate(*job.PublishedAt)
		if job.PublishedAt == nil {
			markAmbiguous(job.Provenance, "published_at")
		}
	}

	if value := text("salary"); value != nil {
		job.Salary = parseSalary(*value)
		if job.Salary == nil {
			markAmbiguous(job.Provenance, "salary")
		}
	}
	for field, value := range map[string]bool{
		"salary.min":      job.Salary != nil && job.Salary.Min != nil,
		"salary.max":      job.Salary != nil && job.Salary.Max != nil,
		"salary.currency": job.Salary != nil && job.Salary.Currency != nil,
		"salary.period":   job.Salary != nil && job.Salary.Period != nil,
		"salary.basis":    job.Salary != nil && job.Salary.Basis != nil,
	} {
		p := job.Provenance["salary"]
		if p.State == Observed && !value {
			p.State = Missing
			p.Input = nil
		}
		job.Provenance[field] = p
	}

	if err := ValidatePrivacy(job); err != nil {
		return job, err
	}
	job.PrivacyValidated = true
	job.ContentFingerprint, job.SemanticSignature = ComputeFingerprints(job)
	return job, nil
}

func clean(values []string) []string {
	var result []string
	seen := make(map[string]bool)
	for _, value := range values {
		value = strings.Join(strings.Fields(value), " ")
		if value != "" && !seen[value] {
			result = append(result, value)
			seen[value] = true
		}
	}
	return result
}

func markAmbiguous(provenance map[string]Provenance, field string) {
	value := provenance[field]
	value.State = Ambiguous
	provenance[field] = value
}

func normalizeDate(value string) *string {
	if instant, err := time.Parse(time.RFC3339, value); err == nil {
		result := instant.UTC().Format(time.RFC3339Nano)
		return &result
	}
	for _, layout := range []string{"2006-01-02", "02/01/2006"} {
		if date, err := time.Parse(layout, value); err == nil {
			result := date.Format(time.DateOnly)
			return &result
		}
	}
	return nil
}

func parseAmount(value string) (*float64, bool) {
	value = strings.TrimSpace(value)
	if !amountPattern.MatchString(value) {
		return nil, false
	}
	if strings.Contains(value, ",") || groupedDot.MatchString(value) {
		value = strings.ReplaceAll(value, ".", "")
	}
	value = strings.ReplaceAll(strings.ReplaceAll(value, " ", ""), ",", ".")
	n, err := strconv.ParseFloat(value, 64)
	return &n, err == nil
}

func parseSalary(value string) *Salary {
	match := salaryPattern.FindStringSubmatch(value)
	if match == nil {
		return nil
	}
	low, ok := parseAmount(match[2])
	if !ok {
		return nil
	}
	salary := &Salary{Min: low}
	if match[3] != "" {
		high, ok := parseAmount(match[3])
		if !ok || *high < *low {
			return nil
		}
		salary.Max = high
	}
	if match[1] != "" || match[4] != "" {
		currency := "MAD"
		salary.Currency = &currency
	}
	period := map[string]string{"mois": "month", "month": "month", "an": "year", "year": "year", "heure": "hour", "hour": "hour"}[strings.ToLower(match[5])]
	if period != "" {
		salary.Period = &period
	}
	basis := map[string]string{"brut": "gross", "gross": "gross", "net": "net"}[strings.ToLower(match[6])]
	if basis != "" {
		salary.Basis = &basis
	}
	return salary
}
