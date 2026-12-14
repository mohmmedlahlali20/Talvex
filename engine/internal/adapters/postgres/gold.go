package postgres

import (
	"context"
	"encoding/json"
	"sort"

	"github.com/jackc/pgx/v5"
	"github.com/mohmmedlahlali20/Talvex/engine/internal/domain"
)

func (r *Run) updateGoldAggregates(ctx context.Context, tx pgx.Tx, artifact string, jobs []domain.NormalizedJobPosting) error {
	ids := make([]string, 0, len(jobs)); for _, job := range jobs { if job.DedupStatus != domain.DedupExactDuplicate { ids = append(ids, job.ID) } }; sort.Strings(ids)
	seed, _ := json.Marshal(struct{ Source, Artifact string; IDs []string }{r.source, artifact, ids})
	snapshot := domain.Hash(seed); version := "wadifa-v1"; sample := len(ids)
	if _, err := tx.Exec(ctx, `DELETE FROM analytics.gold_market_aggregates WHERE dataset_version=$1 AND snapshot_hash=$2`, version, snapshot[:64]); err != nil { return err }
	insert := func(dimension string, key *string, count int) error { _, err := tx.Exec(ctx, `INSERT INTO analytics.gold_market_aggregates(dataset_version,snapshot_hash,dimension,group_key,posting_count,sample_size) VALUES($1,$2,$3,$4,$5,$6)`, version, snapshot[:64], dimension, key, count, sample); return err }
	if err := insert("overview", nil, sample); err != nil { return err }
	groups := map[string]map[string]int{"regions": {}, "sectors": {}, "occupations": {}, "skills": {}}
	for _, job := range jobs { if job.DedupStatus == domain.DedupExactDuplicate { continue }; if job.Region != nil { groups["regions"][*job.Region]++ }; if job.Sector != nil { groups["sectors"][*job.Sector]++ }; if job.Occupation != nil { groups["occupations"][*job.Occupation]++ }; seen := map[string]bool{}; for _, skill := range job.Skills { if !seen[skill] { groups["skills"][skill]++; seen[skill]=true } } }
	for dimension, values := range groups { keys := make([]string,0,len(values)); for key := range values { keys=append(keys,key) }; sort.Strings(keys); for _, key := range keys { k:=key; if err:=insert(dimension,&k,values[key]); err != nil { return err } } }
	return nil
}
