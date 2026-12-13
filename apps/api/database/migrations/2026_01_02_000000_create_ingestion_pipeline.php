<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Support\Facades\DB;

return new class extends Migration
{
    public function up(): void
    {
        DB::unprepared(<<<'SQL'
            CREATE TABLE ingestion.ingestion_runs (
                id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
                source_code varchar(6) NOT NULL REFERENCES ingestion.sources(code),
                stream text NOT NULL,
                phase text NOT NULL CHECK (phase IN ('collect', 'process')),
                status text NOT NULL CHECK (status IN ('running', 'completed', 'failed', 'interrupted')),
                started_at timestamptz NOT NULL DEFAULT now(),
                finished_at timestamptz,
                metrics jsonb NOT NULL DEFAULT '{}',
                artifact_key text,
                quarantine_key text
            );
            CREATE INDEX ingestion_runs_scope ON ingestion.ingestion_runs (source_code, stream, phase, status);

            CREATE TABLE ingestion.ingestion_errors (
                id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
                run_id bigint NOT NULL REFERENCES ingestion.ingestion_runs(id) ON DELETE CASCADE,
                posting_id text,
                reason text NOT NULL,
                created_at timestamptz NOT NULL DEFAULT now()
            );
            CREATE INDEX ingestion_errors_run ON ingestion.ingestion_errors (run_id);

            CREATE TABLE ingestion.source_checkpoints (
                source_code varchar(6) NOT NULL REFERENCES ingestion.sources(code),
                stream text NOT NULL,
                cursor text NOT NULL,
                completed boolean NOT NULL,
                duplicate_count integer NOT NULL DEFAULT 0 CHECK (duplicate_count >= 0),
                updated_at timestamptz NOT NULL DEFAULT now(),
                PRIMARY KEY (source_code, stream)
            );

            CREATE TABLE ingestion.source_postings (
                source_code varchar(6) NOT NULL REFERENCES ingestion.sources(code),
                stream text NOT NULL,
                posting_id text NOT NULL,
                bronze_key text NOT NULL,
                content_hash char(64) NOT NULL,
                collected_at timestamptz NOT NULL DEFAULT now(),
                PRIMARY KEY (source_code, stream, posting_id)
            );
            SQL);
    }

    public function down(): void
    {
        DB::unprepared('DROP TABLE ingestion.source_postings, ingestion.source_checkpoints, ingestion.ingestion_errors, ingestion.ingestion_runs');
    }
};
