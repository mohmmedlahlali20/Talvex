# Talvex Developer Portal

The portal is a Nuxt SSR app for the synthetic sandbox. It serves documentation and the OpenAPI contract from the monorepo. It does not collect live jobs.

## Local setup

1. Start PostgreSQL and MinIO using the repository Compose setup. Run `php artisan migrate --seed` from `apps/api`.
2. Replay one full fixture processing pass with the existing Go processor after the migration. This publishes the sandbox aggregates from all normalized fixture rows. The normal collector and processor commands are in the root README.
3. Run Laravel on `http://127.0.0.1:18081`, or choose an origin and set `NUXT_PUBLIC_API_ORIGIN` accordingly. In the Laravel environment, set `SANDBOX_ALLOWED_ORIGINS` to the exact portal origins. The default allows `http://localhost:3000` and `http://127.0.0.1:3000`.
4. From `apps/portal`, install Node.js 24 and pnpm 11.22 and run `pnpm install --frozen-lockfile` followed by `pnpm dev --host 127.0.0.1 --port 3000`.

## Build and deploy

Build from the monorepo with `pnpm build` in `apps/portal`. Run `node .output/server/index.mjs` on a hosting service with Node.js 24. The build includes the documentation database and OpenAPI asset. Set `NUXT_PUBLIC_SITE_ORIGIN` to the portal's public HTTPS origin and `NUXT_PUBLIC_API_ORIGIN` to the separate Laravel HTTPS origin. Only the Laravel API needs access to PostgreSQL. Local MinIO and PostgreSQL ports should stay private.

Set `APP_KEY` in Laravel and run the Laravel scheduler so sandbox retention cleanup runs daily. Leave `SANDBOX_TRUSTED_PROXIES` unset unless ingress is behind a known proxy. If configured, supply the exact proxy addresses or CIDRs and have the trusted edge replace forwarded headers. Apply a body limit at ingress and PHP as well as the sandbox limit. See `apps/api/.env.example` for defaults.

## Verify

Run `pnpm run lint`, `pnpm run typecheck`, `pnpm run contract`, and `pnpm build`. To smoke-test the built portal, start the portal and the fixture-backed Laravel server and run `node tests/browser.mjs`. Optional test variables are `TALVEX_PORTAL_URL`, `TALVEX_API_URL`, `TALVEX_CHROME`, and `TALVEX_BROWSER_SCREENSHOTS`. The smoke test issues and revokes one local key. It requires an available issuance slot. No live-source collection is involved.

## Scheduled market worker

The Go `market-worker` runs the configured live collector and processor under a PostgreSQL advisory lock. Set `TALVEX_MARKET_WORKER_INTERVAL=24h` (or another Go duration) and start it with the engine profile:

```powershell
$env:TALVEX_MARKET_WORKER_INTERVAL = '24h'
docker compose --profile engine up -d market-worker
```

It skips overlapping runs, continues after source failures, and never treats fixture records as live data. Weekly comparison is available at `/api/v1/market/weekly-comparison`.
