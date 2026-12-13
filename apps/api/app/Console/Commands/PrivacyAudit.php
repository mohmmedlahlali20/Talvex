<?php

namespace App\Console\Commands;

use Illuminate\Console\Command;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Schema;

final class PrivacyAudit extends Command
{
    protected $signature = 'talvex:privacy-audit';

    protected $description = 'Inspect operational PostgreSQL tables for prohibited fields, PII leaks, or unexpectedly enabled live sources.';

    private const PROHIBITED_ARRAY = "ARRAY['company','employer','recruiter','email','phone','company_logo','canonical_url','description','raw_payload']";

    public function handle(): int
    {
        $failures = 0;

        if (Schema::hasColumn('ingestion.silver_search_index', 'company')) {
            $this->error('FAIL: ingestion.silver_search_index still contains prohibited column "company".');
            $failures++;
        } else {
            $this->info('PASS: ingestion.silver_search_index has no prohibited "company" column.');
        }

        $leakedEvidence = DB::table('ingestion.silver_search_index')
            ->whereRaw("jsonb_typeof(evidence->'provenance') = 'object'")
            ->whereRaw("jsonb_exists_any(evidence->'provenance', ".self::PROHIBITED_ARRAY.')')
            ->count();

        if ($leakedEvidence > 0) {
            $this->error("FAIL: {$leakedEvidence} silver_search_index rows retain prohibited provenance keys.");
            $failures++;
        } else {
            $this->info('PASS: silver_search_index provenance contains zero prohibited keys.');
        }

        $leakedSnapshots = DB::table('analytics.sandbox_fixture_snapshots')
            ->whereRaw("jsonb_typeof(aggregate->'observed_fields') = 'object'")
            ->whereRaw("jsonb_exists_any(aggregate->'observed_fields', ".self::PROHIBITED_ARRAY.')')
            ->count();

        if ($leakedSnapshots > 0) {
            $this->error("FAIL: {$leakedSnapshots} sandbox_fixture_snapshots rows retain prohibited observed_fields.");
            $failures++;
        } else {
            $this->info('PASS: sandbox_fixture_snapshots contain zero prohibited observed_fields.');
        }

        $piiErrors = DB::table('ingestion.ingestion_errors')
            ->where(function ($query): void {
                $query->where('posting_id', '~*', '(@|https?://)')
                    ->orWhere('reason', '~*', '(@|https?://)');
            })
            ->count();

        if ($piiErrors > 0) {
            $this->error("FAIL: {$piiErrors} ingestion_errors rows contain email or URL patterns.");
            $failures++;
        } else {
            $this->info('PASS: ingestion_errors contain zero email or URL patterns.');
        }

        $enabledSources = DB::table('ingestion.sources')->where('enabled', true)->count();
        $this->line("INFO: Live-enabled sources count = {$enabledSources} (expected 0 until source authorization is verified).");

        return $failures > 0 ? self::FAILURE : self::SUCCESS;
    }
}
