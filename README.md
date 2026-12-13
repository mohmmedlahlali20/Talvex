# Talvex

Talvex is an API-first Moroccan labor market intelligence platform. It serves aggregated market data for consumers such as OptimaCV.

## Local setup

1. Install PHP 8.4.1 or newer with Composer and PostgreSQL PDO support. Install Docker with Compose. For native engine builds, also install the Go version in `engine/go.mod` and a compatible C compiler.
2. Copy the root `.env.example` to `.env`, set both passwords, and run `docker compose build minio` followed by `docker compose up -d --wait` and `docker compose run --rm buckets`. The bucket command is safe to rerun.
3. Copy `apps/api/.env.example` to `apps/api/.env`. Match the database settings from the root `.env`.
4. From `apps/api`, run `composer install`, `php artisan key:generate`, `php artisan migrate --seed`, and `php artisan serve`.
5. Check `GET /api/v1/health` and `GET /api/v1/readiness` at `http://127.0.0.1:8000`.

For engine checks, export `DATABASE_URL` (a PostgreSQL URL with URL-encoded credentials), `S3_ENDPOINT` (normally `http://127.0.0.1:9000`), `AWS_REGION=us-east-1`, `AWS_ACCESS_KEY_ID`, and `AWS_SECRET_ACCESS_KEY`. Use the MinIO username and password for AWS credentials. From `engine`, run `go run ./cmd/collector --check`, `go run ./cmd/processor --check`, or `go run ./cmd/analytics --check`.

For Linux execution on Docker Desktop, set `DATABASE_URL` in an ignored root `.env.engine` file. Use `postgres:5432` as the host and port in that URL. From the repository root, run `docker compose --env-file .env --env-file .env.engine run --rm --build engine --check`. For the other commands, pass `--entrypoint /usr/local/bin/processor` or `--entrypoint /usr/local/bin/analytics` before `engine`.

Run `php vendor/bin/pint --test` and `php artisan test` in `apps/api`. For Laravel tests, create the dedicated test database with `docker compose exec postgres createdb -U talvex talvex_test`. Replace `talvex` with your PostgreSQL user if you changed it. Run `go mod verify`, `go vet ./...`, `go test ./...`, and `go build ./cmd/...` from `engine`.

The v1 endpoint contract is in `contracts/openapi/v1.yaml`.

## Sprint 02 fixture ingestion

Run the Laravel migrations before starting the fixture pipeline. From the repository root, with PostgreSQL and MinIO running and `.env.engine` configured as shown above:

```sh
docker compose --env-file .env --env-file .env.engine build engine
docker compose --env-file .env --env-file .env.engine run --rm engine --fixtures --source SRC-01 --max-pages 1
docker compose --env-file .env --env-file .env.engine run --rm engine --fixtures
docker compose --env-file .env --env-file .env.engine run --rm --entrypoint /usr/local/bin/processor engine --fixtures
```

The collector resumes from its last committed page. Rerun the collector to confirm a completed checkpoint skips work. Rerun the processor to confirm the same snapshot resolves to the same object key. Both commands accept `--source`, `--workers`, `--timeout` and `--retries`. Use a fresh fixture database for the optional acceptance test, then perform the pause, resume and replay steps above. From `engine`, run `go test -count=1 ./tests` with the engine connection variables and `TALVEX_FIXTURE_INTEGRATION=1`.

Bronze stores allowlisted synthetic source payloads in content-addressed JSON envelopes. PostgreSQL records the authoritative collection timestamp and deduplicates by source, fixture stream and posting ID. The first occurrence of an ID wins within a fixture stream. Change the fixture stream version when changing its input dataset. Silver publishes typed Parquet by source with nullable fields and JSON provenance. Quarantine contains posting identifiers and reason codes. Inspect run status, counters and artifact keys in `ingestion.ingestion_runs`, and error codes in `ingestion.ingestion_errors`.

The processor counts duplicate input rows in the total. Field completeness is the count of valid rows with an observed or inferred value, divided by the valid row count for a rate. Conflicts and ambiguous values preserve evidence and leave the normalized value null. Dates retain source precision. A single stated salary populates the minimum and leaves the maximum null.

See [the Emploi.ma access assessment](docs/emploi-ma-access.md) and [the versioned job schemas](contracts/schemas).

## Control Center

With Node.js 24 available, run `composer install`, `npm ci`, `npm run build`, and `php artisan migrate` from `apps/api`. Provision an administrator with `php artisan talvex:admin admin@example.com --name="Operations"` and enter a unique password at the hidden prompt. Run `php artisan serve` and open `/admin`. Use a persistent Laravel session and cache driver, such as the file drivers in the example. In production, serve over HTTPS with `APP_ENV=production` and secure cookies enabled. Configure `TALVEX_MINIO_HEALTH_URL` for the infrastructure probe.

Run the fixture processor after migrating to backfill the searchable Silver index and field-state counts for existing artifacts. The processor publishes at most 200 projected postings per source and stream in the same transaction as the successful run. Parquet remains the source dataset. The control center uses indexed records, selected quality counts, and recorded object references for its tables. Collection and processing run through the existing CLI commands.

Run `npm run typecheck` and `npm run build` to verify the client. The optional Chromium smoke test is `node tests/browser/control-center.mjs` with `TALVEX_BROWSER_URL`, `TALVEX_BROWSER_EMAIL`, and `TALVEX_BROWSER_PASSWORD` in the environment. Point it at a local fixture environment with a fresh administrator session and generated Silver artifacts. Set `TALVEX_CHROME` to a local Chromium executable when using a system browser, or install Playwright Chromium. Set `TALVEX_BROWSER_SCREENSHOTS` to save its three screenshots.
