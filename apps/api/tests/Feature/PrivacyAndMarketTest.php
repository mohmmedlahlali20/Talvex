<?php

namespace Tests\Feature;

use App\Models\Admin;
use Database\Seeders\SourceAssessmentSeeder;
use Database\Seeders\SourceSeeder;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Hash;
use Illuminate\Support\Facades\Schema;
use Illuminate\Support\Str;
use Inertia\Testing\AssertableInertia as Page;
use Tests\TestCase;

final class PrivacyAndMarketTest extends TestCase
{
    use RefreshDatabase;

    protected function setUp(): void
    {
        parent::setUp();
        config(['app.key' => 'base64:'.base64_encode(random_bytes(32))]);
        $this->withoutVite();
        $this->seed([SourceSeeder::class, SourceAssessmentSeeder::class]);
    }

    public function test_silver_schema_has_no_company_and_privacy_audit_passes(): void
    {
        $this->assertFalse(Schema::hasColumn('ingestion.silver_search_index', 'company'));
        $this->assertTrue(Schema::hasColumn('ingestion.silver_search_index', 'city'));
        $this->assertTrue(Schema::hasColumn('ingestion.silver_search_index', 'region'));
        $this->assertTrue(Schema::hasColumn('ingestion.silver_search_index', 'content_fingerprint'));
        $this->assertTrue(Schema::hasColumn('ingestion.silver_search_index', 'semantic_signature'));
        $this->assertTrue(Schema::hasColumn('ingestion.silver_search_index', 'privacy_validated'));

        $this->artisan('talvex:privacy-audit')->assertSuccessful();
    }

    public function test_control_center_surfaces_minimization_dedup_and_provider_usage(): void
    {
        $admin = Admin::create([
            'name' => 'Privacy Officer',
            'email' => 'privacy@example.test',
            'password' => Hash::make(Str::random(30)),
        ]);
        $this->actingAs($admin);

        $runId = DB::table('ingestion.ingestion_runs')->insertGetId([
            'source_code' => 'SRC-09',
            'phase' => 'process',
            'stream' => 'fixture-v1',
            'status' => 'completed',
            'finished_at' => now(),
            'artifact_key' => 'v1/privacy-silver.parquet',
            'metrics' => json_encode([
                'total' => 10,
                'valid' => 8,
                'invalid' => 2,
                'duplicates' => 0,
                'processing_errors' => 0,
                'field_completeness' => ['city' => 7, 'region' => 7],
                'field_states' => ['city' => ['observed' => 7, 'missing' => 1]],
                'minimization' => [
                    'provider' => 'cloudflare_browser',
                    'stripped_fields_total' => 16,
                    'pii_redactions_total' => 4,
                    'privacy_validated' => 8,
                    'privacy_rejected' => 1,
                    'stripped_by_field' => ['canonical_url' => 8, 'company' => 8],
                ],
                'dedup' => [
                    'unique' => 6,
                    'exact_duplicates' => 1,
                    'uncertain_semantic_matches' => 1,
                ],
                'artifact_bytes' => 512,
            ]),
        ]);

        DB::table('ingestion.provider_usage')->insert([
            'run_id' => $runId,
            'source_code' => 'SRC-09',
            'provider' => 'cloudflare_browser',
            'requests_count' => 10,
            'success_count' => 9,
            'failure_count' => 1,
            'budget_blocked_count' => 0,
            'browser_ms' => 2450,
        ]);

        DB::table('ingestion.ingestion_errors')->insert([
            'run_id' => $runId,
            'posting_id' => 'bad-pii-1',
            'reason' => 'privacy_violation_pii',
        ]);

        $this->get('/admin')->assertInertia(fn (Page $page) => $page
            ->where('overview.privacy.validated', 8)
            ->where('overview.privacy.rejected', 1)
            ->where('overview.privacy.stripped_fields', 16)
            ->where('overview.privacy.pii_redactions', 4)
            ->where('overview.privacy.exact_duplicates', 1)
            ->where('overview.privacy.uncertain_semantic_matches', 1)
            ->where('overview.privacy.provider_requests', 10)
            ->where('overview.privacy.browser_ms', 2450));

        $this->get('/admin/quality')->assertInertia(fn (Page $page) => $page
            ->where('quality.minimization.stripped_fields_total', 16)
            ->where('quality.dedup.uncertain_semantic_matches', 1)
            ->where('quality.providers.0.provider', 'cloudflare_browser')
            ->where('quality.providers.0.browser_ms', 2450));

        $this->get('/admin/quarantine')->assertInertia(fn (Page $page) => $page
            ->where('rows.total', 1)
            ->where('rows.data.0.reason', 'privacy_violation_pii'));

        $this->get('/admin/health')->assertInertia(fn (Page $page) => $page
            ->where('providers.0.provider', 'cloudflare_browser'));
    }

