<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Support\Facades\DB;

return new class extends Migration
{
    public function up(): void
    {
        DB::unprepared(<<<'SQL'
            CREATE TABLE commercial.sandbox_keys (
                id char(24) PRIMARY KEY,
                token_hash char(64) NOT NULL,
                scope text NOT NULL CHECK (scope = 'sandbox:read'),
                status text NOT NULL CHECK (status IN ('active', 'revoked')),
                created_at timestamptz NOT NULL,
                expires_at timestamptz NOT NULL,
                last_used_at timestamptz,
                revoked_at timestamptz,
                CHECK (expires_at > created_at),
                CHECK ((status = 'revoked') = (revoked_at IS NOT NULL))
            );
            CREATE INDEX sandbox_keys_retention ON commercial.sandbox_keys (expires_at);
            CREATE INDEX sandbox_keys_revocation ON commercial.sandbox_keys (revoked_at) WHERE revoked_at IS NOT NULL;

            CREATE TABLE commercial.sandbox_counters (
                bucket varchar(96) NOT NULL,
                window_start bigint NOT NULL,
                hits integer NOT NULL CHECK (hits > 0),
                retain_until timestamptz NOT NULL,
                PRIMARY KEY (bucket, window_start)
            );
            CREATE INDEX sandbox_counters_retention ON commercial.sandbox_counters (retain_until);

            CREATE TABLE analytics.sandbox_fixture_snapshots (
                source_code varchar(6) PRIMARY KEY REFERENCES ingestion.sources(code),
                run_id bigint NOT NULL REFERENCES ingestion.ingestion_runs(id) ON DELETE CASCADE,
                stream text NOT NULL CHECK (stream = 'fixture-v1'),
                artifact_key text NOT NULL,
                aggregate jsonb NOT NULL
            );
            SQL);
    }

    public function down(): void
    {
        DB::unprepared('DROP TABLE analytics.sandbox_fixture_snapshots, commercial.sandbox_counters, commercial.sandbox_keys');
    }
};
