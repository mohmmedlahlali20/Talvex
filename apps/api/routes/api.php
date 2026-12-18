<?php

use App\Http\Controllers\MarketController;
use App\Http\Controllers\SandboxController;
use App\Http\Middleware\SandboxTraffic;
use App\Market\LiveMarket;
use App\Sandbox\FixtureMarket;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Route;

Route::prefix('v1')->group(function (): void {
    Route::prefix('sandbox')->middleware(SandboxTraffic::class)->name('sandbox.')->group(function (): void {
        Route::post('/keys', [SandboxController::class, 'issue'])->name('keys.issue');
        Route::post('/keys/revoke', [SandboxController::class, 'revoke'])->name('keys.revoke');
        foreach (FixtureMarket::OPERATIONS as $operation) {
            $path = in_array($operation, ['data-quality', 'sources'], true) ? $operation : 'market/'.$operation;
            Route::get($path, [SandboxController::class, 'market'])->defaults('operation', $operation)->name($operation);
        }
    });
    Route::prefix('market')->name('market.')->group(function (): void {
        Route::get('/weekly-comparison', [MarketController::class, 'weeklyComparison'])->name('weekly-comparison');
        foreach (LiveMarket::OPERATIONS as $operation) {
            Route::get($operation, [MarketController::class, 'show'])->defaults('operation', $operation)->name($operation);
        }
    });
    Route::get('/health', fn () => response()->json(['status' => 'ok']));
    Route::get('/readiness', function () {
        try {
            DB::select('SELECT 1');
        } catch (Exception $exception) {
            report($exception);

            return response()->json(['error' => ['message' => 'Database unavailable.']], 503);
        }

        return response()->json(['status' => 'ready']);
    });
});
