<?php

namespace App\Http\Controllers;

use App\Sandbox\Budget;
use App\Sandbox\Keys;
use Illuminate\Http\RedirectResponse;
use Illuminate\Support\Facades\DB;
use Inertia\Inertia;
use Inertia\Response;

final class SandboxAdminController
{
    public function index(Budget $budget): Response
    {
        $now = now();
        $day = intdiv($now->timestamp, Budget::DAY) * Budget::DAY;
        $keys = DB::table('commercial.sandbox_keys');

        return Inertia::render('admin/Sandbox', [
            'counts' => [
                'active' => (clone $keys)->where('status', 'active')->where('expires_at', '>', $now)->count(),
                'expired' => (clone $keys)->where('status', 'active')->where('expires_at', '<=', $now)->count(),
                'revoked' => (clone $keys)->where('status', 'revoked')->count(),
                'requests' => DB::table('commercial.sandbox_counters')->where('bucket', 'like', 'key:day:%')->where('window_start', $day)->sum('hits'),
            ],
            'dailyLimit' => $budget->limit('per_day'),
            'keys' => $keys->leftJoin('commercial.sandbox_counters as c', function ($join) use ($day): void {
                $join->on('c.bucket', '=', DB::raw("concat('key:day:', commercial.sandbox_keys.id)"))->where('c.window_start', $day);
            })->select([
                'id', 'status', 'created_at', 'expires_at', 'last_used_at', 'revoked_at',
            ])->selectRaw('coalesce(c.hits, 0) as requests_today')
                ->orderByDesc('created_at')->orderBy('id')->paginate(25)
                ->through(static function (object $key) use ($now): object {
                    if ($key->status === 'active' && $now->gte($key->expires_at)) {
                        $key->status = 'expired';
                    }

                    return $key;
                }),
            'errors' => DB::table('commercial.sandbox_counters')->where('bucket', 'like', 'error:%')
                ->orderByDesc('window_start')->orderBy('bucket')->limit(30)
                ->selectRaw('substr(bucket, 7) as reason, to_timestamp(window_start) as day, hits')->get(),
        ]);
    }

    public function revoke(string $id, Keys $keys): RedirectResponse
    {
        $keys->revokeById($id);

        return back();
    }
}
