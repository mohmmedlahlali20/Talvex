<?php

return [
    'per_minute' => (int) env('SANDBOX_PER_MINUTE', 10),
    'per_day' => (int) env('SANDBOX_PER_DAY', 100),
    'issue_per_ip' => (int) env('SANDBOX_ISSUE_PER_IP', 3),
    'issue_global_per_day' => (int) env('SANDBOX_ISSUE_GLOBAL_PER_DAY', 200),
    'global_per_minute' => (int) env('SANDBOX_GLOBAL_PER_MINUTE', 120),
    'global_per_day' => (int) env('SANDBOX_GLOBAL_PER_DAY', 5000),
    'expires_days' => (int) env('SANDBOX_EXPIRES_DAYS', 30),
    'max_request_bytes' => (int) env('SANDBOX_MAX_REQUEST_BYTES', 1024),
    'min_group_size' => (int) env('SANDBOX_MIN_GROUP_SIZE', 3),
    'trusted_proxies' => array_values(array_filter(array_map('trim', explode(',', (string) env('SANDBOX_TRUSTED_PROXIES', ''))))),
];
