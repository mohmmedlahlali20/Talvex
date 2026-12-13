<?php

namespace Tests\Feature;

use App\Sandbox\Keys;
use Illuminate\Foundation\Testing\DatabaseMigrations;
use Illuminate\Support\Facades\DB;
use Symfony\Component\Process\Process;
use Tests\TestCase;

final class SandboxConcurrencyTest extends TestCase
{
    use DatabaseMigrations;

    public function test_parallel_requests_cannot_overspend_one_key(): void
    {
        $this->freezeTime();
        $appKey = 'base64:'.base64_encode(random_bytes(32));
        config(['app.key' => $appKey, 'database.default' => 'pgsql']);
        $db = config('database.connections.pgsql');
        $this->assertSame('talvex_test', $db['database']);
        $token = app(Keys::class)->issue('192.0.2.20')['key'];
        $worker = <<<'PHP'
            require 'vendor/autoload.php';
            $app = require 'bootstrap/app.php';
            $app->make(Illuminate\Contracts\Console\Kernel::class)->bootstrap();
            Illuminate\Support\Facades\Date::setTestNow(getenv('TALVEX_TEST_CLOCK'));
            try {
                $app->make(App\Sandbox\Keys::class)->authorize(trim(stream_get_contents(STDIN)));
                echo '200';
            } catch (App\Sandbox\SandboxError $error) {
                echo $error->status;
            }
            PHP;
        $processes = [];
        for ($attempt = 0; $attempt < 5; $attempt++) {
            $process = new Process([PHP_BINARY, '-r', $worker], base_path(), [
                'APP_ENV' => 'testing',
                'APP_KEY' => $appKey,
                'DB_DATABASE' => $db['database'],
                'DB_HOST' => $db['host'],
                'DB_PORT' => $db['port'],
                'DB_USERNAME' => $db['username'],
                'DB_PASSWORD' => $db['password'],
                'SANDBOX_PER_MINUTE' => '2',
                'SANDBOX_PER_DAY' => '100',
                'TALVEX_TEST_CLOCK' => now()->toIso8601String(),
            ], $token, 40);
            $process->start();
            $processes[] = $process;
        }

        $responses = [];
        foreach ($processes as $process) {
            $this->assertSame(0, $process->wait(), 'Sandbox quota worker failed.');
            $responses[] = trim($process->getOutput());
        }
        sort($responses);
        $this->assertSame(['200', '200', '429', '429', '429'], $responses);
        $this->assertSame(2, DB::table('commercial.sandbox_counters')->where('bucket', 'like', 'key:day:%')->sum('hits'));
    }
}
