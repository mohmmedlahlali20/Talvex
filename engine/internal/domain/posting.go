package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"time"
)

const Version = 1

type State string

const (
	Observed    State = "observed"
	Inferred    State = "inferred"
	Missing     State = "missing"
	Ambiguous   State = "ambiguous"
	Conflicting State = "conflicting"
)

type Provenance struct {
	State  State    `json:"state"`
	Source string   `json:"source"`
	Input  []string `json:"input,omitempty"`
}

type RawJobPosting struct {
	Version      int                 `json:"version"`
	Source       string              `json:"source"`
	ID           string              `json:"id"`
	CanonicalURL *string             `json:"canonical_url"`
	Fields       map[string][]string `json:"fields"`
	Malformed    bool                `json:"malformed,omitempty"`
	Payload      json.RawMessage     `json:"raw_payload"`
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
	Version      int                   `json:"version"`
	Source       string                `json:"source"`
	ID           string                `json:"id"`
	CanonicalURL *string               `json:"canonical_url"`
	Title        *string               `json:"title"`
	Company      *string               `json:"company"`
	Location     *string               `json:"location"`
	Occupation   *string               `json:"occupation"`
	Sector       *string               `json:"sector"`
	ContractType *string               `json:"contract_type"`
	WorkMode     *string               `json:"work_mode"`
	Experience   *string               `json:"experience"`
	Education    *string               `json:"education"`
	Skills       []string              `json:"skills"`
	Languages    []string              `json:"languages"`
	Salary       *Salary               `json:"salary"`
	PublishedAt  *string               `json:"published_at"`
	CollectedAt  time.Time             `json:"collected_at"`
	Provenance   map[string]Provenance `json:"provenance"`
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
