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

    private function pagination(mixed $value, int $max): int
    {
        if ((! is_string($value) && ! is_int($value)) || ! preg_match('/\A[1-9][0-9]{0,3}\z/', (string) $value) || (int) $value > $max) {
            throw new SandboxError('invalid_query', 'Pagination parameters must be within the documented bounds.', 422);
        }

        return (int) $value;
    }
}
