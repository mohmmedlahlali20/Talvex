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

func (f *Fixture) Parse(ref ports.Reference, payload []byte) domain.RawJobPosting {
	var item struct {
		URL    *string                    `json:"canonical_url"`
		Fields map[string]json.RawMessage `json:"fields"`
	}
	id := strings.TrimSpace(ref.ID)
	raw := domain.RawJobPosting{Version: domain.Version, Source: f.source, ID: id, Fields: map[string][]string{}}
	if json.Unmarshal(payload, &item) != nil || id == "" {
		raw.ID = fmt.Sprintf("invalid-%s", ref.Locator)
		raw.Malformed = true
		// Keep a synthetic scalar for audit; discard unrecognized object fields.
		raw.Payload = json.RawMessage("null")
		if len(payload) > 0 && payload[0] >= '0' && payload[0] <= '9' {
			raw.Payload = payload
		}
		return raw
	}
	raw.CanonicalURL = item.URL
	allowed := make(map[string]json.RawMessage)
	for _, field := range []string{"title", "company", "location", "occupation", "sector", "contract_type", "work_mode", "experience", "education", "skills", "languages", "salary", "published_at"} {
		value, exists := item.Fields[field]
		if !exists {
			continue
		}
		allowed[field] = value
		var values []string
		if json.Unmarshal(value, &values) == nil {
			raw.Fields[field] = values
			continue
		}
		var valueString string
		if json.Unmarshal(value, &valueString) != nil {
			raw.Malformed = true
			if len(value) == 0 || value[0] < '0' || value[0] > '9' {
				delete(allowed, field)
			}
			continue
		}
		raw.Fields[field] = []string{valueString}
	}
	raw.Payload, _ = json.Marshal(map[string]any{"id": id, "canonical_url": item.URL, "fields": allowed})
	return raw
}

var _ ports.SourceAdapter = (*Fixture)(nil)
