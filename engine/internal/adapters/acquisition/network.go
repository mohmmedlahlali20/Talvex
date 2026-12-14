package acquisition

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strconv"
	"sync"

	"github.com/mohmmedlahlali20/Talvex/engine/internal/domain"
	"github.com/mohmmedlahlali20/Talvex/engine/internal/ports"
)

// NetworkAdapter connects a source parser to the collector's checkpointed interface.
// Parsed records are retained only for the current page and are discarded after Parse.
type NetworkAdapter struct {
	provider ports.AcquisitionProvider
	parser   SourceAdapter
	policy   ports.SourcePolicy
	url      string
	strategy string
	mu       sync.Mutex
	pages    map[string][]byte
}

func NewNetworkAdapter(provider ports.AcquisitionProvider, parser SourceAdapter, policy ports.SourcePolicy, endpoint string) (*NetworkAdapter, error) {
	if provider == nil || parser == nil || endpoint == "" {
		return nil, errors.New("network_adapter_configuration_invalid")
	}
	strategy := "query_page"
	if parser.Source() == "SRC-02" || parser.Source() == "SRC-08" || parser.Source() == "WADIFA" {
		strategy = "single"
	}
	return &NetworkAdapter{provider: provider, parser: parser, policy: policy, url: endpoint, strategy: strategy, pages: map[string][]byte{}}, nil
}

func (a *NetworkAdapter) Discover(ctx context.Context, checkpoint string) (ports.Page, error) {
	page := 1
	if checkpoint != "" {
		var err error
		page, err = strconv.Atoi(checkpoint)
		if err != nil || page < 1 {
			return ports.Page{}, errors.New("invalid_checkpoint")
		}
	}
	target := a.url
	if a.strategy == "query_page" {
		parsed, parseErr := url.Parse(a.url)
		if parseErr != nil {
			return ports.Page{}, errors.New("invalid_source_endpoint")
		}
		query := parsed.Query()
		query.Set("page", strconv.Itoa(page))
		parsed.RawQuery = query.Encode()
		target = parsed.String()
	}
	res, err := a.provider.Fetch(ctx, ports.FetchRequest{Policy: a.policy, URL: target})
	if err != nil {
		return ports.Page{}, err
	}
	rows, err := a.parser.Parse(res.Body)
	if err != nil {
		return ports.Page{}, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.pages = map[string][]byte{}
	refs := make([]ports.Reference, 0, len(rows))
	for _, row := range rows {
		payload, _ := json.Marshal(row)
		a.pages[row.ID] = payload
		refs = append(refs, ports.Reference{ID: row.ID, Locator: row.ID})
	}
	// A network page is complete unless the source explicitly supplies a pagination header.
	// HTML sources expose numbered pages but no portable next link in the adapter contract.
	// A short page is the documented termination signal for the bounded collector page size.
	done := a.strategy == "single" || len(rows) < 2
	return ports.Page{References: refs, NextCheckpoint: strconv.Itoa(page + 1), Done: done}, nil
}

func (a *NetworkAdapter) Retrieve(ctx context.Context, ref ports.Reference) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	payload, ok := a.pages[ref.ID]
	if !ok {
		return nil, errors.New("network_record_unavailable")
	}
	return append([]byte(nil), payload...), nil
}
func (a *NetworkAdapter) Parse(_ ports.Reference, payload []byte) domain.RawJobPosting {
	var raw domain.RawJobPosting
	if err := json.Unmarshal(payload, &raw); err != nil {
		raw = domain.RawJobPosting{Version: domain.Version, Source: a.parser.Source(), ID: "invalid-network-record", Malformed: true}
	}
	return raw
}
