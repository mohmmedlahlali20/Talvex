<?php

use App\Models\Admin;

return [
    'defaults' => ['guard' => 'web'],
    'guards' => ['web' => ['driver' => 'session', 'provider' => 'admins']],
    'providers' => ['admins' => ['driver' => 'eloquent', 'model' => Admin::class]],
];
