<?php

use App\Http\Controllers\AdminSessionController;
use App\Http\Controllers\ControlCenterController;
use App\Http\Controllers\SandboxAdminController;
use Illuminate\Support\Facades\Route;

Route::redirect('/', '/admin');
Route::middleware('guest')->group(function (): void {
    Route::get('/login', [AdminSessionController::class, 'create'])->name('login');
    Route::post('/login', [AdminSessionController::class, 'store'])->middleware('throttle:admin-login');
});

Route::middleware(['auth', 'can:access-control-center'])->group(function (): void {
    Route::post('/logout', [AdminSessionController::class, 'destroy'])->name('logout');
    Route::get('/admin/sandbox', [SandboxAdminController::class, 'index'])->name('admin.sandbox');
    Route::post('/admin/sandbox/{id}/revoke', [SandboxAdminController::class, 'revoke'])->where('id', '[a-f0-9]{24}')->name('admin.sandbox.revoke');
    Route::prefix('admin')->name('admin.')->controller(ControlCenterController::class)->group(function (): void {
        Route::get('/', 'overview')->name('overview');
        Route::get('/sources', 'sources')->name('sources');
        Route::get('/sources/{source}', 'source')->where('source', 'SRC-\d{2}')->name('sources.show');
        Route::get('/runs', 'runs')->name('runs');
        Route::get('/runs/{id}', 'run')->whereNumber('id')->name('runs.show');
        Route::get('/explorer', 'explorer')->name('explorer');
        Route::get('/explorer/{id}', 'posting')->whereNumber('id')->name('explorer.show');
        Route::get('/quality', 'quality')->name('quality');
        Route::get('/quarantine', 'quarantine')->name('quarantine');
        Route::get('/quarantine/{id}', 'quarantined')->whereNumber('id')->name('quarantine.show');
        Route::get('/storage', 'storage')->name('storage');
        Route::get('/health', 'health')->name('health');
    });
});
