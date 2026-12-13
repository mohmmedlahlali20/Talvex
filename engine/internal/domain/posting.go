package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"time"
)

const Version = 2

type State string

const (
	Observed    State = "observed"
	Inferred    State = "inferred"
	Missing     State = "missing"
	Ambiguous   State = "ambiguous"
	Conflicting State = "conflicting"
)

type DedupStatus string

const (
	DedupUnique            DedupStatus = "unique"
	DedupExactDuplicate    DedupStatus = "exact_duplicate"
	DedupUncertainSemantic DedupStatus = "uncertain_semantic_match"
)

type Provenance struct {
	State  State    `json:"state"`
	Source string   `json:"source"`
	Input  []string `json:"input,omitempty"`
}

// MinimizationReport records only non-identifying audit counts and stripped field names.
type MinimizationReport struct {
	Provider             string   `json:"provider"`
	StrippedFields       []string `json:"stripped_fields,omitempty"`
	PIIRedactions        int      `json:"pii_redactions"`
	TransientContentHash string   `json:"transient_content_hash,omitempty"`
}

type RawJobPosting struct {
	Version      int                 `json:"version"`
	Source       string              `json:"source"`
	ID           string              `json:"id"`
	Fields       map[string][]string `json:"fields"`
	Malformed    bool                `json:"malformed,omitempty"`
	Minimization MinimizationReport  `json:"minimization"`
	CollectedAt  *time.Time          `json:"collected_at,omitempty"`
}

type Salary struct {
	Min      *float64 `json:"min"`
	Max      *float64 `json:"max"`
	Currency *string  `json:"currency"`
	Period   *string  `json:"period"`
	Basis    *string  `json:"basis"`
}

type NormalizedJobPosting struct {
	Version            int                   `json:"version"`
	Source             string                `json:"source"`
	ID                 string                `json:"id"`
	Title              *string               `json:"title"`
	Occupation         *string               `json:"occupation"`
	Sector             *string               `json:"sector"`
	City               *string               `json:"city"`
	Region             *string               `json:"region"`
	ContractType       *string               `json:"contract_type"`
	WorkMode           *string               `json:"work_mode"`
	Experience         *string               `json:"experience"`
	Education          *string               `json:"education"`
	Skills             []string              `json:"skills"`
	Languages          []string              `json:"languages"`
	Salary             *Salary               `json:"salary"`
	PublishedAt        *string               `json:"published_at"`
	CollectedAt        time.Time             `json:"collected_at"`
	ContentFingerprint string                `json:"content_fingerprint"`
	SemanticSignature  string                `json:"semantic_signature"`
	DedupStatus        DedupStatus           `json:"dedup_status"`
	PrivacyValidated   bool                  `json:"privacy_validated"`
	Minimization       MinimizationReport    `json:"minimization"`
	Provenance         map[string]Provenance `json:"provenance"`
}

func Hash(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func DecodeRaw(data []byte) (RawJobPosting, error) {
	var raw RawJobPosting
	err := json.Unmarshal(data, &raw)
	return raw, err
}
