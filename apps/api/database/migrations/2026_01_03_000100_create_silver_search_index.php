<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Support\Facades\DB;

return new class extends Migration
{
    public function up(): void
    {
        DB::unprepared(<<<'SQL'
            CREATE TABLE ingestion.silver_search_index (
                id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
                source_code varchar(6) NOT NULL REFERENCES ingestion.sources(code),
                stream text NOT NULL,
                posting_id text NOT NULL,
                artifact_key text NOT NULL,
                title text NOT NULL,
                company text,
                location text,
                sector text,
                occupation text,
                contract_type text,
                work_mode text,
                published_at text,
                collected_at timestamptz NOT NULL,
                evidence jsonb NOT NULL,
                UNIQUE (source_code, stream, posting_id)
            );
            CREATE INDEX silver_search_latest ON ingestion.silver_search_index (collected_at DESC, id DESC);
            CREATE INDEX control_center_runs_latest ON ingestion.ingestion_runs (phase, status, source_code, stream, id DESC);
            SQL);
    }

    public function down(): void
    {
        DB::unprepared('DROP TABLE ingestion.silver_search_index; DROP INDEX ingestion.control_center_runs_latest');
    }
};