    public function test_sandbox_suppresses_small_groups_and_strips_prohibited_fields(): void
    {
        $runId = DB::table('ingestion.ingestion_runs')->insertGetId([
            'source_code' => 'SRC-01', 'stream' => 'fixture-v1', 'phase' => 'process', 'status' => 'completed',
        ]);
        DB::table('analytics.sandbox_fixture_snapshots')->insert([
            'source_code' => 'SRC-01',
            'run_id' => $runId,
            'stream' => 'fixture-v1',
            'artifact_key' => 'v1/test.parquet',
            'aggregate' => json_encode([
                'counts' => ['valid' => 12, 'invalid' => 0, 'duplicates' => 0, 'total' => 12],
                'observed_fields' => ['company' => 10, 'canonical_url' => 10, 'sector' => 12],
                'groups' => [
                    'sectors' => ['Technologie' => 10, 'RareNiche' => 2],
                    'regions' => ['Casablanca-Settat' => 8, 'Oriental' => 1],
                ],
            ], JSON_THROW_ON_ERROR),
        ]);

        $key = $this->postJson('/api/v1/sandbox/keys')->assertCreated()->json('data.key');

        $this->withToken($key)->getJson('/api/v1/sandbox/market/sectors')
            ->assertOk()
            ->assertJsonCount(1, 'data')
            ->assertJsonPath('data.0.value', 'Technologie')
            ->assertJsonPath('meta.synthetic', true)
            ->assertJsonPath('meta.data_classification', 'synthetic_fixture')
            ->assertJsonPath('meta.min_group_size', 3)
            ->assertJsonPath('meta.known_count', null)
            ->assertJsonPath('meta.suppressed_groups', 1);

        $this->withToken($key)->getJson('/api/v1/sandbox/market/regions')
            ->assertOk()
            ->assertJsonCount(1, 'data')
            ->assertJsonPath('data.0.value', 'Casablanca-Settat')
            ->assertJsonPath('meta.known_count', null)
            ->assertJsonPath('meta.suppressed_groups', 1);

        $this->withToken($key)->getJson('/api/v1/sandbox/data-quality')
            ->assertOk()
            ->assertJsonCount(1, 'data')
            ->assertJsonPath('data.0.field', 'sector')
            ->assertDontSee('company')
            ->assertDontSee('canonical_url');
    }

    public function test_live_market_fails_closed_when_disabled_and_enforces_k_anonymity(): void
    {
        $this->getJson('/api/v1/market/overview')
            ->assertStatus(503)
            ->assertJsonPath('error.code', 'market_unavailable');

        $this->getJson('/api/v1/market/sectors?region=Casablanca-Settat&skill=SQL')
            ->assertUnprocessable()
            ->assertJsonPath('error.code', 'granular_filter_rejected');

        DB::table('ingestion.sources')->where('code', 'SRC-10')->update(['enabled' => true]);
        $hash = hash('sha256', 'live-snap-1');
        DB::table('analytics.gold_market_aggregates')->insert([
            ['dataset_version' => 'live-v1', 'snapshot_hash' => $hash, 'dimension' => 'overview', 'group_key' => null, 'posting_count' => 25, 'sample_size' => 25],
            ['dataset_version' => 'live-v1', 'snapshot_hash' => $hash, 'dimension' => 'sectors', 'group_key' => 'Technologie', 'posting_count' => 21, 'sample_size' => 25],
            ['dataset_version' => 'live-v1', 'snapshot_hash' => $hash, 'dimension' => 'sectors', 'group_key' => 'NicheSmall', 'posting_count' => 4, 'sample_size' => 25],
        ]);

        $this->getJson('/api/v1/market/overview')
            ->assertOk()
            ->assertJsonPath('data.active_postings', 25)
            ->assertJsonPath('meta.synthetic', false)
            ->assertJsonPath('meta.environment', 'production')
            ->assertJsonPath('meta.data_classification', 'real_market_intelligence');

        $this->getJson('/api/v1/market/sectors')
            ->assertOk()
            ->assertJsonCount(1, 'data')
            ->assertJsonPath('data.0.value', 'Technologie')
            ->assertJsonPath('meta.min_group_size', 5)
            ->assertJsonPath('meta.sample_size', null)
            ->assertJsonPath('meta.suppressed_groups', 1);
    }
}
