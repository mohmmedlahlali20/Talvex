<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::create('market_worker_runs', function (Blueprint $table): void {
            $table->id();
            $table->string('status', 20);
            $table->timestampTz('started_at');
            $table->timestampTz('finished_at')->nullable();
            $table->timestampTz('next_run_at')->nullable();
            $table->unsignedInteger('successful_sources')->default(0);
            $table->unsignedInteger('failed_sources')->default(0);
            $table->unsignedInteger('skipped_sources')->default(0);
            $table->text('error')->nullable();
            $table->timestampsTz();
        });
    }

    public function down(): void { Schema::dropIfExists('market_worker_runs'); }
};
