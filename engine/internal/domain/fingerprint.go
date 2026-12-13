package domain

import (
	"encoding/json"
	"slices"
	"strings"
)

type exactFingerprintPayload struct {
	Title        string   `json:"title"`
	Occupation   string   `json:"occupation"`
	Sector       string   `json:"sector"`
	City         string   `json:"city"`
	Region       string   `json:"region"`
	ContractType string   `json:"contract_type"`
	WorkMode     string   `json:"work_mode"`
	Experience   string   `json:"experience"`
	Education    string   `json:"education"`
	Skills       []string `json:"skills"`
	Languages    []string `json:"languages"`
	SalaryMin    *float64 `json:"salary_min,omitempty"`
	SalaryMax    *float64 `json:"salary_max,omitempty"`
	SalaryPeriod string   `json:"salary_period,omitempty"`
	PublishedAt  string   `json:"published_at"`
}

type semanticSignaturePayload struct {
	Role         string   `json:"role"`
	Location     string   `json:"location"`
	Sector       string   `json:"sector"`
	ContractType string   `json:"contract_type"`
	Skills       []string `json:"skills"`
}

// ComputeFingerprints produces privacy-preserving hashes without company, recruiter, or URL data.
func ComputeFingerprints(job NormalizedJobPosting) (contentFingerprint, semanticSignature string) {
	norm := func(s *string) string {
		if s == nil {
			return ""
		}
		return strings.ToLower(strings.Join(strings.Fields(*s), " "))
	}
	normList := func(items []string) []string {
		out := make([]string, 0, len(items))
		seen := make(map[string]bool)
		for _, item := range items {
			c := strings.ToLower(strings.Join(strings.Fields(item), " "))
			if c != "" && !seen[c] {
				out = append(out, c)
				seen[c] = true
			}
		}
		slices.Sort(out)
		return out
	}

	skills := normList(job.Skills)
	languages := normList(job.Languages)

	exact := exactFingerprintPayload{
		Title:        norm(job.Title),
		Occupation:   norm(job.Occupation),
		Sector:       norm(job.Sector),
		City:         norm(job.City),
		Region:       norm(job.Region),
		ContractType: norm(job.ContractType),
		WorkMode:     norm(job.WorkMode),
		Experience:   norm(job.Experience),
		Education:    norm(job.Education),
		Skills:       skills,
		Languages:    languages,
		PublishedAt:  norm(job.PublishedAt),
	}
	if job.Salary != nil {
		exact.SalaryMin = job.Salary.Min
		exact.SalaryMax = job.Salary.Max
		exact.SalaryPeriod = norm(job.Salary.Period)
	}
	exactBytes, _ := json.Marshal(exact)
	contentFingerprint = Hash(exactBytes)

	role := norm(job.Occupation)
	if role == "" {
		role = norm(job.Title)
	}
	loc := norm(job.City)
	if loc == "" {
		loc = norm(job.Region)
	}
	semantic := semanticSignaturePayload{
		Role:         role,
		Location:     loc,
		Sector:       norm(job.Sector),
		ContractType: norm(job.ContractType),
		Skills:       skills,
	}
	semanticBytes, _ := json.Marshal(semantic)
	semanticSignature = Hash(semanticBytes)

	return contentFingerprint, semanticSignature
}

