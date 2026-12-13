<?php

namespace App\Console\Commands;

use Illuminate\Console\Command;
use Illuminate\Support\Facades\DB;

final class PruneSandbox extends Command
{
    protected $signature = 'talvex:prune-sandbox';

    protected $description = 'Remove expired sandbox counters and inactive keys beyond their retention window';

    public function handle(): int
    {
        $now = now();
        $counters = DB::table('commercial.sandbox_counters')->where('retain_until', '<=', $now)->delete();
        $keys = DB::table('commercial.sandbox_keys')->where(function ($query) use ($now): void {
            $cutoff = $now->copy()->subDays(30);
            $query->where('expires_at', '<=', $cutoff)->orWhere('revoked_at', '<=', $cutoff);
        })->delete();

        $this->info("Pruned {$counters} counters and {$keys} keys.");

        return self::SUCCESS;
    }
}
