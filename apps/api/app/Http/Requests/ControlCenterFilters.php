<?php

namespace App\Http\Requests;

use Illuminate\Foundation\Http\FormRequest;

final class ControlCenterFilters extends FormRequest
{
    public function authorize(): bool
    {
        return $this->user()?->can('access-control-center') ?? false;
    }

    public function rules(): array
    {
        return [
            'q' => ['nullable', 'string', 'max:100'],
            'source' => ['nullable', 'regex:/^SRC-\d{2}$/'],
            'location' => ['nullable', 'string', 'max:120'],
            'status' => ['nullable', 'in:running,completed,failed,interrupted,enabled,disabled'],
            'priority' => ['nullable', 'in:P0,P1,P2'],
            'phase' => ['nullable', 'in:collect,process'],
            'mode' => ['nullable', 'in:fixture,other'],
            'work_mode' => ['nullable', 'string', 'max:120'],
            'sort' => ['nullable', 'in:code,name,priority,records,activity,status'],
            'direction' => ['nullable', 'in:asc,desc'],
            'page' => ['nullable', 'integer', 'min:1', 'max:10000'],
            'per_page' => ['nullable', 'integer', 'in:10,25,50'],
        ];
    }

    protected function getRedirectUrl(): string
    {
        return $this->url();
    }
}
