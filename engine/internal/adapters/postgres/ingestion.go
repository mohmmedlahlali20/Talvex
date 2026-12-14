package postgres

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/mohmmedlahlali20/Talvex/engine/internal/domain"
	"github.com/mohmmedlahlali20/Talvex/engine/internal/ports"
)

type Posting struct {
	ID, Key, Hash string
	CollectedAt   time.Time
}

type Checkpoint struct {
	Cursor     string
	Done       bool
	Duplicates int
}

type Run struct {
	conn           *pgx.Conn
	id             int64
	source, stream string
	phase          string
}

func BeginRun(ctx context.Context, dsn, source, stream, phase string) (*Run, error) {
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		return nil, err
	}
	run := &Run{conn: conn, source: source, stream: stream, phase: phase}
	if err := run.begin(ctx, phase); err != nil {
		closeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_ = conn.Close(closeCtx)
		return nil, err
	}
	return run, nil
}

func (r *Run) begin(ctx context.Context, phase string) error {
	var locked bool
	if err := r.conn.QueryRow(ctx, "SELECT pg_try_advisory_lock(hashtextextended($1,0))", r.source+"/"+r.stream).Scan(&locked); err != nil {
		return err
	}
	if !locked {
		return errors.New("source_already_running")
	}
	tx, err := r.conn.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `UPDATE ingestion.ingestion_runs SET status='interrupted', finished_at=now()
		WHERE source_code=$1 AND stream=$2 AND status='running'`, r.source, r.stream); err != nil {
		return err
	}
	// A completed live checkpoint is a refresh cursor, not a permanent stop.
	// Start the next scheduled run at page one; idempotency is enforced by source_postings.
	if r.phase == "collect" {
		if _, err := tx.Exec(ctx, `UPDATE ingestion.source_checkpoints SET cursor='1', completed=false, updated_at=now()
		WHERE source_code=$1 AND stream=$2 AND completed=true AND stream <> 'fixture-v1'`, r.source, r.stream); err != nil {
			return err
		}
	}
	if err := tx.QueryRow(ctx, `INSERT INTO ingestion.ingestion_runs(source_code,stream,phase,status)
		VALUES ($1,$2,$3,'running') RETURNING id`, r.source, r.stream, phase).Scan(&r.id); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *Run) Close(ctx context.Context) error { return r.conn.Close(ctx) }
func (r *Run) Stream() string                  { return r.stream }

func (r *Run) Checkpoint(ctx context.Context) (Checkpoint, error) {
	var cp Checkpoint
	err := r.conn.QueryRow(ctx, `SELECT cursor,completed,duplicate_count FROM ingestion.source_checkpoints
		WHERE source_code=$1 AND stream=$2`, r.source, r.stream).Scan(&cp.Cursor, &cp.Done, &cp.Duplicates)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	return cp, err
}

func (r *Run) Exists(ctx context.Context, id, hash string) (bool, error) {
	var unchanged bool
	err := r.conn.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM ingestion.source_postings
		WHERE source_code=$1 AND stream=$2 AND posting_id=$3 AND content_hash=$4)`, r.source, r.stream, id, hash).Scan(&unchanged)
	return unchanged, err
}

func (r *Run) KnownFingerprints(ctx context.Context) (map[string]bool, map[string]bool, error) {
	exact := make(map[string]bool)
	semantic := make(map[string]bool)
	rows, err := r.conn.Query(ctx, `SELECT content_fingerprint, semantic_signature
		FROM ingestion.silver_search_index
		WHERE stream=$1 AND source_code<>$2 AND content_fingerprint IS NOT NULL`, r.stream, r.source)
	if err != nil {
		return exact, semantic, err
	}
	defer rows.Close()
	for rows.Next() {
		var cf, ss string
		if scanErr := rows.Scan(&cf, &ss); scanErr != nil {
			return exact, semantic, scanErr
		}
		if cf != "" {
			exact[cf] = true
		}
		if ss != "" {
			semantic[ss] = true
		}
	}
	return exact, semantic, rows.Err()
}

func (r *Run) CommitPage(ctx context.Context, cp Checkpoint, postings []Posting, metrics any) error {
	tx, err := r.conn.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	for _, posting := range postings {
		if _, err := tx.Exec(ctx, `INSERT INTO ingestion.source_postings(source_code,stream,posting_id,bronze_key,content_hash)
			VALUES ($1,$2,$3,$4,$5) ON CONFLICT (source_code,stream,posting_id) DO UPDATE SET bronze_key=excluded.bronze_key,content_hash=excluded.content_hash,collected_at=now()`, r.source, r.stream, posting.ID, posting.Key, posting.Hash); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(ctx, `INSERT INTO ingestion.source_checkpoints(source_code,stream,cursor,completed,duplicate_count)
		VALUES ($1,$2,$3,$4,$5) ON CONFLICT (source_code,stream) DO UPDATE SET
		cursor=excluded.cursor,completed=excluded.completed,duplicate_count=excluded.duplicate_count,updated_at=now()`,
		r.source, r.stream, cp.Cursor, cp.Done, cp.Duplicates); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, "UPDATE ingestion.ingestion_runs SET metrics=$2 WHERE id=$1", r.id, metrics); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *Run) Postings(ctx context.Context) ([]Posting, error) {
	rows, err := r.conn.Query(ctx, `SELECT posting_id,bronze_key,content_hash,collected_at FROM ingestion.source_postings
		WHERE source_code=$1 AND stream=$2 ORDER BY posting_id`, r.source, r.stream)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Posting])
}

type Issue struct {
	ID     string `json:"id"`
	Reason string `json:"reason"`
}

func (r *Run) Finish(ctx context.Context, status string, metrics any, artifact, quarantine string, issues []Issue, jobs []domain.NormalizedJobPosting, providerUsage []ports.UsageSnapshot) error {
	tx, err := r.conn.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	for _, issue := range issues {
		safeID, _ := domain.ScrubPII(issue.ID)
		safeReason, _ := domain.ScrubPII(issue.Reason)
		if _, err := tx.Exec(ctx, `INSERT INTO ingestion.ingestion_errors(run_id,posting_id,reason)
			VALUES ($1,NULLIF($2,''),$3)`, r.id, safeID, safeReason); err != nil {
			return err
		}
	}
	for _, usage := range providerUsage {
		if usage.Requests == 0 && usage.BudgetBlocked == 0 {
			continue
		}
		if _, err := tx.Exec(ctx, `INSERT INTO ingestion.provider_usage
			(run_id,source_code,provider,requests_count,success_count,failure_count,budget_blocked_count,browser_ms)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
			r.id, r.source, usage.Provider, usage.Requests, usage.Succeeded, usage.Failed, usage.BudgetBlocked, usage.BrowserMS); err != nil {
			return err
		}
	}
	if status == "completed" && artifact != "" {
		if err := r.updateExplorer(ctx, tx, artifact, jobs); err != nil {
			return err
		}
		if err := r.updateSandboxSnapshot(ctx, tx, artifact, metrics, jobs); err != nil {
			return err
		}
		if !strings.HasPrefix(r.stream, "fixture-") {
			if err := r.updateGoldAggregates(ctx, tx, artifact, jobs); err != nil {
				return err
			}
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE ingestion.ingestion_runs SET status=$2,finished_at=now(),
		metrics=COALESCE($3,metrics),artifact_key=NULLIF($4,''),quarantine_key=NULLIF($5,'') WHERE id=$1`,
		r.id, status, metrics, artifact, quarantine); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
