<?php

namespace App\ControlCenter;

use Illuminate\Database\Query\Builder;
use Illuminate\Database\Query\JoinClause;
use Illuminate\Pagination\LengthAwarePaginator;
use Illuminate\Support\Collection;
use Illuminate\Support\Facades\DB;

final class Operations
{
    private const REASONS = [
        'malformed_record', 'missing_title', 'conflicting_title', 'invalid_bronze_contract',
        'privacy_violation_prohibited_field', 'privacy_violation_pii', 'privacy_violation_url', 'privacy_violation_employer_in_title',
        'checkpoint_saved', 'fixture_open_failed', 'checkpoint_read_failed', 'fixture_discovery_failed',
        'checkpoint_did_not_advance', 'fixture_retrieval_failed', 'posting_lookup_failed', 'bronze_encode_failed',
        'bronze_write_failed', 'page_commit_failed', 'collection_incomplete', 'postings_read_failed',
        'fingerprints_read_failed', 'bronze_read_or_integrity_failed', 'silver_parquet_failed', 'silver_write_failed',
        'quarantine_encode_failed', 'quarantine_write_failed',
    ];

    private const QUARANTINE = [
        'malformed_record', 'missing_title', 'conflicting_title', 'invalid_bronze_contract',
        'privacy_violation_prohibited_field', 'privacy_violation_pii', 'privacy_violation_url', 'privacy_violation_employer_in_title',
    ];

    private const PROHIBITED_FIELDS = [
        'company', 'canonical_url', 'description', 'raw_payload', 'email', 'phone', 'recruiter', 'company_logo',
    ];

    public function overview(): array
    {
        $quality = $this->quality();
        $terminal = $this->runQuery()->where('phase', 'process')->where('stream', 'like', 'fixture-%')
            ->whereIn('status', ['completed', 'failed', 'interrupted'])
            ->selectRaw("count(*) as total, count(*) filter (where status = 'completed') as successful")->first();
        $source = DB::table('ingestion.sources')
            ->selectRaw('count(*) as total, count(*) filter (where enabled) as enabled')->first();
        $bronze = DB::table('ingestion.source_postings')->where('stream', 'like', 'fixture-%')->count();
        $fields = collect($quality['fields']);
        $slots = $fields->sum('eligible');
        $providers = collect($quality['providers']);

        return [
            'registered' => $source->total, 'enabled' => $source->enabled,
            'bronze' => $bronze, 'silver' => $quality['totals']['valid'],
            'quarantined' => $quality['totals']['invalid'],
            'success' => $terminal->total ? round(100 * $terminal->successful / $terminal->total, 1) : null,
            'terminal_runs' => $terminal->total,
            'completeness' => $slots ? round(100 * $fields->sum('present') / $slots, 1) : null,
            'latest' => $quality['latest'],
            'privacy' => [
                'validated' => $quality['minimization']['privacy_validated'],
                'rejected' => $quality['minimization']['privacy_rejected'],
                'stripped_fields' => $quality['minimization']['stripped_fields_total'],
                'pii_redactions' => $quality['minimization']['pii_redactions_total'],
                'exact_duplicates' => $quality['dedup']['exact_duplicates'],
                'uncertain_semantic_matches' => $quality['dedup']['uncertain_semantic_matches'],
                'provider_requests' => (int) $providers->sum('requests'),
                'browser_ms' => (int) $providers->sum('browser_ms'),
            ],
            'recent' => $this->runQuery()->orderByDesc('id')->limit(6)->get()->map(RunData::from(...)),
        ];
    }

    public function sourceOptions(): Collection
    {
        return DB::table('ingestion.sources')->orderBy('code')->get(['code', 'name']);
    }

