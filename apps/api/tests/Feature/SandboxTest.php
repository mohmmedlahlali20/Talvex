<?php

namespace Tests\Feature;

use App\Models\Admin;
use App\Sandbox\FixtureMarket;
use Database\Seeders\SourceSeeder;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Hash;
use Illuminate\Support\Facades\Route;
use Illuminate\Support\Str;
use Tests\TestCase;

final class SandboxTest extends TestCase
{
    use RefreshDatabase;

    protected function setUp(): void
    {
        parent::setUp();
        config(['app.key' => 'base64:'.base64_encode(random_bytes(32))]);
        $this->withoutVite();
        $this->seed(SourceSeeder::class);
    }

    public function test_issue_hashes_tokens_and_never_echoes_them_in_data(): void
    {
        $issued = $this->postJson('/api/v1/sandbox/keys')->assertCreated()->assertHeader('Cache-Control', 'no-store, private')
            ->assertJsonPath('data.quota.per_minute', 10)->assertJsonPath('data.quota.per_day', 100)->json('data');
        $this->assertMatchesRegularExpression('/^tvx_test_[0-9a-f]{24}_[0-9a-f]{64}$/', $issued['key']);
        $key = DB::table('commercial.sandbox_keys')->first();
        $this->assertSame(hash('sha256', $issued['key']), $key->token_hash);
        $this->assertSame(explode('_', $issued['key'])[2], $key->id);
        $this->assertSame('sandbox:read', $key->scope);
        $this->assertSame('active', $key->status);
        $this->assertNull($key->last_used_at);
        $this->assertStringNotContainsString('127.0.0.1', DB::table('commercial.sandbox_counters')->pluck('bucket')->join(' '));

        $this->withToken($issued['key'])->getJson('/api/v1/sandbox/sources?per_page=2')
            ->assertOk()->assertJsonCount(2, 'data')->assertJsonPath('meta.pagination.total', 13)
            ->assertJsonPath('meta.dataset_version', 'fixture-v1')->assertJsonPath('data.0.live_enabled', false)
            ->assertDontSee($issued['key'])->assertDontSee($key->token_hash);
    }

    public function test_invalid_expired_and_revoked_keys_and_admin_only_revocation(): void
    {
        $this->getJson('/api/v1/sandbox/market/overview')->assertUnauthorized()->assertJsonPath('error.code', 'invalid_key');
        $this->withToken('invalid')->getJson('/api/v1/sandbox/sources')->assertUnauthorized()->assertJsonPath('error.code', 'invalid_key');
        $token = $this->issue();
        $this->withToken($token)->getJson('/api/v1/sandbox/market/overview')->assertServiceUnavailable()->assertJsonPath('error.code', 'snapshot_unavailable');
        $id = explode('_', $token)[2];
        DB::table('commercial.sandbox_keys')->where('id', $id)->update([
            'created_at' => now()->subDays(2), 'expires_at' => now()->subDay(),
        ]);
        $this->withToken($token)->getJson('/api/v1/sandbox/sources')->assertUnauthorized()->assertJsonPath('error.code', 'expired_key');

        $revoked = $this->issue();
        $this->withToken($revoked)->postJson('/api/v1/sandbox/keys/revoke')->assertNoContent();
        $this->withToken($revoked)->postJson('/api/v1/sandbox/keys/revoke')->assertNoContent();
        $this->withToken($revoked)->getJson('/api/v1/sandbox/sources')->assertUnauthorized()->assertJsonPath('error.code', 'revoked_key');

        $managed = $this->issue();
        $managedId = explode('_', $managed)[2];
        $this->post('/admin/sandbox/'.$managedId.'/revoke')->assertRedirect('/login');
        $this->actingAs(Admin::create(['name' => 'Operator', 'email' => 'operator@example.test', 'password' => Hash::make(Str::random(30))]));
        $this->get('/admin/sandbox')->assertOk()->assertDontSee($managed)->assertDontSee(hash('sha256', $managed));
        $this->post('/admin/sandbox/'.$managedId.'/revoke')->assertRedirect();
        $this->withToken($managed)->getJson('/api/v1/sandbox/sources')->assertUnauthorized()->assertJsonPath('error.code', 'revoked_key');
    }

