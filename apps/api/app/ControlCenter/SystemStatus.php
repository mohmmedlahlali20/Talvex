<?php

namespace App\ControlCenter;

use Illuminate\Support\Facades\Cache;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Http;
use Throwable;

final class SystemStatus
{
    public function checks(): array
    {
        return [
            ['name' => 'Laravel', 'status' => 'Available', 'detail' => 'The control center responded.'],
            ['name' => 'PostgreSQL', 'status' => $this->database(), 'detail' => 'Operational database connection'],
            ['name' => 'MinIO', 'status' => $this->objectStorage(), 'detail' => 'Object storage health endpoint'],
        ];
    }

    private function database(): string
    {
        try {
            DB::select('SELECT 1');

            return 'Available';
        } catch (Throwable) {
            return 'Unavailable';
        }
    }

    private function objectStorage(): string
    {
        $endpoint = config('talvex.minio_health_url');
        if (! is_string($endpoint) || $endpoint === '') {
            return 'Unknown';
        }

        return Cache::remember('admin.minio.status', 20, static function () use ($endpoint): string {
            try {
                return Http::connectTimeout(0.5)->timeout(1)->withoutRedirecting()->get($endpoint)->successful()
                    ? 'Available' : 'Unavailable';
            } catch (Throwable) {
                return 'Unavailable';
            }
        });
    }
}
