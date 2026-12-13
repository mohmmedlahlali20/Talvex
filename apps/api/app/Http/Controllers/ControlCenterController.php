<?php

namespace App\Http\Controllers;

use App\ControlCenter\Operations;
use App\ControlCenter\SystemStatus;
use App\Http\Requests\ControlCenterFilters;
use Inertia\Inertia;
use Inertia\Response;

final class ControlCenterController
{
    public function __construct(private Operations $operations) {}

    public function overview(SystemStatus $status): Response
    {
        return Inertia::render('admin/Overview', ['overview' => $this->operations->overview(), 'checks' => $status->checks()]);
    }

    public function sources(ControlCenterFilters $request): Response
    {
        return $this->listing('sources', $request);
    }

    public function source(string $source): Response
    {
        return Inertia::render('admin/Detail', ['kind' => 'sources', ...$this->operations->source($source)]);
    }

    public function runs(ControlCenterFilters $request): Response
    {
        return $this->listing('runs', $request);
    }

    public function run(int $id): Response
    {
        return Inertia::render('admin/Detail', ['kind' => 'runs', ...$this->operations->run($id)]);
    }

    public function explorer(ControlCenterFilters $request): Response
    {
        return $this->listing('explorer', $request);
    }

    public function posting(int $id): Response
    {
        return Inertia::render('admin/Detail', ['kind' => 'explorer', ...$this->operations->posting($id)]);
    }

    public function quarantine(ControlCenterFilters $request): Response
    {
        return $this->listing('quarantine', $request);
    }

    public function quarantined(int $id): Response
    {
        return Inertia::render('admin/Detail', ['kind' => 'quarantine', ...$this->operations->quarantined($id)]);
    }

    public function quality(): Response
    {
        return Inertia::render('admin/Quality', ['quality' => $this->operations->quality()]);
    }

    public function storage(): Response
    {
        return Inertia::render('admin/Observability', ['kind' => 'storage', 'layers' => $this->operations->storage()]);
    }

    public function health(SystemStatus $status): Response
    {
        return Inertia::render('admin/Observability', [
            'kind' => 'health',
            'checks' => $status->checks(),
            'execution' => $this->operations->latestExecution(),
            'providers' => $this->operations->providerUsage(),
        ]);
    }

    private function listing(string $kind, ControlCenterFilters $request): Response
    {
        $filters = $request->validated();

        return Inertia::render('admin/Listing', [
            'kind' => $kind,
            'rows' => $this->operations->{$kind}($filters),
            'filters' => $filters,
            'sourceOptions' => $kind === 'sources' ? [] : $this->operations->sourceOptions(),
        ]);
    }
}
