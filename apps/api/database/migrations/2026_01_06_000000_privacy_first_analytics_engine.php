<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Support\Facades\DB;

return new class extends Migration
{
    public function up(): void
    {
        DB::unprepared(<<<'SQL'
            CREATE TABLE ingestion.storage_privacy_audits (
                id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
                audited_at timestamptz NOT NULL DEFAULT now(),
                legacy_silver_company_rows integer NOT NULL DEFAULT 0,
                legacy_snapshot_prohibited_fields integer NOT NULL DEFAULT 0,
                action_taken text NOT NULL,
                notes text NOT NULL
            );

            INSERT INTO ingestion.storage_privacy_audits (
                legacy_silver_company_rows,
                legacy_snapshot_prohibited_fields,
                action_taken,
                notes
            )
            SELECT
                (SELECT count(*)::int FROM ingestion.silver_search_index WHERE company IS NOT NULL),
                (SELECT count(*)::int FROM analytics.sandbox_fixture_snapshots
                    WHERE aggregate->'observed_fields' ? 'company'
                       OR aggregate->'observed_fields' ? 'canonical_url'),
                'scrubbed_postgres_and_dropped_company_column',
                'Recorded pre-migration counts before scrubbing prohibited fields from Postgres. Legacy MinIO v1 objects are retained until verified re-ingestion.';

            ALTER TABLE ingestion.silver_search_index
                ADD COLUMN IF NOT EXISTS city text,
                ADD COLUMN IF NOT EXISTS region text,
                ADD COLUMN IF NOT EXISTS content_fingerprint char(64),
                ADD COLUMN IF NOT EXISTS semantic_signature char(64),
                ADD COLUMN IF NOT EXISTS dedup_status text NOT NULL DEFAULT 'unique'
                    CHECK (dedup_status IN ('unique', 'exact_duplicate', 'uncertain_semantic_match')),
                ADD COLUMN IF NOT EXISTS privacy_validated boolean NOT NULL DEFAULT false;

            UPDATE ingestion.silver_search_index
            SET city = COALESCE(city, location),
                evidence = CASE
                    WHEN jsonb_typeof(evidence->'provenance') = 'object'
                    THEN jsonb_set(
                        evidence,
                        '{provenance}',
                        (evidence->'provenance') - 'company' - 'canonical_url' - 'description' - 'email' - 'phone' - 'recruiter' - 'company_logo'
                    )
                    ELSE evidence
                END;

            ALTER TABLE ingestion.silver_search_index DROP COLUMN IF EXISTS company;

            CREATE INDEX IF NOT EXISTS silver_search_fingerprint_idx
                ON ingestion.silver_search_index (stream, content_fingerprint)
                WHERE content_fingerprint IS NOT NULL;
            CREATE INDEX IF NOT EXISTS silver_search_semantic_idx
                ON ingestion.silver_search_index (stream, semantic_signature)
                WHERE semantic_signature IS NOT NULL;

            UPDATE analytics.sandbox_fixture_snapshots
            SET aggregate = jsonb_set(
                aggregate,
                '{observed_fields}',
                (aggregate->'observed_fields') - 'company' - 'canonical_url' - 'description' - 'email' - 'phone' - 'recruiter' - 'company_logo'
            )
            WHERE jsonb_typeof(aggregate->'observed_fields') = 'object';

            CREATE TABLE ingestion.provider_usage (
                id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
                run_id bigint NOT NULL REFERENCES ingestion.ingestion_runs(id) ON DELETE CASCADE,
                source_code varchar(6) NOT NULL REFERENCES ingestion.sources(code),
                provider text NOT NULL,
                requests_count integer NOT NULL DEFAULT 0 CHECK (requests_count >= 0),
                success_count integer NOT NULL DEFAULT 0 CHECK (success_count >= 0),
                failure_count integer NOT NULL DEFAULT 0 CHECK (failure_count >= 0),
                budget_blocked_count integer NOT NULL DEFAULT 0 CHECK (budget_blocked_count >= 0),
                browser_ms bigint NOT NULL DEFAULT 0 CHECK (browser_ms >= 0),
                recorded_at timestamptz NOT NULL DEFAULT now()
            );
            CREATE INDEX provider_usage_provider_idx ON ingestion.provider_usage (provider, recorded_at DESC);
            CREATE INDEX provider_usage_run_idx ON ingestion.provider_usage (run_id);

            CREATE TABLE analytics.gold_market_aggregates (
                id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
                dataset_version text NOT NULL,
                snapshot_hash char(64) NOT NULL,
                dimension text NOT NULL CHECK (dimension IN ('overview', 'regions', 'sectors', 'skills', 'occupations')),
                group_key text,
                posting_count integer NOT NULL CHECK (posting_count >= 0),
                sample_size integer NOT NULL CHECK (sample_size >= 0),
                computed_at timestamptz NOT NULL DEFAULT now()
            );
            CREATE INDEX gold_market_dimension_idx ON analytics.gold_market_aggregates (dimension, computed_at DESC);
            SQL);
    }

    public function down(): void
    {
        DB::unprepared(<<<'SQL'
            DROP TABLE IF EXISTS analytics.gold_market_aggregates;
            DROP TABLE IF EXISTS ingestion.provider_usage;
            DROP INDEX IF EXISTS ingestion.silver_search_semantic_idx;
            DROP INDEX IF EXISTS ingestion.silver_search_fingerprint_idx;
            ALTER TABLE ingestion.silver_search_index
                ADD COLUMN IF NOT EXISTS company text,
                DROP COLUMN IF EXISTS privacy_validated,
                DROP COLUMN IF EXISTS dedup_status,
                DROP COLUMN IF EXISTS semantic_signature,
                DROP COLUMN IF EXISTS content_fingerprint,
                DROP COLUMN IF EXISTS region,
                DROP COLUMN IF EXISTS city;
            DROP TABLE IF EXISTS ingestion.storage_privacy_audits;
            SQL);
    }
};
