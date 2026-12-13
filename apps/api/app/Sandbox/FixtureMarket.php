<?php

namespace App\Sandbox;

use Illuminate\Support\Facades\DB;

final class FixtureMarket
{
    public const VERSION = 'fixture-v1';

    public const OPERATIONS = ['overview', 'regions', 'sectors', 'skills', 'occupations', 'data-quality', 'sources'];

    private const PROHIBITED_FIELDS = [
        'company', 'canonical_url', 'description', 'raw_payload',
        'email', 'phone', 'recruiter', 'company_logo',
    ];

    public function read(string $operation, int $page, int $perPage): array
    {
        $snapshots = DB::table('analytics.sandbox_fixture_snapshots')
            ->join('ingestion.sources as source', 'source.code', '=', 'sandbox_fixture_snapshots.source_code')
            ->where('stream', self::VERSION)->orderBy('source_code')
            ->get(['source_code', 'artifact_key', 'aggregate']);
        $minGroupSize = max(1, (int) config('sandbox.min_group_size', 3));
        $meta = [
            'environment' => 'sandbox',
            'synthetic' => true,
            'data_classification' => 'synthetic_fixture',
            'dataset_version' => self::VERSION,
            'snapshot' => $snapshots->isEmpty() ? null : substr(hash('sha256', $snapshots->pluck('artifact_key')->join('|')), 0, 24),
            'sample_size' => null,
            'min_group_size' => $minGroupSize,
            'limitations' => ['These fixtures are synthetic and do not represent current Moroccan labor market activity.'],
        ];
        if ($snapshots->isEmpty() && $operation !== 'sources') {
            throw new SandboxError('snapshot_unavailable', 'The fixture snapshot is not yet available.', 503);
        }

        $counts = array_fill_keys(['valid', 'invalid', 'duplicates', 'total'], 0);
        $fields = [];
        $groups = [];
        foreach ($snapshots as $snapshot) {
            $aggregate = json_decode($snapshot->aggregate, true, flags: JSON_THROW_ON_ERROR);
            foreach ($counts as $name => $count) {
                $counts[$name] = $count + ($aggregate['counts'][$name] ?? 0);
            }
            foreach ($aggregate['observed_fields'] as $name => $count) {
                if (in_array($name, self::PROHIBITED_FIELDS, true)) {
                    continue;
                }
                $fields[$name] = ($fields[$name] ?? 0) + $count;
            }
            foreach ($aggregate['groups'][$operation] ?? [] as $name => $count) {
                $groups[$name] = ($groups[$name] ?? 0) + $count;
            }
        }
        if ($snapshots->isNotEmpty()) {
            $meta['sample_size'] = $counts['valid'];
        }
        if ($snapshots->count() < DB::table('ingestion.sources')->count()) {
            $meta['limitations'][] = 'Some registered sources have no processed fixture snapshot.';
        }

        if ($operation === 'overview') {
            return [
                'data' => [
                    'valid' => $counts['valid'], 'invalid' => $counts['invalid'], 'duplicates' => $counts['duplicates'],
                    'input_records' => $counts['total'], 'fixture_sources' => $snapshots->count(),
                ],
                'meta' => $meta,
            ];
        }
        if ($operation === 'data-quality') {
            ksort($fields);
            $rows = [];
            foreach ($fields as $name => $count) {
                $rows[] = ['field' => $name, 'observed_or_inferred' => $count, 'unavailable' => $counts['valid'] - $count];
            }

            return $this->paginate($rows, $page, $perPage, $meta);
        }
        if ($operation === 'sources') {
            $present = $snapshots->pluck('source_code')->flip();
            $rows = DB::table('ingestion.sources')->orderBy('code')->get(['code', 'name', 'enabled'])
                ->map(fn (object $source) => ['code' => $source->code, 'name' => $source->name, 'live_enabled' => $source->enabled, 'fixture_available' => $present->has($source->code)])
                ->all();

            return $this->paginate($rows, $page, $perPage, $meta);
        }

        $field = ['regions' => 'region', 'sectors' => 'sector', 'occupations' => 'occupation', 'skills' => 'skills'][$operation];
        $meta['known_count'] = $fields[$field] ?? 0;
        if ($operation === 'regions' && $meta['known_count'] === 0 && $groups === []) {
            $meta['limitations'][] = 'No region counts are populated in the current snapshot.';
        } else {
            $meta['limitations'][] = 'Missing or unresolved values are excluded from groups and reflected in the sample denominator.';
        }
        if ($operation === 'skills') {
            $meta['limitations'][] = 'A posting may contribute to more than one skill.';
        }

        $rows = [];
        $suppressed = 0;
        foreach ($groups as $name => $count) {
            if ($count < $minGroupSize) {
                $suppressed++;

                continue;
            }
            $rows[] = ['value' => (string) $name, 'count' => $count];
        }
        usort($rows, fn (array $a, array $b): int => ($b['count'] <=> $a['count']) ?: strcmp($a['value'], $b['value']));

        // Complementary suppression / known_count withholding: if exactly 1 group was suppressed,
        // prevent trivial subtraction against known_count or sample_size.
        if ($suppressed === 1 && count($rows) >= 2) {
            array_pop($rows);
            $suppressed++;
        }
        if ($suppressed > 0) {
            $meta['known_count'] = null;
            $meta['limitations'][] = "Groups with fewer than {$minGroupSize} postings are suppressed (and exact known_count is withheld) to mitigate complementary differencing.";
        }
        $meta['suppressed_groups'] = $suppressed;

        return $this->paginate($rows, $page, $perPage, $meta);
    }

    private function paginate(array $rows, int $page, int $perPage, array $meta): array
    {
        $total = count($rows);

        return [
            'data' => array_slice($rows, ($page - 1) * $perPage, $perPage),
            'meta' => [...$meta, 'pagination' => [
                'page' => $page, 'per_page' => $perPage, 'total' => $total,
                'next_page' => $page * $perPage < $total ? $page + 1 : null,
            ]],
        ];
    }
}
