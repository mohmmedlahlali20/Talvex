<?php

namespace App\Http\Controllers;

use App\Market\LiveMarket;
use App\Sandbox\SandboxError;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;

final class MarketController
{
    public function __construct(private LiveMarket $market) {}

    public function show(Request $request, string $operation): JsonResponse
    {
        try {
            $query = $request->query();
            $allowed = $operation === 'overview' ? [] : ['page', 'per_page'];
            if (array_diff(array_keys($query), $allowed)) {
                throw new SandboxError(
                    'granular_filter_rejected',
                    'Granular or undocumented filters are rejected to prevent individual posting reconstruction.',
                    422
                );
            }
            $page = $this->pagination($query['page'] ?? '1', 1000);
            $perPage = $this->pagination($query['per_page'] ?? '10', 50);

            return response()->json($this->market->read($operation, $page, $perPage));
        } catch (SandboxError $error) {
            return response()->json([
                'error' => ['code' => $error->reason, 'message' => $error->getMessage()],
            ], $error->status, $error->headers);
        }
    }

    public function weeklyComparison(): JsonResponse
    {
        $zone = 'Africa/Casablanca';
        $today = now($zone)->startOfDay();
        $currentStart = $today->copy()->startOfWeek();
        $previousStart = $currentStart->copy()->subWeek();
        $previousEnd = $currentStart->copy();
        $source = DB::table('ingestion.silver_search_index')
            ->where('privacy_validated', true)->where('dedup_status', 'unique')
            ->whereRaw("published_at ~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}'")
            ->selectRaw('count(*) filter (where published_at::date >= ? and published_at::date < ?) previous_count', [$previousStart->toDateString(), $previousEnd->toDateString()])
            ->selectRaw('count(*) filter (where published_at::date >= ? and published_at::date <= ?) current_count', [$currentStart->toDateString(), $today->toDateString()])
            ->first();
        $previous = (int) ($source->previous_count ?? 0); $current = (int) ($source->current_count ?? 0);
        $elapsed = max(1, min(7, $currentStart->diffInDays($today) + 1));
        $comparable = (int) round($previous * $elapsed / 7);
        $change = $comparable === 0 ? null : round(($current - $comparable) * 100 / $comparable, 1);
        $meta = ['timezone' => $zone, 'sample_only' => true, 'excluded_unknown_dates' => true, 'minimum_group_size' => self::MIN_GROUP_SIZE];
        return response()->json(['data' => ['previous_week' => ['start' => $previousStart->toDateString(), 'end' => $previousEnd->copy()->subDay()->toDateString(), 'count' => $previous], 'current_week' => ['start' => $currentStart->toDateString(), 'end' => $today->toDateString(), 'count' => $current], 'comparable_current_count' => $comparable, 'change_percent' => $change], 'meta' => $meta]);
    }

    private function pagination(mixed $value, int $max): int
    {
        if ((! is_string($value) && ! is_int($value)) || ! preg_match('/\A[1-9][0-9]{0,3}\z/', (string) $value) || (int) $value > $max) {
            throw new SandboxError('invalid_query', 'Pagination parameters must be within the documented bounds.', 422);
        }

        return (int) $value;
    }
}
