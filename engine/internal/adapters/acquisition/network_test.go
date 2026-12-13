package acquisition

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/mohmmedlahlali20/Talvex/engine/internal/ports"
)

func TestNetworkAdapterPaginationAndCheckpoint(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("page") == "2" {
			_, _ = w.Write([]byte(`<article data-job-id="two"><h2>Developer</h2><span class="location">Rabat</span></article>`))
			return
		}
		_, _ = w.Write([]byte(`<article data-job-id="one"><h2>Analyst</h2><span class="location">Casablanca</span></article><article data-job-id="one-b"><h2>Engineer</h2><span class="location">Fes</span></article>`))
	}))
	defer server.Close()
	parser, _ := AdapterFor("SRC-02")
	provider := NewDirectHTTPProvider(BudgetConfig{MaxConcurrency: 1, Timeout: time.Second, DailyRequests: 10}, server.Client())
	adapter, err := NewNetworkAdapter(provider, parser, ports.SourcePolicy{SourceCode: "SRC-02", Enabled: true, AssessmentStatus: "APPROVED"}, server.URL)
	if err != nil {
		t.Fatal(err)
	}
	first, err := adapter.Discover(context.Background(), "")
	if err != nil || first.Done || first.NextCheckpoint != "2" {
		t.Fatalf("first page: %+v %v", first, err)
	}
	second, err := adapter.Discover(context.Background(), first.NextCheckpoint)
	if err != nil || !second.Done || len(second.References) != 1 {
		t.Fatalf("second page: %+v %v", second, err)
	}
	if _, err := adapter.Retrieve(context.Background(), second.References[0]); err != nil {
		t.Fatal(err)
	}
}
