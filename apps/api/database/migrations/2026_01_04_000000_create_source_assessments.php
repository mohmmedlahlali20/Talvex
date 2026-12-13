<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Support\Facades\DB;

return new class extends Migration
{
    public function up(): void
    {
        DB::unprepared(<<<'SQL'
            CREATE TABLE ingestion.source_assessments (
                source_code varchar(6) PRIMARY KEY REFERENCES ingestion.sources(code),
                status text NOT NULL CHECK (status IN ('APPROVED', 'REVIEW_REQUIRED', 'RESTRICTED', 'PARTNERSHIP_REQUIRED', 'UNAVAILABLE')),
                method text NOT NULL,
                assessed_on date NOT NULL,
                details jsonb NOT NULL
            )
            SQL);
    }

    public function down(): void
    {
        DB::unprepared('DROP TABLE ingestion.source_assessments');
    }
};
