<?php

namespace Tests\Feature;

use Database\Seeders\SourceSeeder;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Exceptions;
use RuntimeException;
use Tests\TestCase;

class FoundationTest extends TestCase
{
    use RefreshDatabase;

    public function test_health_readiness_and_json_errors(): void
    {
        $this->get('/api/v1/health')->assertOk()->assertExactJson(['status' => 'ok']);
        $this->get('/api/v1/readiness')->assertOk()->assertExactJson(['status' => 'ready']);
        $this->get('/api/v1/missing')->assertNotFound()->assertJsonStructure(['error' => ['message']]);
    }

    public function test_readiness_fails_closed(): void
    {
        Exceptions::fake();
        DB::shouldReceive('select')->once()->with('SELECT 1')->andThrow(new RuntimeException('unavailable'));

        $this->get('/api/v1/readiness')->assertStatus(503)
            ->assertExactJson(['error' => ['message' => 'Database unavailable.']]);
        Exceptions::assertReported(RuntimeException::class);
    }

    public function test_registry_and_pgvector(): void
    {
        $this->seed(SourceSeeder::class);
        $this->seed(SourceSeeder::class);

        $this->assertDatabaseCount('ingestion.sources', 12);
        $this->assertSame(12, DB::table('ingestion.sources')->where('enabled', false)->count());
        $this->assertSame('vector', DB::selectOne("SELECT pg_typeof('[1,2]'::vector)::text AS type")->type);
    }
}
