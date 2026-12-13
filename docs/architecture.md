# Talvex architecture

Laravel owns the REST contract and PostgreSQL migrations. Market, Taxonomy, Analytics, Identity, Billing, and ApiAccess are future modular boundaries. Sprint 01 creates the source registry with 12 disabled entries. Enabling a source follows verification of its access method and collection policy.

The Go commands call application checks through PostgreSQL, S3, and DuckDB adapters. DuckDB runs inside the engine. The S3 adapter uses MinIO locally and can point to Cloudflare R2 in production.

Bronze holds temporary raw source data in object storage. Silver holds normalized, versioned historical Parquet data for DuckDB processing. Gold serves aggregated results through PostgreSQL. Talvex publishes aggregated intelligence and keeps original job postings out of the public API.

Preserve nulls and missing values. Record field-level provenance and distinguish observations from inferences with confidence scores. Future processing will deduplicate across sources, retain historical versions, track data quality and completeness, and support French, Arabic, and English. Missing information stays missing.
