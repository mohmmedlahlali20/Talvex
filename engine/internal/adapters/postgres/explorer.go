package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/mohmmedlahlali20/Talvex/engine/internal/domain"
)

const ExplorerLimit = 200

type browseRow struct {
	ID           string         `json:"posting_id"`
	Title        *string        `json:"title"`
	Company      *string        `json:"company"`
	Location     *string        `json:"location"`
	Occupation   *string        `json:"occupation"`
	Sector       *string        `json:"sector"`
	ContractType *string        `json:"contract_type"`
	WorkMode     *string        `json:"work_mode"`
	PublishedAt  *string        `json:"published_at"`
	CollectedAt  time.Time      `json:"collected_at"`
	Evidence     map[string]any `json:"evidence"`
}

func (r *Run) updateExplorer(ctx context.Context, tx pgx.Tx, artifact string, jobs []domain.NormalizedJobPosting) error {
	sample := jobs[:min(len(jobs), ExplorerLimit)]
	rows := make([]browseRow, 0, len(sample))
	ids := make([]string, 0, len(sample))
	for _, job := range sample {
		ids = append(ids, job.ID)
		rows = append(rows, browseRow{
			ID: job.ID, Title: job.Title, Company: job.Company, Location: job.Location, Occupation: job.Occupation,
			Sector: job.Sector, ContractType: job.ContractType, WorkMode: job.WorkMode,
			PublishedAt: job.PublishedAt, CollectedAt: job.CollectedAt,
			Evidence: map[string]any{
				"experience": job.Experience, "education": job.Education, "skills": job.Skills,
				"languages": job.Languages, "salary": job.Salary, "provenance": job.Provenance,
			},
		})
	}
	if _, err := tx.Exec(ctx, `DELETE FROM ingestion.silver_search_index
		WHERE source_code=$1 AND stream=$2 AND NOT (posting_id=ANY($3::text[]))`, r.source, r.stream, ids); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `INSERT INTO ingestion.silver_search_index
		(source_code,stream,artifact_key,posting_id,title,company,location,occupation,sector,contract_type,work_mode,published_at,collected_at,evidence)
		SELECT $1,$2,$3,posting_id,title,company,location,occupation,sector,contract_type,work_mode,published_at,collected_at,evidence
		FROM jsonb_to_recordset($4::jsonb) AS item(posting_id text,title text,company text,location text,occupation text,
			sector text,contract_type text,work_mode text,published_at text,collected_at timestamptz,evidence jsonb)
		ON CONFLICT (source_code,stream,posting_id) DO UPDATE SET artifact_key=excluded.artifact_key,
			title=excluded.title,company=excluded.company,location=excluded.location,occupation=excluded.occupation,
			sector=excluded.sector,contract_type=excluded.contract_type,work_mode=excluded.work_mode,
			published_at=excluded.published_at,collected_at=excluded.collected_at,evidence=excluded.evidence`,
		r.source, r.stream, artifact, rows)
	return err
}
