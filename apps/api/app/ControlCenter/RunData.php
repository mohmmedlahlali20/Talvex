<?php

namespace App\ControlCenter;

use DateTimeImmutable;

final readonly class RunData
{
    public function __construct(
        public int $id,
        public string $source,
        public string $phase,
        public string $mode,
        public string $status,
        public string $started,
        public ?string $finished,
        public ?int $duration,
        public ?int $discovered,
        public ?int $collected,
        public ?int $duplicates,
        public ?int $valid,
        public ?int $invalid,
        public ?int $processingErrors,
    ) {}

    public static function from(object $row): self
    {
        $metrics = json_decode($row->metrics, true) ?: [];
        $total = self::count($metrics, 'total');
        $duplicates = self::count($metrics, 'duplicates');
        $collection = $row->phase === 'collect';
        $duration = $row->finished_at === null ? null : max(0, (int) round(
            ((float) (new DateTimeImmutable($row->finished_at))->format('U.u')
                - (float) (new DateTimeImmutable($row->started_at))->format('U.u')) * 1000
        ));

        return new self(
            $row->id, $row->source_code, $row->phase, self::mode($row->stream), $row->status,
            $row->started_at, $row->finished_at, $duration,
            $collection ? $total : null,
            $collection && $total !== null && $duplicates !== null ? $total - $duplicates : null,
            $duplicates,
            $collection ? null : self::count($metrics, 'valid'),
            $collection ? null : self::count($metrics, 'invalid'),
            self::count($metrics, 'processing_errors'),
        );
    }

    public static function count(array $metrics, string $key): ?int
    {
        return isset($metrics[$key]) && is_int($metrics[$key]) ? $metrics[$key] : null;
    }

    public static function mode(string $stream): string
    {
        return str_starts_with($stream, 'fixture-') ? 'Fixture' : 'Other';
    }
}
