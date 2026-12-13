<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    private const SCHEMAS = ['ingestion', 'market', 'taxonomy', 'intelligence', 'analytics', 'commercial', 'system'];

    public function up(): void
    {
        DB::statement('CREATE EXTENSION IF NOT EXISTS vector');
        foreach (self::SCHEMAS as $schema) {
            DB::statement('CREATE SCHEMA IF NOT EXISTS "'.$schema.'"');
        }

        Schema::create('ingestion.sources', function (Blueprint $table): void {
            $table->string('code', 6)->primary();
            $table->string('name');
            $table->string('priority', 2);
            $table->boolean('enabled')->default(false);
            $table->timestampsTz();
        });
        DB::statement("ALTER TABLE ingestion.sources ADD CHECK (priority IN ('P0', 'P1', 'P2'))");
    }

    public function down(): void
    {
        Schema::dropIfExists('ingestion.sources');
    }
};
