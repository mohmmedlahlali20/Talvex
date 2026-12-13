<?php

namespace App\Sandbox;

use RuntimeException;

final class SandboxError extends RuntimeException
{
    public function __construct(
        public readonly string $reason,
        string $message,
        public readonly int $status,
        public readonly array $headers = [],
    ) {
        parent::__construct($message);
    }
}
