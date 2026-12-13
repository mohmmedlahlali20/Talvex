package sources

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/mohmmedlahlali20/Talvex/engine/internal/domain"
	"github.com/mohmmedlahlali20/Talvex/engine/internal/ports"
)

//go:embed postings.json
var fixture []byte

type Fixture struct {
	source  string
	records []json.RawMessage
}

func NewFixture(source string) (*Fixture, error) {
	var all map[string][]json.RawMessage
	if err := json.Unmarshal(fixture, &all); err != nil {
		return nil, err
	}
	records, ok := all[source]
	if !ok {
		return nil, errors.New("fixture_source_unavailable")
	}
	return &Fixture{source: source, records: records}, nil
}

func (f *Fixture) Discover(ctx context.Context, checkpoint string) (ports.Page, error) {
	if err := ctx.Err(); err != nil {
		return ports.Page{}, err
	}
	start := 0
	if checkpoint != "" {
		index, err := strconv.Atoi(checkpoint)
		if err != nil || index < 0 || index > len(f.records) {
			return ports.Page{}, errors.New("invalid_checkpoint")
		}
		start = index
	}
	end := min(start+2, len(f.records))
	page := ports.Page{NextCheckpoint: strconv.Itoa(end), Done: end == len(f.records)}
	for index := start; index < end; index++ {
		var header struct{ ID string }
		_ = json.Unmarshal(f.records[index], &header)
		page.References = append(page.References, ports.Reference{ID: header.ID, Locator: strconv.Itoa(index)})
	}
	return page, nil
}

func (f *Fixture) Retrieve(ctx context.Context, ref ports.Reference) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	index, err := strconv.Atoi(ref.Locator)
	if err != nil || index < 0 || index >= len(f.records) {
		return nil, errors.New("fixture_record_unavailable")
	}
	return f.records[index], nil
}

// Parse processes raw fixture bytes transiently, discarding company, URLs, and raw payloads.
func (f *Fixture) Parse(ref ports.Reference, payload []byte) domain.RawJobPosting {
	var item struct {
		URL    *string                    `json:"canonical_url"`
		Fields map[string]json.RawMessage `json:"fields"`
	}
	id := strings.TrimSpace(ref.ID)
	raw := domain.RawJobPosting{
		Version: domain.Version,
		Source:  f.source,
		ID:      id,
		Fields:  map[string][]string{},
		Minimization: domain.MinimizationReport{
			Provider:             "fixture",
			TransientContentHash: domain.Hash(payload),
		},
	}
	if json.Unmarshal(payload, &item) != nil || id == "" {
		raw.ID = fmt.Sprintf("invalid-%s", ref.Locator)
		raw.Malformed = true
		return raw
	}

	collected := make(map[string][]string)
	if item.URL != nil && strings.TrimSpace(*item.URL) != "" {
		collected["canonical_url"] = []string{*item.URL}
	}
	for field, value := range item.Fields {
		var values []string
		if json.Unmarshal(value, &values) == nil {
			collected[field] = values
			continue
		}
		var valueString string
		if json.Unmarshal(value, &valueString) != nil {
			raw.Malformed = true
			continue
		}
		collected[field] = []string{valueString}
	}

	sanitized, report := domain.SanitizeFields(collected, payload, "fixture")
	raw.Fields = sanitized
	raw.Minimization = report
	return raw
}

var _ ports.SourceAdapter = (*Fixture)(nil)
