<?php

namespace Database\Seeders;

use Illuminate\Database\Seeder;
use Illuminate\Support\Facades\DB;

final class SourceAssessmentSeeder extends Seeder
{
    public function run(): void
    {
        $snapshot = json_decode(
            file_get_contents(database_path('data/source-audit-04a.json')),
            true,
            flags: JSON_THROW_ON_ERROR,
        );

        $rows = array_map(static fn (array $assessment): array => [
            'source_code' => $assessment['source_code'],
            'status' => $assessment['status'],
            'method' => $assessment['method'],
            'assessed_on' => $assessment['assessed_on'],
            'details' => json_encode($assessment['details'], JSON_THROW_ON_ERROR),
        ], $snapshot);

        DB::table('ingestion.source_assessments')->insertOrIgnore($rows);
    }
}
