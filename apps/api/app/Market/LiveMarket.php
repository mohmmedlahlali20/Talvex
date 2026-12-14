<?php

namespace App\Market;

use App\Sandbox\SandboxError;
use Illuminate\Support\Facades\DB;

final class LiveMarket
{
    public const OPERATIONS = ['overview', 'regions', 'sectors', 'skills', 'occupations'];

    public const MIN_GROUP_SIZE = 5;

    public function read(string $operation, int $page, int $perPage): array
    {
        $enabledSources = DB::table('ingestion.sources')->where('enabled', true)->count();
        $latest = DB::table('analytics.gold_market_aggregates')
            ->orderByDesc('computed_at')
            ->first(['dataset_version', 'snapshot_hash', 'sample_size', 'computed_at']);

        if ($enabledSources === 0 || $latest === null) {
            throw new SandboxError(
                'market_unavailable',
                'No authorized live Moroccan labor market aggregates are currently published.',
                503
            );
        }

        $meta = [
            'environment' => 'production',
            'synthetic' => false,
            'data_classification' => 'real_market_intelligence',
            'dataset_version' => $latest->dataset_version,
            'snapshot' => substr($latest->snapshot_hash, 0, 24),
            'sample_size' => (int) $latest->sample_size,
            'min_group_size' => self::MIN_GROUP_SIZE,
            'source' => 'Wadifa Info',
            'license' => 'CC BY 4.0',
            'attribution_url' => 'https://www.wadifa-info.com',
            'coverage' => 'Moroccan public-sector recruitment notices; vacancy counts are reported separately from notice counts.',
            'limitations' => [
                'Aggregated intelligence only. Original job postings, employers, and URLs are never exposed.',
                'Groups smaller than '.self::MIN_GROUP_SIZE.' postings are suppressed to prevent individual posting reconstruction.',
            ],
        ];

        $rowsQuery = DB::table('analytics.gold_market_aggregates')
            ->where('snapshot_hash', $latest->snapshot_hash)
            ->where('dimension', $operation);

        if ($operation === 'overview') {
            $overview = $rowsQuery->first(['posting_count', 'sample_size']);
            $meta['suppressed_groups'] = 0;

            return [
                'data' => [
                    'active_postings' => $overview ? (int) $overview->posting_count : 0,
                    'sample_size' => $overview ? (int) $overview->sample_size : (int) $latest->sample_size,
                    'enabled_sources' => $enabledSources,
                ],
                'meta' => $meta,
            ];
        }

        $allGroups = $rowsQuery->whereNotNull('group_key')
            ->orderByDesc('posting_count')
            ->orderBy('group_key')
            ->get(['group_key', 'posting_count']);

        $suppressed = 0;
        $rows = [];
        foreach ($allGroups as $group) {
            if ((int) $group->posting_count < self::MIN_GROUP_SIZE) {
                $suppressed++;

                continue;
            }
            $rows[] = ['value' => (string) $group->group_key, 'count' => (int) $group->posting_count];
        }
        if ($suppressed === 1 && count($rows) >= 2) {
            array_pop($rows);
            $suppressed++;
        }
        if ($suppressed > 0) {
            $meta['sample_size'] = null;
            $meta['limitations'][] = 'Exact sample_size is withheld when small groups are suppressed to mitigate complementary differencing.';
        }
        $meta['suppressed_groups'] = $suppressed;
        $total = count($rows);

        return [
            'data' => array_slice($rows, ($page - 1) * $perPage, $perPage),
            'meta' => [...$meta, 'pagination' => [
                'page' => $page,
                'per_page' => $perPage,
                'total' => $total,
                'next_page' => $page * $perPage < $total ? $page + 1 : null,
            ]],
        ];
    }
}
