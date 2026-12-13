package postgres

import (
	"testing"

	"github.com/mohmmedlahlali20/Talvex/engine/internal/domain"
)

func TestAggregateFixtureIncludesRowsOutsideExplorerLimit(t *testing.T) {
	sector := "Finance"
	jobs := make([]domain.NormalizedJobPosting, ExplorerLimit+40)
	for i := range jobs {
		jobs[i] = domain.NormalizedJobPosting{
			Sector: &sector, Skills: []string{"SQL", "SQL"},
			Provenance: map[string]domain.Provenance{"sector": {State: domain.Observed}, "occupation": {State: domain.Missing}},
		}
	}
	aggregate := aggregateFixture(nil, jobs)
	if aggregate.Groups["sectors"]["Finance"] != len(jobs) || aggregate.Groups["skills"]["SQL"] != len(jobs) {
		t.Fatal("expected complete fixture counts with at most one skill count per posting")
	}
	if aggregate.Observed["sector"] != len(jobs) || aggregate.Observed["occupation"] != 0 {
		t.Fatal("missing fields must not contribute to observed counts")
	}
}
