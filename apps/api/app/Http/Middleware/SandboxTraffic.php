<?php

namespace App\Http\Middleware;

use App\Sandbox\Budget;
use App\Sandbox\FixtureMarket;
use App\Sandbox\SandboxError;
use Closure;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;
use Symfony\Component\HttpFoundation\Response;
use Throwable;

final class SandboxTraffic
{
    public function __construct(private Budget $budget) {}

    public function handle(Request $request, Closure $next): Response
    {
        try {
            $max = $this->budget->limit('max_request_bytes');
            if ((int) $request->header('Content-Length', '0') > $max
                || strlen($request->getQueryString() ?? '') > $max
                || strlen($request->header('Authorization', '')) > 160
                || strlen((string) stream_get_contents($request->getContent(true), $max + 1)) > $max) {
                throw new SandboxError('request_too_large', 'The sandbox request exceeds the allowed size.', 413);
            }
            $now = now()->timestamp;
            DB::transaction(function () use ($now): void {
                $this->budget->require('traffic:global:minute', Budget::MINUTE, $this->budget->limit('global_per_minute'), $now, 'global_limit');
                $this->budget->require('traffic:global:day', Budget::DAY, $this->budget->limit('global_per_day'), $now, 'global_limit');
            }, 3);

            $response = $next($request);
            $response->headers->set('Cache-Control', 'no-store');
            $response->headers->set('X-Content-Type-Options', 'nosniff');

            return $response;
        } catch (SandboxError $error) {
            return $this->failure($error);
        } catch (Throwable) {
            return $this->failure(new SandboxError('unavailable', 'The sandbox is temporarily unavailable.', 503));
        }
    }

    public function failure(SandboxError $error): Response
    {
        try {
            $this->budget->take('error:'.$error->reason, Budget::DAY, 1000000, now()->timestamp);
        } catch (Throwable) {
            // The response stays independent of telemetry availability.
        }

        return response()->json([
            'error' => ['code' => $error->reason, 'message' => $error->getMessage()],
            'meta' => ['environment' => 'sandbox', 'synthetic' => true, 'dataset_version' => FixtureMarket::VERSION],
        ], $error->status, ['Cache-Control' => 'no-store', 'X-Content-Type-Options' => 'nosniff', ...$error->headers]);
    }
}