    public function test_limits_are_atomic_and_fail_closed(): void
    {
        $this->freezeTime();
        config(['sandbox.per_minute' => 2, 'sandbox.per_day' => 3, 'sandbox.issue_per_ip' => 1]);
        $key = $this->issue();
        $this->postJson('/api/v1/sandbox/keys')->assertStatus(429)->assertJsonPath('error.code', 'issuance_ip_limit')->assertHeader('Retry-After');

        $this->withToken($key)->getJson('/api/v1/sandbox/sources')->assertOk()->assertHeader('X-RateLimit-Remaining', '1');
        $this->withToken($key)->getJson('/api/v1/sandbox/sources')->assertOk()->assertHeader('X-RateLimit-Remaining', '0');
        $this->withToken($key)->getJson('/api/v1/sandbox/sources')->assertStatus(429)->assertJsonPath('error.code', 'key_limit');
        $this->assertSame(2, DB::table('commercial.sandbox_counters')->where('bucket', 'like', 'key:day:%')->sum('hits'));
        $this->travel(61)->seconds();
        $this->withToken($key)->getJson('/api/v1/sandbox/sources')->assertOk()->assertHeader('X-DailyLimit-Remaining', '0');
        $this->withToken($key)->getJson('/api/v1/sandbox/sources')->assertStatus(429)->assertJsonPath('error.code', 'key_limit');
        $this->assertSame(3, DB::table('commercial.sandbox_counters')->where('bucket', 'like', 'key:day:%')->sum('hits'));
    }

    public function test_global_ingress_limit_counts_invalid_requests(): void
    {
        $this->freezeTime();
        config(['sandbox.global_per_minute' => 2]);
        $key = $this->issue();
        $this->withToken('invalid')->getJson('/api/v1/sandbox/sources')->assertUnauthorized();
        $this->withToken($key)->getJson('/api/v1/sandbox/sources')->assertStatus(429)->assertJsonPath('error.code', 'global_limit');
        $this->assertSame(0, DB::table('commercial.sandbox_counters')->where('bucket', 'like', 'key:day:%')->sum('hits'));
    }

    public function test_global_issuance_limit_and_forged_proxy_header(): void
    {
        $this->freezeTime();
        config(['sandbox.issue_per_ip' => 1, 'sandbox.issue_global_per_day' => 2]);
        $this->issue();
        $this->withHeader('X-Forwarded-For', '192.0.2.15')->postJson('/api/v1/sandbox/keys')->assertStatus(429)->assertJsonPath('error.code', 'issuance_ip_limit');
        $this->withServerVariables(['REMOTE_ADDR' => '192.0.2.25'])->postJson('/api/v1/sandbox/keys')->assertCreated();
        $this->withServerVariables(['REMOTE_ADDR' => '192.0.2.35'])->postJson('/api/v1/sandbox/keys')->assertStatus(429)->assertJsonPath('error.code', 'issuance_global_limit');
        $this->assertDatabaseCount('commercial.sandbox_keys', 2);
    }

