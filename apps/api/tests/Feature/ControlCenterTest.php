<?php

namespace Tests\Feature;

use App\Models\Admin;
use Database\Seeders\SourceAssessmentSeeder;
use Database\Seeders\SourceSeeder;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Hash;
use Illuminate\Support\Facades\Http;
use Illuminate\Support\Str;
use Inertia\Testing\AssertableInertia as Page;
use Tests\TestCase;

final class ControlCenterTest extends TestCase
{
    use RefreshDatabase;

    private string $testPassword;

    protected function setUp(): void
    {
        parent::setUp();
        $this->testPassword = Str::random(30);
        $this->withoutVite();
        config(['app.key' => 'base64:'.base64_encode(random_bytes(32))]);
        config(['talvex.minio_health_url' => 'http://minio.test/minio/health/live']);
        Http::fake(['http://minio.test/*' => Http::response()]);
        $this->seed([SourceSeeder::class, SourceAssessmentSeeder::class]);
    }

    public function test_guest_routes_and_session_login_logout(): void
    {
        foreach (['/admin', '/admin/sources', '/admin/runs/1', '/admin/explorer', '/admin/quarantine/1', '/admin/health'] as $path) {
            $this->get($path)->assertRedirect('/login');
        }
        $this->get('/register')->assertNotFound();
        $this->get('/login')->assertInertia(fn (Page $page) => $page->component('auth/Login'));
        $admin = $this->admin();
        $this->post('/login', ['email' => $admin->email, 'password' => 'incorrect'])
            ->assertSessionHasErrors('email');
        $this->post('/login', ['email' => strtoupper($admin->email), 'password' => $this->testPassword])
            ->assertRedirect('/admin/health');
        $this->assertAuthenticatedAs($admin);
        $this->post('/logout')->assertRedirect('/login');
        $this->assertGuest();
    }

    public function test_login_rate_limit(): void
    {
        for ($try = 0; $try < 5; $try++) {
            $this->post('/login', ['email' => 'missing@example.test', 'password' => 'incorrect'])->assertSessionHasErrors('email');
        }

        $this->post('/login', ['email' => 'missing@example.test', 'password' => 'incorrect'])->assertTooManyRequests();
    }

    public function test_overview_and_quality_use_latest_fixture_results(): void
    {
        $this->actingAs($this->admin());
        $this->runRow('fixture-v1', 4);
        $this->runRow('fixture-v1', 2);
        $this->runRow('other-v1', 100);

        $this->get('/admin')->assertInertia(fn (Page $page) => $page->component('admin/Overview')
            ->where('overview.registered', 13)->where('overview.enabled', 0)
            ->where('overview.silver', 2)->where('overview.quarantined', 1)
            ->where('overview.completeness', 50)->where('overview.success', 100)
            ->where('checks.2.status', 'Available'));
        $this->get('/admin/quality')->assertInertia(fn (Page $page) => $page->component('admin/Quality')
            ->where('quality.totals.total', 4)->where('quality.totals.duplicates', 1)
            ->where('quality.fields.0.present', 1)->where('quality.fields.0.eligible', 2)
            ->where('quality.fields.0.conflicting', 1)->where('quality.fields.0.missing', 0));
    }

    public function test_sources_filter_paginate_and_show_permission_status(): void
    {
        $this->actingAs($this->admin());
        $this->get('/admin/sources?page=2')->assertInertia(fn (Page $page) => $page->component('admin/Listing')
            ->where('rows.total', 13)->where('rows.current_page', 2)->has('rows.data', 3));
        $this->get('/admin/sources?q=emploi&priority=P0&status=disabled')->assertInertia(fn (Page $page) => $page
            ->where('rows.total', 2)->where('rows.data.0.access', 'RESTRICTED')
            ->where('rows.data.0.acquisition', 'Partnership or licensed feed')
            ->where('rows.data.0.readiness', 'Access restricted'));
        $this->get('/admin/sources?q=%25')->assertInertia(fn (Page $page) => $page->where('rows.total', 0));
        $this->get('/admin/sources/SRC-01')->assertInertia(fn (Page $page) => $page->component('admin/Detail')
            ->where('assessment.status', 'RESTRICTED')->where('source.enabled', false));
    }

    public function test_audit_snapshot_is_complete_idempotent_and_visible(): void
    {
        $this->actingAs($this->admin());
        $this->seed(SourceAssessmentSeeder::class);

        $this->assertDatabaseCount('ingestion.sources', 13);
        $this->assertDatabaseCount('ingestion.source_assessments', 13);
        $this->assertSame(0, DB::table('ingestion.sources')->where('enabled', true)->count());
        $this->assertSame(7, DB::table('ingestion.source_assessments')->where('status', 'APPROVED')->count());

        $this->get('/admin/sources/SRC-08')->assertInertia(fn (Page $page) => $page
            ->where('assessment.status', 'REVIEW_REQUIRED')->where('assessment.method', 'RSS or XML feed')
            ->where('assessment.assessed_on', '2026-12-13')
            ->where('assessment.details.fields.published', 'structured')
            ->has('assessment.details.fields', 17)->has('assessment.details.evidence', 5)
            ->has('assessment.details.blockers', 1));
    }

