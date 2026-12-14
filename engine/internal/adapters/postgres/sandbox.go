package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/mohmmedlahlali20/Talvex/engine/internal/domain"
)

type sandboxAggregate struct {
	Counts   any                       `json:"counts"`
	Observed map[string]int            `json:"observed_fields"`
	Groups   map[string]map[string]int `json:"groups"`
}

func aggregateFixture(counts any, jobs []domain.NormalizedJobPosting) sandboxAggregate {
	out := sandboxAggregate{
		Counts: counts, Observed: make(map[string]int),
		Groups: map[string]map[string]int{"regions": {}, "sectors": {}, "occupations": {}, "skills": {}},
	}
	for _, job := range jobs {
		for field, evidence := range job.Provenance {
			if field == "company" || field == "canonical_url" {
				continue
			}
			out.Observed[field] += 0
			if evidence.State == domain.Observed || evidence.State == domain.Inferred {
				out.Observed[field]++
			}
		}
		if job.Region != nil {
			out.Groups["regions"][*job.Region]++
		}
		if job.Sector != nil {
			out.Groups["sectors"][*job.Sector]++
		}
		if job.Occupation != nil {
			out.Groups["occupations"][*job.Occupation]++
		}
		seen := make(map[string]bool)
		for _, skill := range job.Skills {
			if !seen[skill] {
				out.Groups["skills"][skill]++
				seen[skill] = true
			}
		}
	}
	return out
}

func (r *Run) updateSandboxSnapshot(ctx context.Context, tx pgx.Tx, artifact string, counts any, jobs []domain.NormalizedJobPosting) error {
	if r.stream != "fixture-v1" || r.source == "WADIFA" {
		return nil
	}
	_, err := tx.Exec(ctx, `INSERT INTO analytics.sandbox_fixture_snapshots
		(source_code, run_id, stream, artifact_key, aggregate) VALUES ($1,$2,$3,$4,$5)
		ON CONFLICT (source_code) DO UPDATE SET run_id=excluded.run_id, artifact_key=excluded.artifact_key,
		aggregate=excluded.aggregate`,
		r.source, r.id, r.stream, artifact, aggregateFixture(counts, jobs))
	return err
}
