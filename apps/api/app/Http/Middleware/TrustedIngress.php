<?php

namespace App\Http\Middleware;

use Illuminate\Http\Middleware\TrustProxies;
use Illuminate\Http\Request;

final class TrustedIngress extends TrustProxies
{
    protected $headers = Request::HEADER_X_FORWARDED_FOR | Request::HEADER_X_FORWARDED_PROTO;

    protected function proxies()
    {
        return array_values(array_filter(config('sandbox.trusted_proxies', []), static function (string $proxy): bool {
            [$address, $prefix] = array_pad(explode('/', $proxy, 2), 2, null);
            if (! filter_var($address, FILTER_VALIDATE_IP)) {
                return false;
            }

            return $prefix === null || (ctype_digit($prefix) && (int) $prefix <= (str_contains($address, ':') ? 128 : 32) && (int) $prefix > 0);
        }));
    }
}