    public function test_fixture_counts_are_authoritative_regions_are_explicitly_unavailable_and_pagination_is_bounded(): void
    {
        $this->snapshot();
        $token = $this->issue();
        $this->withToken($token)->getJson('/api/v1/sandbox/market/overview')->assertOk()
            ->assertJsonPath('data.valid', 240)->assertJsonPath('meta.sample_size', 240)->assertJsonPath('meta.synthetic', true);
        $this->withToken($token)->getJson('/api/v1/sandbox/market/sectors?per_page=1')->assertOk()
            ->assertJsonPath('data.0.count', 220)->assertJsonPath('meta.known_count', 220);
        $this->withToken($token)->getJson('/api/v1/sandbox/market/regions')->assertOk()->assertJsonPath('data', [])->assertJsonPath('meta.known_count', 0);
        $this->withToken($token)->getJson('/api/v1/sandbox/data-quality')->assertOk()->assertJsonPath('data.0.unavailable', 20);
        $this->withToken($token)->getJson('/api/v1/sandbox/market/sectors?per_page=51')->assertUnprocessable()->assertJsonPath('error.code', 'invalid_query');
        $this->withToken($token)->getJson('/api/v1/sandbox/market/overview?scope=live')->assertUnprocessable();
        $this->withToken($token)->getJson('/api/v1/sandbox/unknown')->assertNotFound()->assertJsonPath('error.code', 'not_found');
        $this->getJson('/api/v1/health')->assertExactJson(['status' => 'ok']);
        $this->getJson('/api/v1/readiness')->assertExactJson(['status' => 'ready']);
    }

    public function test_size_and_cors_are_constrained(): void
    {
        $this->postJson('/api/v1/sandbox/keys', ['padding' => str_repeat('x', 1300)])->assertStatus(413)->assertJsonPath('error.code', 'request_too_large');
        $this->getJson('/api/v1/sandbox/market/overview?foo='.str_repeat('x', 1300))->assertStatus(413);
        $this->withHeaders([
            'Origin' => 'http://localhost:3000', 'Access-Control-Request-Method' => 'GET',
            'Access-Control-Request-Headers' => 'Authorization',
        ])->options('/api/v1/sandbox/sources')->assertHeader('Access-Control-Allow-Origin', 'http://localhost:3000');
        $this->withHeaders([
            'Origin' => 'https://other.example', 'Access-Control-Request-Method' => 'GET',
        ])->options('/api/v1/sandbox/sources')->assertHeaderMissing('Access-Control-Allow-Origin');
        $this->assertDatabaseCount('commercial.sandbox_keys', 0);
    }

    public function test_openapi_exposes_every_sandbox_route_with_correct_security(): void
    {
        $document = json_decode(file_get_contents(base_path('../../contracts/openapi/sandbox-v1.json')), true, flags: JSON_THROW_ON_ERROR);
        $routes = collect(Route::getRoutes()->getRoutes())->filter(fn ($route) => str_starts_with($route->uri(), 'api/v1/sandbox/'));
        $this->assertCount(count(FixtureMarket::OPERATIONS) + 2, $routes);
        $this->assertCount($routes->count(), array_filter(array_keys($document['paths']), fn (string $path) => str_contains($path, '/sandbox/')));
        foreach ($routes as $route) {
            $operation = $document['paths']['/'.$route->uri()][strtolower($route->methods()[0])];
            $this->assertArrayHasKey('503', $operation['responses']);
            $this->assertSame($route->getName() === 'sandbox.keys.issue' ? [] : $document['security'], $operation['security'] ?? $document['security']);
        }
    }

    private function issue(): string
    {
        return $this->postJson('/api/v1/sandbox/keys')->assertCreated()->json('data.key');
    }

    private function snapshot(): void
    {
        $id = DB::table('ingestion.ingestion_runs')->insertGetId([
            'source_code' => 'SRC-01', 'stream' => 'fixture-v1', 'phase' => 'process', 'status' => 'completed',
        ]);
        DB::table('analytics.sandbox_fixture_snapshots')->insert([
            'source_code' => 'SRC-01', 'run_id' => $id, 'stream' => 'fixture-v1', 'artifact_key' => 'fixture/test.parquet',
            'aggregate' => json_encode([
                'counts' => ['valid' => 240, 'invalid' => 3, 'duplicates' => 1, 'total' => 244],
                'observed_fields' => ['sector' => 220], 'groups' => ['sectors' => ['Finance' => 220]],
            ], JSON_THROW_ON_ERROR),
        ]);
    }
}
