# Talvex

Talvex is an API-first Moroccan labor market intelligence platform. It serves aggregated market data for consumers such as OptimaCV.

## Local setup

1. Install PHP 8.2 or newer with Composer and PostgreSQL PDO support. Install Docker with Compose. For native engine builds, also install the Go version in `engine/go.mod` and a compatible C compiler.
2. Copy the root `.env.example` to `.env`, set both passwords, and run `docker compose build minio` followed by `docker compose up -d --wait` and `docker compose run --rm buckets`. The bucket command is safe to rerun.
3. Copy `apps/api/.env.example` to `apps/api/.env`. Match the database settings from the root `.env`.
4. From `apps/api`, run `composer install`, `php artisan key:generate`, `php artisan migrate --seed`, and `php artisan serve`.
5. Check `GET /api/v1/health` and `GET /api/v1/readiness` at `http://127.0.0.1:8000`.

For engine checks, export `DATABASE_URL` (a PostgreSQL URL with URL-encoded credentials), `S3_ENDPOINT` (normally `http://127.0.0.1:9000`), `AWS_REGION=us-east-1`, `AWS_ACCESS_KEY_ID`, and `AWS_SECRET_ACCESS_KEY`. Use the MinIO username and password for AWS credentials. From `engine`, run `go run ./cmd/collector --check`, `go run ./cmd/processor --check`, or `go run ./cmd/analytics --check`.

For Linux execution on Docker Desktop, set `DATABASE_URL` in an ignored root `.env.engine` file. Use `postgres:5432` as the host and port in that URL. From the repository root, run `docker compose --env-file .env --env-file .env.engine run --rm --build engine --check`. For the other commands, pass `--entrypoint /usr/local/bin/processor` or `--entrypoint /usr/local/bin/analytics` before `engine`.

Run `php vendor/bin/pint --test` and `php artisan test` in `apps/api`. For Laravel tests, create the dedicated test database with `docker compose exec postgres createdb -U talvex talvex_test`. Replace `talvex` with your PostgreSQL user if you changed it. Run `go mod verify`, `go vet ./...`, `go test ./...`, and `go build ./cmd/...` from `engine`.

The v1 endpoint contract is in `contracts/openapi/v1.yaml`.
