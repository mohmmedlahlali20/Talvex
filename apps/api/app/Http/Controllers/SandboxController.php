<?php

namespace App\Http\Controllers;

use App\Sandbox\FixtureMarket;
use App\Sandbox\Keys;
use App\Sandbox\SandboxError;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Http\Response;

final class SandboxController
{
    public function __construct(private Keys $keys, private FixtureMarket $market) {}

    public function issue(Request $request): JsonResponse
    {
        return response()->json([
            'data' => $this->keys->issue((string) $request->ip()),
            'meta' => ['environment' => 'sandbox', 'synthetic' => true, 'dataset_version' => FixtureMarket::VERSION],
        ], 201);
    }

    public function revoke(Request $request): Response
    {
        $this->keys->revoke($request->bearerToken());

        return response()->noContent();
    }

    public function market(Request $request, string $operation): JsonResponse
    {
        $headers = $this->keys->authorize($request->bearerToken());
        $query = $request->query();
        $allowed = $operation === 'overview' ? [] : ['page', 'per_page'];
        if (array_diff(array_keys($query), $allowed)) {
            throw new SandboxError('invalid_query', 'Only documented query parameters are accepted.', 422, $headers);
        }
        $page = $this->pagination($query['page'] ?? '1', 1000, $headers);
        $perPage = $this->pagination($query['per_page'] ?? '10', 50, $headers);

        try {
            return response()->json($this->market->read($operation, $page, $perPage), headers: $headers);
        } catch (SandboxError $error) {
            throw new SandboxError($error->reason, $error->getMessage(), $error->status, $headers + $error->headers);
        }
    }

    private function pagination(mixed $value, int $max, array $headers): int
    {
        if ((! is_string($value) && ! is_int($value)) || ! preg_match('/\A[1-9][0-9]{0,3}\z/', (string) $value) || (int) $value > $max) {
            throw new SandboxError('invalid_query', 'Pagination parameters must be within the documented bounds.', 422, $headers);
        }

        return (int) $value;
    }
}
