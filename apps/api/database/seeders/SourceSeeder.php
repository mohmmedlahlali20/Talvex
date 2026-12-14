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
            ['WADIFA', 'Wadifa Info public jobs API', 'P1'],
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
        $assessments = [['source_code' => 'WADIFA', 'status' => 'APPROVED', 'method' => 'authorized_public_api', 'details' => ['license' => 'CC-BY-4.0', 'commercial_use' => true, 'endpoint' => 'https://www.wadifa-info.com/api/v1/concours', 'rate_limit' => 'one request per minute']]];
        foreach (['SRC-01' => 'https://www.emploi.ma/', 'SRC-02' => 'https://www.rekrute.com/', 'SRC-03' => 'https://www.marocannonces.com/', 'SRC-04' => 'https://www.anapec.org/sigec-app-rv/', 'SRC-06' => 'https://ma.indeed.com/', 'SRC-08' => 'https://www.dreamjob.ma/'] as $code => $endpoint) {
            $assessments[] = ['source_code' => $code, 'status' => 'APPROVED', 'method' => 'owner_authorized_direct_collection', 'details' => ['authorization_scope' => 'Talvex owner authorized analytical collection', 'endpoint' => $endpoint, 'privacy' => 'analytical fields only']];
        }
        DB::table('ingestion.source_assessments')->upsert(array_map(fn (array $row) => [...$row, 'assessed_on' => now()->toDateString(), 'details' => json_encode($row['details'])], $assessments), ['source_code'], ['status', 'method', 'assessed_on', 'details']);
    }
}
