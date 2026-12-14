package postgres

import (
	"context"
	"encoding/json"
	"sort"

	"github.com/jackc/pgx/v5"
	"github.com/mohmmedlahlali20/Talvex/engine/internal/domain"
)

func (r *Run) updateGoldAggregates(ctx context.Context, tx pgx.Tx, artifact string, jobs []domain.NormalizedJobPosting) error {
	type row struct {
		source, stream, id         string
		region, sector, occupation *string
		dedup                      string
	}
	rows, err := tx.Query(ctx, `SELECT source_code,stream,posting_id,region,sector,occupation,dedup_status FROM ingestion.silver_search_index WHERE stream <> 'fixture-v1' AND privacy_validated=true`)
	if err != nil {
		return err
	}
	all := make([]row, 0)
	for rows.Next() {
		var v row
		if err := rows.Scan(&v.source, &v.stream, &v.id, &v.region, &v.sector, &v.occupation, &v.dedup); err != nil {
			rows.Close()
			return err
		}
		if v.dedup != string(domain.DedupExactDuplicate) {
			all = append(all, v)
		}
	}
	rows.Close()
	ids := make([]string, 0, len(all))
	groups := map[string]map[string]int{"regions": {}, "sectors": {}, "occupations": {}, "skills": {}}
	for _, v := range all {
		ids = append(ids, v.source+":"+v.stream+":"+v.id)
		if v.region != nil {
			groups["regions"][*v.region]++
		}
		if v.sector != nil {
			groups["sectors"][*v.sector]++
		}
		if v.occupation != nil {
			groups["occupations"][*v.occupation]++
		}
	}
	for _, job := range jobs {
		if job.DedupStatus == domain.DedupExactDuplicate {
			continue
		}
		seen := map[string]bool{}
		for _, skill := range job.Skills {
			if !seen[skill] {
				groups["skills"][skill]++
				seen[skill] = true
			}
		}
	}
	sort.Strings(ids)
	seed, _ := json.Marshal(struct {
		Stream, Artifact string
		IDs              []string
	}{r.stream, artifact, ids})
	snapshot := domain.Hash(seed)
	version := "real-v1"
	sample := len(ids)
	if _, err := tx.Exec(ctx, `DELETE FROM analytics.gold_market_aggregates WHERE dataset_version=$1 AND snapshot_hash=$2`, version, snapshot[:64]); err != nil {
		return err
	}
	insert := func(dimension string, key *string, count int) error {
		_, err := tx.Exec(ctx, `INSERT INTO analytics.gold_market_aggregates(dataset_version,snapshot_hash,dimension,group_key,posting_count,sample_size) VALUES($1,$2,$3,$4,$5,$6)`, version, snapshot[:64], dimension, key, count, sample)
		return err
	}
	if err := insert("overview", nil, sample); err != nil {
		return err
	}
	for dimension, values := range groups {
		keys := make([]string, 0, len(values))
		for key := range values {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			k := key
			if err := insert(dimension, &k, values[key]); err != nil {
				return err
			}
		}
	}
	return nil
}
