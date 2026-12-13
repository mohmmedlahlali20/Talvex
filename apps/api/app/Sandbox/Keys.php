<?php

namespace App\Sandbox;

use Illuminate\Support\Carbon;
use Illuminate\Support\Facades\DB;

final class Keys
{
    public function __construct(private Budget $budget) {}

    public function issue(string $ip): array
    {
        $now = now();
        $clock = $now->timestamp;
        $secret = config('app.key');
        if (! is_string($secret) || $secret === '') {
            throw new SandboxError('unavailable', 'Key issuance is temporarily unavailable.', 503);
        }
        $ipHash = hash_hmac('sha256', intdiv($clock, Budget::DAY).'|'.$ip, $secret);
        $expires = $now->copy()->addDays($this->budget->limit('expires_days'));
        $id = bin2hex(random_bytes(12));
        $token = 'tvx_test_'.$id.'_'.bin2hex(random_bytes(32));

        DB::transaction(function () use ($ipHash, $clock, $now, $expires, $id, $token): void {
            $this->budget->require('issue:global', Budget::DAY, $this->budget->limit('issue_global_per_day'), $clock, 'issuance_global_limit', 1);
            $this->budget->require('issue:'.$ipHash, Budget::DAY, $this->budget->limit('issue_per_ip'), $clock, 'issuance_ip_limit', 1);
            DB::table('commercial.sandbox_keys')->insert([
                'id' => $id, 'token_hash' => hash('sha256', $token), 'scope' => 'sandbox:read',
                'status' => 'active', 'created_at' => $now, 'expires_at' => $expires,
            ]);
        }, 3);

        return [
            'key' => $token, 'expires_at' => $expires->utc()->toIso8601String(),
            'quota' => ['per_minute' => $this->budget->limit('per_minute'), 'per_day' => $this->budget->limit('per_day')],
        ];
    }

    public function authorize(?string $token): array
    {
        return DB::transaction(function () use ($token): array {
            $id = $this->verifiedId($token);
            $now = now();
            $clock = $now->timestamp;

            $minute = $this->budget->require('key:minute:'.$id, Budget::MINUTE, $this->budget->limit('per_minute'), $clock, 'key_limit');
            $day = $this->budget->require('key:day:'.$id, Budget::DAY, $this->budget->limit('per_day'), $clock, 'key_limit');

            DB::table('commercial.sandbox_keys')->where('id', $id)->update(['last_used_at' => $now]);

            return [...Budget::headers('X-RateLimit-', $minute), ...Budget::headers('X-DailyLimit-', $day)];
        }, 3);
    }

    public function revoke(?string $token): void
    {
        DB::transaction(function () use ($token): void {
            $id = $this->verifiedId($token, allowInactive: true);
            $this->revokeById($id);
        }, 3);
    }

    public function revokeById(string $id): void
    {
        DB::table('commercial.sandbox_keys')->where('id', $id)->where('status', 'active')
            ->update(['status' => 'revoked', 'revoked_at' => now()]);
    }

    private function verifiedId(?string $token, bool $allowInactive = false): string
    {
        if (! is_string($token) || ! preg_match('/\Atvx_test_([0-9a-f]{24})_[0-9a-f]{64}\z/', $token, $matches)) {
            throw new SandboxError('invalid_key', 'A valid sandbox bearer key is required.', 401, ['WWW-Authenticate' => 'Bearer']);
        }
        $record = DB::table('commercial.sandbox_keys')->where('id', $matches[1])->lockForUpdate()
            ->first(['token_hash', 'status', 'expires_at', 'scope']);
        $valid = hash_equals($record?->token_hash ?? str_repeat('0', 64), hash('sha256', $token));
        if (! $valid || ! $record || $record->scope !== 'sandbox:read') {
            throw new SandboxError('invalid_key', 'A valid sandbox bearer key is required.', 401, ['WWW-Authenticate' => 'Bearer']);
        }
        if (! $allowInactive && $record->status === 'revoked') {
            throw new SandboxError('revoked_key', 'This sandbox key was revoked.', 401, ['WWW-Authenticate' => 'Bearer']);
        }
        if (! $allowInactive && Carbon::parse($record->expires_at)->lte(now())) {
            throw new SandboxError('expired_key', 'This sandbox key has expired.', 401, ['WWW-Authenticate' => 'Bearer']);
        }

        return $matches[1];
    }
}