    public function sources(array $filters): LengthAwarePaginator
    {
        $latest = $this->runQuery()->where('stream', '!=', 'fixture-v1')->selectRaw('DISTINCT ON (source_code) source_code, id, status, started_at')
            ->orderBy('source_code')->orderByDesc('id');
        $records = DB::table('ingestion.source_postings')->where('stream', '!=', 'fixture-v1')
            ->selectRaw('source_code, count(*) as records')->groupBy('source_code');
        $errors = DB::table('ingestion.ingestion_errors as e')->join('ingestion.ingestion_runs as r', 'r.id', '=', 'e.run_id')
            ->where('e.reason', '!=', 'checkpoint_saved')
            ->selectRaw('r.source_code, count(*) as errors')->groupBy('r.source_code');
        $query = DB::table('ingestion.sources as s')
            ->leftJoin('ingestion.source_assessments as a', 'a.source_code', '=', 's.code')
            ->leftJoinSub($latest, 'r', 'r.source_code', '=', 's.code')
            ->leftJoinSub($records, 'p', 'p.source_code', '=', 's.code')
            ->leftJoinSub($errors, 'e', 'e.source_code', '=', 's.code')
            ->selectRaw('s.code, s.name, s.priority, s.enabled, r.id as latest_run, r.status as latest_status,
                r.started_at as activity, coalesce(p.records, 0) as records, coalesce(e.errors, 0) as errors,
                a.status as access, a.method as acquisition, a.assessed_on')
            ->selectRaw("case when r.status = 'completed' then 'Reachable' when r.status = 'failed' then 'Runtime failure' when a.status in ('RESTRICTED','PARTNERSHIP_REQUIRED','UNAVAILABLE') then 'Access restricted' when s.enabled = false then 'Disabled' else 'Not tested' end as readiness");

        if ($search = $filters['q'] ?? null) {
            $query->where(fn (Builder $q) => $q->whereLike('s.name', self::contains($search))
                ->orWhereLike('s.code', self::contains($search)));
        }
        if ($priority = $filters['priority'] ?? null) {
            $query->where('s.priority', $priority);
        }
        if (in_array($filters['status'] ?? '', ['enabled', 'disabled'], true)) {
            $query->where('s.enabled', $filters['status'] === 'enabled');
        }

        $order = ['code' => 's.code', 'name' => 's.name', 'priority' => 's.priority', 'records' => 'records', 'activity' => 'activity', 'status' => 's.enabled'];
        $query->orderBy($order[$filters['sort'] ?? 'code'], $filters['direction'] ?? 'asc')->orderBy('s.code');

        return $this->paginate($query, $filters);
    }

    public function source(string $code): array
    {
        $source = DB::table('ingestion.sources')->where('code', $code)->first();
        abort_if($source === null, 404);

        $assessment = DB::table('ingestion.source_assessments')->where('source_code', $code)->first();
        if ($assessment) {
            $assessment->details = json_decode($assessment->details, true, flags: JSON_THROW_ON_ERROR);
        }

        return [
            'source' => $source,
            'assessment' => $assessment,
            'records' => DB::table('ingestion.source_postings')->where('source_code', $code)->count(),
            'history' => $this->runQuery()->where('source_code', $code)->orderByDesc('id')->limit(15)->get()->map(RunData::from(...)),
            'quality' => collect($this->quality()['sources'])->firstWhere('source', $code),
        ];
    }

    public function runs(array $filters): LengthAwarePaginator
    {
        $query = $this->runQuery();
        $this->filterScope($query, $filters, 'source_code', 'stream');
        foreach (['phase', 'status'] as $column) {
            if (isset($filters[$column])) {
                $query->where($column, $filters[$column]);
            }
        }

        return $this->paginate($query->orderByDesc('id'), $filters)->through(RunData::from(...));
    }

    public function run(int $id): array
    {
        $run = $this->runQuery()->find($id);
        abort_if($run === null, 404);

        return [
            'run' => RunData::from($run),
            'checkpoint' => DB::table('ingestion.source_checkpoints')->where('source_code', $run->source_code)
                ->where('stream', $run->stream)->first(['cursor', 'completed', 'updated_at']),
            'errors' => DB::table('ingestion.ingestion_errors as e')->where('run_id', $id)->orderByDesc('id')
                ->limit(50)->get(['id', 'posting_id', 'reason', 'created_at'])->map($this->sanitize(...)),
            'providerUsage' => DB::table('ingestion.provider_usage')->where('run_id', $id)
                ->orderBy('provider')->get(['provider', 'requests_count', 'success_count', 'failure_count', 'budget_blocked_count', 'browser_ms']),
        ];
    }

    public function explorer(array $filters): LengthAwarePaginator
    {
        $query = DB::table('ingestion.silver_search_index');
        $this->filterScope($query, $filters, 'source_code', 'stream');
        if ($search = $filters['q'] ?? null) {
            $query->where(fn (Builder $q) => $q->whereLike('title', self::contains($search))
                ->orWhereLike('occupation', self::contains($search))->orWhereLike('posting_id', self::contains($search)));
        }
        if ($location = $filters['location'] ?? null) {
            $query->where(fn (Builder $q) => $q->whereLike('city', self::contains($location))
                ->orWhereLike('region', self::contains($location))
                ->orWhereLike('location', self::contains($location)));
        }
        if ($workMode = $filters['work_mode'] ?? null) {
            $query->whereLike('work_mode', self::contains($workMode));
        }

        return $this->paginate($query->orderByDesc('collected_at')->orderByDesc('id')->select([
            'id', 'source_code', 'stream', 'posting_id', 'title', 'occupation', 'city', 'region', 'sector', 'work_mode', 'dedup_status', 'privacy_validated', 'published_at',
        ]), $filters)->through(static function (object $item): object {
            $item->mode = RunData::mode($item->stream);
            unset($item->stream);

            return $item;
        });
    }

    public function posting(int $id): array
    {
        $row = DB::table('ingestion.silver_search_index')->find($id);
        abort_if($row === null, 404);
        $row->mode = RunData::mode($row->stream);
        $row->evidence = json_decode($row->evidence, true) ?: [];
        unset($row->stream, $row->artifact_key);

        return ['posting' => $row];
    }

    public function quarantine(array $filters): LengthAwarePaginator
    {
        $query = $this->quarantineQuery();
        $this->filterScope($query, $filters, 'r.source_code', 'r.stream');
        if ($search = $filters['q'] ?? null) {
            $query->where(fn (Builder $q) => $q->whereLike('e.posting_id', self::contains($search))
                ->orWhereLike('e.reason', self::contains($search)));
        }

        return $this->paginate($query->orderByDesc('e.id'), $filters)->through($this->sanitize(...));
    }

    public function quarantined(int $id): array
    {
        $item = $this->quarantineQuery()->where('e.id', $id)->first();
        abort_if($item === null, 404);

        return ['item' => $this->sanitize($item)];
    }

    public function quality(): array
    {
        $totals = array_fill_keys(['total', 'valid', 'invalid', 'duplicates', 'processing_errors'], 0);
        $minimization = [
            'stripped_fields_total' => 0,
            'pii_redactions_total' => 0,
            'privacy_validated' => 0,
            'privacy_rejected' => 0,
            'stripped_by_field' => [],
        ];
        $dedup = ['unique' => 0, 'exact_duplicates' => 0, 'uncertain_semantic_matches' => 0];
        $fields = [];
        $items = [];
        $latest = null;
        foreach ($this->latestFixtureResults() as $row) {
            $metrics = json_decode($row->metrics, true) ?: [];
            $counts = [];
            foreach (array_keys($totals) as $name) {
                $counts[$name] = RunData::count($metrics, $name);
                $totals[$name] += $counts[$name] ?? 0;
            }
            if (isset($metrics['minimization']) && is_array($metrics['minimization'])) {
                $m = $metrics['minimization'];
                $minimization['stripped_fields_total'] += (int) ($m['stripped_fields_total'] ?? 0);
                $minimization['pii_redactions_total'] += (int) ($m['pii_redactions_total'] ?? 0);
                $minimization['privacy_validated'] += (int) ($m['privacy_validated'] ?? 0);
                $minimization['privacy_rejected'] += (int) ($m['privacy_rejected'] ?? 0);
                foreach (($m['stripped_by_field'] ?? []) as $strippedField => $count) {
                    $minimization['stripped_by_field'][$strippedField] = ($minimization['stripped_by_field'][$strippedField] ?? 0) + (int) $count;
                }
            }
            if (isset($metrics['dedup']) && is_array($metrics['dedup'])) {
                foreach (array_keys($dedup) as $k) {
                    $dedup[$k] += (int) ($metrics['dedup'][$k] ?? 0);
                }
            }
            foreach (($metrics['field_completeness'] ?? []) as $name => $present) {
                if (in_array($name, self::PROHIBITED_FIELDS, true)) {
                    continue;
                }
                $field = $fields[$name] ?? ['field' => $name, 'present' => 0, 'eligible' => 0, 'state_eligible' => 0, 'missing' => null, 'conflicting' => null];
                $field['present'] += (int) $present;
                $field['eligible'] += $counts['valid'] ?? 0;
                if (isset($metrics['field_states'][$name])) {
                    $field['state_eligible'] += $counts['valid'] ?? 0;
                }
                foreach (['missing', 'conflicting'] as $state) {
                    if (isset($metrics['field_states'][$name][$state])) {
                        $field[$state] = ($field[$state] ?? 0) + (int) $metrics['field_states'][$name][$state];
                    } elseif (isset($metrics['field_states'][$name])) {
                        $field[$state] ??= 0;
                    }
                }
                $fields[$name] = $field;
            }
            $items[] = ['source' => $row->source_code, 'run' => $row->id, ...$counts];
            $latest = max($latest, $row->finished_at);
        }
        ksort($fields);
        ksort($minimization['stripped_by_field']);

        $recentErrors = DB::table('ingestion.ingestion_errors as e')
            ->join('ingestion.ingestion_runs as r', 'r.id', '=', 'e.run_id')
            ->where('r.phase', 'process')->where('r.stream', 'like', 'fixture-%')
            ->whereNull('e.posting_id')->orderByDesc('e.id')->limit(10)
            ->get(['e.id', 'e.run_id', 'r.source_code', 'e.reason', 'e.created_at'])
            ->map($this->sanitize(...));

        return [
            'totals' => $totals,
            'minimization' => $minimization,
            'dedup' => $dedup,
            'providers' => $this->providerUsage(),
            'fields' => array_values($fields),
            'sources' => $items,
            'latest' => $latest,
            'recentErrors' => $recentErrors,
        ];
    }

    public function providerUsage(): array
    {
        return DB::table('ingestion.provider_usage')
            ->groupBy('provider')
            ->orderBy('provider')
            ->selectRaw('provider, sum(requests_count)::int as requests, sum(success_count)::int as succeeded,
                sum(failure_count)::int as failed, sum(budget_blocked_count)::int as budget_blocked,
                sum(browser_ms)::bigint as browser_ms, max(recorded_at) as last_used')
            ->get()
            ->all();
    }

    public function storage(): array
    {
        $bronze = DB::table('ingestion.source_postings')
            ->selectRaw('count(distinct bronze_key) as objects, max(collected_at) as activity')->first();
        $artifacts = $this->runQuery()->where('status', 'completed')->whereNotNull('artifact_key')
            ->groupBy('artifact_key')->selectRaw("artifact_key, max(finished_at) as activity, max((metrics->>'artifact_bytes')::bigint) as bytes");
        $silver = DB::query()->fromSub($artifacts, 'a')->selectRaw(
            'count(*) as objects, max(activity) as activity, case when count(*) = count(bytes) then sum(bytes) end as bytes'
        )->first();
        $quarantine = $this->runQuery()->where('status', 'completed')->distinct()->count('quarantine_key');

        return [
            ['layer' => 'Bronze', 'bucket' => 'market-bronze', 'objects' => $bronze->objects, 'bytes' => null, 'activity' => $bronze->activity, 'scope' => 'Sanitized extraction inputs only (raw payloads discarded)'],
            ['layer' => 'Silver', 'bucket' => 'market-silver', 'objects' => $silver->objects + $quarantine, 'bytes' => $silver->bytes, 'activity' => $silver->activity, 'scope' => 'Authoritative privacy-validated Parquet and quarantine objects. Size covers Parquet.'],
            ['layer' => 'Gold', 'bucket' => 'market-gold', 'objects' => null, 'bytes' => null, 'activity' => null, 'scope' => 'Aggregated intelligence only (no individual records)'],
        ];
    }

    public function latestExecution(): ?RunData
    {
        $row = $this->runQuery()->orderByDesc('id')->first();

        return $row ? RunData::from($row) : null;
    }

    private function latestFixtureResults(): Collection
    {
        return $this->runQuery()->where('phase', 'process')->where('status', 'completed')
            ->where('stream', 'like', 'fixture-%')->selectRaw('DISTINCT ON (source_code) *')
            ->orderBy('source_code')->orderByDesc('finished_at')->orderByDesc('id')->get();
    }

    private function runQuery(): Builder
    {
        return DB::table('ingestion.ingestion_runs');
    }

    private function quarantineQuery(): Builder
    {
        return DB::table('ingestion.ingestion_errors as e')
            ->join('ingestion.ingestion_runs as r', fn (JoinClause $join) => $join->on('r.id', '=', 'e.run_id')->where('r.phase', 'process'))
            ->whereIn('e.reason', self::QUARANTINE)
            ->select(['e.id', 'e.run_id', 'e.posting_id', 'e.reason', 'e.created_at', 'r.source_code', 'r.stream']);
    }

    private function paginate(Builder $query, array $filters): LengthAwarePaginator
    {
        return $query->paginate((int) ($filters['per_page'] ?? 10))->appends($filters);
    }

    private function filterScope(Builder $query, array $filters, string $source, string $stream): void
    {
        if (isset($filters['source'])) {
            $query->where($source, $filters['source']);
        }
        if (isset($filters['mode'])) {
            $query->where($stream, $filters['mode'] === 'fixture' ? 'like' : 'not like', 'fixture-%');
        }
    }

    private function sanitize(object $record): object
    {
        $record->reason = in_array($record->reason, self::REASONS, true) ? $record->reason : 'details_unavailable';
        $record->posting_id = preg_match('/^[\pL\pN._:-]{1,120}$/u', $record->posting_id ?? '') ? $record->posting_id : null;
        if (isset($record->stream)) {
            $record->mode = RunData::mode($record->stream);
            unset($record->stream);
        }

        return $record;
    }

    private static function contains(string $value): string
    {
        return '%'.addcslashes($value, '\\%_').'%';
    }
}