    public function test_run_details_quarantine_and_storage_are_read_only_and_sanitized(): void
    {
        $this->actingAs($this->admin());
        $id = $this->runRow('fixture-v1', 2);
        DB::table('ingestion.source_checkpoints')->insert(['source_code' => 'SRC-01', 'stream' => 'fixture-v1', 'cursor' => '5', 'completed' => true]);
        $error = DB::table('ingestion.ingestion_errors')->insertGetId(['run_id' => $id, 'posting_id' => 'sample', 'reason' => 'missing_title']);
        DB::table('ingestion.ingestion_errors')->insert(['run_id' => $id, 'posting_id' => 'private@example.test', 'reason' => 'Unexpected private diagnostic']);
        $this->get('/admin/runs?source=SRC-01&mode=fixture&status=completed')->assertInertia(fn (Page $page) => $page->where('rows.total', 1));
        $this->get('/admin/runs/'.$id)->assertInertia(fn (Page $page) => $page->component('admin/Detail')
            ->where('run.valid', 2)->where('run.mode', 'Fixture')->where('checkpoint.cursor', '5')
            ->where('errors.0.reason', 'details_unavailable')->where('errors.0.posting_id', null)
            ->where('errors.1.reason', 'missing_title'));
        $this->get('/admin/quarantine')->assertInertia(fn (Page $page) => $page->where('rows.total', 1));
        $this->get('/admin/quarantine/'.$error)->assertInertia(fn (Page $page) => $page->where('item.reason', 'missing_title')
            ->where('item.run_id', $id));
        $this->post('/admin/runs/'.$id)->assertMethodNotAllowed();
        $this->get('/admin/storage')->assertInertia(fn (Page $page) => $page->where('layers.1.objects', 1)->where('layers.2.objects', null));
        $this->get('/admin/health')->assertInertia(fn (Page $page) => $page->where('execution.id', $id));
    }

    public function test_explorer_filters_and_reads_bounded_index(): void
    {
        $this->actingAs($this->admin());
        $id = DB::table('ingestion.silver_search_index')->insertGetId([
            'source_code' => 'SRC-01', 'stream' => 'fixture-v1', 'posting_id' => 'sample',
            'title' => 'Data specialist', 'location' => 'Rabat', 'city' => 'Rabat', 'region' => 'Rabat-Salé-Kénitra',
            'work_mode' => 'hybride', 'dedup_status' => 'unique', 'privacy_validated' => true,
            'artifact_key' => 'v1/sample.parquet', 'collected_at' => now(),
            'evidence' => json_encode(['provenance' => ['city' => ['state' => 'observed', 'source' => 'SRC-01']]]),
        ]);

        $this->get('/admin/explorer?q=specialist&location=rabat&source=SRC-01&work_mode=hybride&mode=fixture')
            ->assertInertia(fn (Page $page) => $page->where('rows.total', 1)->where('rows.data.0.mode', 'Fixture')
                ->where('rows.data.0.city', 'Rabat')->where('rows.data.0.region', 'Rabat-Salé-Kénitra'));
        $this->get('/admin/explorer?location=Casablanca')->assertInertia(fn (Page $page) => $page->where('rows.total', 0));
        $this->get('/admin/explorer/'.$id)->assertInertia(fn (Page $page) => $page->where('posting.city', 'Rabat')
            ->where('posting.privacy_validated', true)
            ->where('posting.evidence.provenance.city.state', 'observed')
            ->missing('posting.company'));
    }

    private function admin(): Admin
    {
        return Admin::create(['name' => 'Operator', 'email' => 'operator@example.test', 'password' => Hash::make($this->testPassword)]);
    }

    private function runRow(string $stream, int $valid): int
    {
        return DB::table('ingestion.ingestion_runs')->insertGetId([
            'source_code' => 'SRC-01', 'phase' => 'process', 'stream' => $stream, 'status' => 'completed', 'finished_at' => now(),
            'artifact_key' => 'v1/example.parquet',
            'metrics' => json_encode([
                'total' => $valid + 2, 'valid' => $valid, 'invalid' => 1, 'duplicates' => 1, 'processing_errors' => 0,
                'field_completeness' => ['location' => 1], 'field_states' => ['location' => ['conflicting' => 1]],
                'artifact_bytes' => 123,
            ]),
        ]);
    }
}
