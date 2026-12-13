<?php

namespace App\Sandbox;

use Illuminate\Support\Carbon;
use Illuminate\Support\Facades\DB;

final class Budget
{
    public const MINUTE = 60;

    public const DAY = 86400;

    public function limit(string $name): int
    {
        return max(1, (int) config('sandbox.'.$name));
    }

    public function take(string $bucket, int $period, int $limit, int $now, int $retentionDays = 7): array
    {
        $window = intdiv($now, $period) * $period;
        $reset = $window + $period;
        $result = DB::selectOne(<<<'SQL'
            INSERT INTO commercial.sandbox_counters AS counter (bucket, window_start, hits, retain_until)
            VALUES (?, ?, 1, ?)
            ON CONFLICT (bucket, window_start) DO UPDATE SET hits = counter.hits + 1
            WHERE counter.hits < ?
            RETURNING hits
            SQL, [$bucket, $window, Carbon::createFromTimestampUTC($reset + $retentionDays * self::DAY), $limit]);

        return ['allowed' => $result !== null, 'limit' => $limit, 'remaining' => $result ? max(0, $limit - $result->hits) : 0, 'reset' => $reset];
    }

    public function require(string $bucket, int $period, int $limit, int $now, string $reason, int $retentionDays = 7): array
    {
        $result = $this->take($bucket, $period, $limit, $now, $retentionDays);
        if (! $result['allowed']) {
            $prefix = $period === self::DAY ? 'X-DailyLimit-' : 'X-RateLimit-';
            throw new SandboxError($reason, 'Request limit reached. Try again after the reset.', 429, [
                'Retry-After' => (string) max(1, $result['reset'] - $now),
                ...self::headers($prefix, $result),
            ]);
        }

        return $result;
    }

    public static function headers(string $prefix, array $budget): array
    {
        return [
            $prefix.'Limit' => (string) $budget['limit'],
            $prefix.'Remaining' => (string) $budget['remaining'],
            $prefix.'Reset' => (string) $budget['reset'],
        ];
    }
}
