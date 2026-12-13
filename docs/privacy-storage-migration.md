# Privacy-First Storage Audit & Safe Migration Plan

## Pre-Migration Storage Inspection (2026-12-13)

Inspection of the existing local `talvex` PostgreSQL database and MinIO buckets found synthetic fixture data generated under the v1 schema:

- **PostgreSQL `ingestion.source_postings`**: 15 rows (`fixture-v1`) referencing v1 Bronze JSON objects.
- **PostgreSQL `ingestion.silver_search_index`**: 12 rows, of which **11** had non-null `company` values (`"Entreprise fictive ..."`), plus `provenance.company` and `provenance.canonical_url` keys inside `evidence`.
- **PostgreSQL `analytics.sandbox_fixture_snapshots`**: 12 rows whose `observed_fields` included `company` and `canonical_url` keys.
- **MinIO `market-bronze`**: 15 JSON objects under `v1/fixture-v1/SRC-01..SRC-12/` containing `canonical_url` and `raw_payload.fields.company`.
- **MinIO `market-silver`**: 12 Parquet files under `v1/fixture-v1/SRC-01..SRC-12/` containing `company` and `canonical_url` columns, plus 1 quarantine JSON (`v1/quarantine/fixture-v1/SRC-01/...`).
- **MinIO `market-gold`**: 0 objects.

## Safe Migration Procedure (Before Any Legacy Object Deletion)

1. **Record audit & migrate PostgreSQL safely** (`php artisan migrate`):
   - `2026_01_06_000000_privacy_first_analytics_engine` captures the count of affected legacy rows into `ingestion.storage_privacy_audits` before modifying any data.
   - Copies existing `location` values into `city`, adds `region`, `content_fingerprint`, `semantic_signature`, `dedup_status`, and `privacy_validated`.
   - Scrubs prohibited keys (`company`, `canonical_url`, `description`, `email`, `phone`, `recruiter`, `company_logo`) from `silver_search_index.evidence` and `sandbox_fixture_snapshots.aggregate`.
   - Drops the `company` column from `ingestion.silver_search_index`.
2. **Re-run the v2 privacy-minimized Go engine** (fixture replay into Bronze & Silver Parquet):
   - Writes v2 Bronze JSON envelopes containing only allowlisted sanitized extraction inputs (no `canonical_url`, no `raw_payload`, no `company`).
   - Writes authoritative v2 Silver Parquet files without `company` or `canonical_url`, with `city`, `region`, `content_fingerprint`, `semantic_signature`, `dedup_status`, and `privacy_validated`.
3. **Verify zero prohibited fields remain** (`php artisan talvex:privacy-audit`):
   - Confirms PostgreSQL tables and error logs contain zero prohibited columns, keys, emails, or URLs.
4. **Explicitly purge superseded v1 MinIO objects only after verification**:
   - Once step 3 passes and new v2 Bronze/Silver objects are confirmed active in `ingestion.source_postings` and `ingestion.ingestion_runs`, legacy v1 object keys no longer referenced in PostgreSQL can be removed via MinIO lifecycle rules or an explicit maintenance command.

