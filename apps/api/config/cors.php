<?php

return [
    'paths' => ['api/v1/sandbox', 'api/v1/sandbox/*', 'api/v1/health', 'api/v1/readiness'],
    'allowed_methods' => ['GET', 'POST', 'OPTIONS'],
    'allowed_origins' => array_values(array_filter(
        array_map('trim', explode(',', (string) env('SANDBOX_ALLOWED_ORIGINS', 'http://localhost:3000,http://127.0.0.1:3000'))),
        static fn (string $origin): bool => preg_match('~^https?://[a-z0-9.-]+(?::[0-9]+)?$~iD', $origin) === 1,
    )),
    'allowed_origins_patterns' => [],
    'allowed_headers' => ['Authorization', 'Content-Type', 'Accept'],
    'exposed_headers' => ['X-RateLimit-Limit', 'X-RateLimit-Remaining', 'X-RateLimit-Reset', 'X-DailyLimit-Limit', 'X-DailyLimit-Remaining', 'X-DailyLimit-Reset', 'Retry-After'],
    'max_age' => 600,
    'supports_credentials' => false,
];
