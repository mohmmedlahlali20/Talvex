<?php

namespace Database\Seeders;

use Illuminate\Database\Seeder;
use Illuminate\Support\Facades\DB;

class SourceSeeder extends Seeder
{
    public function run(): void
    {
        $sources = [
            ['SRC-01', 'Emploi.ma', 'P0'],
            ['SRC-02', 'ReKrute', 'P0'],
            ['SRC-03', 'MarocAnnonces', 'P0'],
            ['SRC-04', 'ANAPEC', 'P0'],
            ['SRC-05', 'Emploi Public', 'P0'],
            ['SRC-06', 'Indeed Maroc', 'P1'],
            ['SRC-07', 'LinkedIn Jobs', 'P1'],
            ['SRC-08', 'Dreamjob', 'P1'],
            ['SRC-09', 'Tectra', 'P1'],
            ['SRC-10', 'Manpower Maroc', 'P1'],
            ['SRC-11', 'Stagiaires.ma', 'P2'],
            ['SRC-12', 'Bayt', 'P2'],
        ];
        $now = now();
        DB::table('ingestion.sources')->upsert(
            array_map(fn ($source) => [
                'code' => $source[0],
                'name' => $source[1],
                'priority' => $source[2],
                'enabled' => false,
                'created_at' => $now,
                'updated_at' => $now,
            ], $sources),
            ['code'],
            ['name', 'priority'],
        );
    }
}
