<?php

use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Route;

Route::prefix('v1')->group(function (): void {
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
