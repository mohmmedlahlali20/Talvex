<?php

namespace App\Console\Commands;

use App\Models\Admin;
use Illuminate\Console\Command;
use Illuminate\Support\Facades\Hash;
use Illuminate\Support\Facades\Validator;
use Illuminate\Support\Str;

final class ProvisionAdmin extends Command
{
    protected $signature = 'talvex:admin {email} {--name=Administrator} {--password-stdin : Read the password from standard input}';

    protected $description = 'Provision an internal Control Center administrator';

    public function handle(): int
    {
        $email = Str::lower(trim((string) $this->argument('email')));
        $name = trim((string) $this->option('name'));
        $password = $this->option('password-stdin')
            ? rtrim((string) fgets(STDIN), "\r\n")
            : $this->secret('Password (at least 12 characters)');

        $validator = Validator::make(compact('email', 'name', 'password'), [
            'email' => ['required', 'email:rfc', 'max:255', 'unique:admins,email'],
            'name' => ['required', 'string', 'max:120'],
            'password' => ['required', 'string', 'min:12', 'max:72'],
        ]);

        if ($validator->fails() || strlen((string) $password) > 72) {
            $this->error($validator->errors()->first() ?: 'Use a password of at most 72 bytes.');

            return self::FAILURE;
        }

        Admin::create(['name' => $name, 'email' => $email, 'password' => Hash::make($password)]);
        $this->info('Administrator provisioned.');

        return self::SUCCESS;
    }
}
