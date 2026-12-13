package domain

import (
	"errors"
	"regexp"
	"slices"
	"strings"
)

var AllowedFields = map[string]bool{
	"title":         true,
	"occupation":    true,
	"sector":        true,
	"city":          true,
	"region":        true,
	"location":      true,
	"contract_type": true,
	"work_mode":     true,
	"experience":    true,
	"education":     true,
	"skills":        true,
	"languages":     true,
	"salary":        true,
	"published_at":  true,
}

var ProhibitedFieldNames = map[string]bool{
	"company":        true,
	"employer":       true,
	"employer_name":  true,
	"recruiter":      true,
	"recruiter_name": true,
	"hiring_manager": true,
	"contact":        true,
	"contact_name":   true,
	"email":          true,
	"e-mail":         true,
	"phone":          true,
	"telephone":      true,
	"mobile":         true,
	"fax":            true,
	"company_logo":   true,
	"logo":           true,
	"avatar":         true,
	"canonical_url":  true,
	"url":            true,
	"apply_url":      true,
	"source_url":     true,
	"job_url":        true,
	"link":           true,
	"description":    true,
	"raw_html":       true,
	"html":           true,
	"body":           true,
	"full_text":      true,
	"snippet":        true,
	"address":        true,
	"street":         true,
	"personal_info":  true,
}

var (
	emailPattern = regexp.MustCompile(`(?i)[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,}`)
	urlPattern   = regexp.MustCompile(`(?i)(?:https?://|www\.)[^\s<>"']+`)
	// Match Moroccan phone numbers (+212 / 00212 / 05-07) or international phone numbers (8+ digits with + prefix).
	phonePattern = regexp.MustCompile(`(?:\+212|00212)[0-9 .\-]{8,14}|\b0[5-7](?:[ .\-]?[0-9]{2}){4}\b|\+[1-9][0-9 .\-()]{7,16}[0-9]`)
	// Match trailing or inline employer/recruiter disclosures in unverified free-text titles.
	employerClausePattern = regexp.MustCompile(`(?i)(?:\s*(?:[-–|/]\s*)?(?:chez|at|pour|for)\s+[A-Za-zÀ-ÿ0-9&.'’\- ]{2,60}$|\s*@\s*[A-Za-zÀ-ÿ0-9&.'’\- ]{2,60}$|\b(?:recruteur|recruiter|hiring manager|entreprise|société|company)\s*[:\-]\s*[^|/\n]+)`)
	legalEntityPattern    = regexp.MustCompile(`(?i)\b(?:sarl|sarlau|sas|sa|llc|inc|ltd|corp|gmbh)\b`)
)

// SanitizeFields strips prohibited or non-allowlisted fields and redacts PII from retained text.
func SanitizeFields(input map[string][]string, transientBytes []byte, provider string) (map[string][]string, MinimizationReport) {
	if provider == "" {
		provider = "unknown"
	}
	report := MinimizationReport{
		Provider: provider,
	}
	if len(transientBytes) > 0 {
		report.TransientContentHash = Hash(transientBytes)
	}
	out := make(map[string][]string)
	stripped := make([]string, 0)
	for key, values := range input {
		normalizedKey := strings.ToLower(strings.TrimSpace(key))
		if ProhibitedFieldNames[normalizedKey] || !AllowedFields[normalizedKey] {
			stripped = append(stripped, normalizedKey)
			continue
		}
		cleaned := make([]string, 0, len(values))
		for _, v := range values {
			var scrubbed string
			var count int
			if normalizedKey == "title" {
				scrubbed, count = SanitizeTitle(v)
			} else {
				scrubbed, count = ScrubPII(v)
			}
			report.PIIRedactions += count
			if scrubbed != "" {
				cleaned = append(cleaned, scrubbed)
			}
		}
		if len(cleaned) > 0 {
			out[normalizedKey] = cleaned
		}
	}
	slices.Sort(stripped)
	report.StrippedFields = slices.Compact(stripped)
	return out, report
}

// SanitizeTitle scrubs PII and strips trailing/inline employer or recruiter hints from free-text titles.
func SanitizeTitle(value string) (string, int) {
	scrubbed, count := ScrubPII(value)
	if employerClausePattern.MatchString(scrubbed) {
		matches := employerClausePattern.FindAllStringIndex(scrubbed, -1)
		count += len(matches)
		scrubbed = employerClausePattern.ReplaceAllString(scrubbed, " ")
	}
	if legalEntityPattern.MatchString(scrubbed) {
		matches := legalEntityPattern.FindAllStringIndex(scrubbed, -1)
		count += len(matches)
		scrubbed = legalEntityPattern.ReplaceAllString(scrubbed, " ")
	}
	scrubbed = strings.TrimSpace(strings.Trim(scrubbed, "-–|/:"))
	scrubbed = strings.Join(strings.Fields(scrubbed), " ")
	return scrubbed, count
}

// ScrubPII removes emails, URLs, and phone numbers from a string without keeping the matched values.
func ScrubPII(value string) (string, int) {
	redactions := 0
	scrub := func(re *regexp.Regexp, s string) string {
		matches := re.FindAllStringIndex(s, -1)
		if len(matches) == 0 {
			return s
		}
		redactions += len(matches)
		return re.ReplaceAllString(s, " ")
	}
	result := scrub(emailPattern, value)
	result = scrub(urlPattern, result)
	result = scrub(phonePattern, result)
	result = strings.Join(strings.Fields(result), " ")
	return result, redactions
}

// ContainsPII reports whether s still contains an email address, URL, or phone number.
func ContainsPII(s string) bool {
	if s == "" {
		return false
	}
	return emailPattern.MatchString(s) || urlPattern.MatchString(s) || phonePattern.MatchString(s)
}

// ContainsEmployerOrRecruiterHint detects unstripped employer or recruiter markers in free text.
func ContainsEmployerOrRecruiterHint(s string) bool {
	if s == "" {
		return false
	}
	return employerClausePattern.MatchString(s) || legalEntityPattern.MatchString(s)
}

// ValidatePrivacy enforces zero prohibited fields and zero PII in Silver records and provenance.
func ValidatePrivacy(job NormalizedJobPosting) error {
	for field, prov := range job.Provenance {
		if ProhibitedFieldNames[strings.ToLower(strings.TrimSpace(field))] {
			return errors.New("privacy_violation_prohibited_field")
		}
		for _, item := range prov.Input {
			if urlPattern.MatchString(item) {
				return errors.New("privacy_violation_url")
			}
			if ContainsPII(item) {
				return errors.New("privacy_violation_pii")
			}
			if field == "title" && ContainsEmployerOrRecruiterHint(item) {
				return errors.New("privacy_violation_employer_in_title")
			}
		}
	}
	if job.Title != nil && ContainsEmployerOrRecruiterHint(*job.Title) {
		return errors.New("privacy_violation_employer_in_title")
	}
	scalars := []*string{
		job.Title, job.Occupation, job.Sector, job.City, job.Region,
		job.ContractType, job.WorkMode, job.Experience, job.Education, job.PublishedAt,
	}
	for _, ptr := range scalars {
		if ptr != nil {
			if urlPattern.MatchString(*ptr) {
				return errors.New("privacy_violation_url")
			}
			if ContainsPII(*ptr) {
				return errors.New("privacy_violation_pii")
			}
		}
	}
	for _, list := range [][]string{job.Skills, job.Languages} {
		for _, item := range list {
			if urlPattern.MatchString(item) {
				return errors.New("privacy_violation_url")
			}
			if ContainsPII(item) {
				return errors.New("privacy_violation_pii")
			}
		}
	}
	return nil
}
