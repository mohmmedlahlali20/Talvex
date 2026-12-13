---
title: Data quality
description: Read fixture provenance, coverage and missing fields correctly.
---

## Dataset provenance

The Go processor publishes sandbox aggregates from all normalized jobs in a completed fixture snapshot. It excludes invalid and duplicate inputs. Talvex identifies the snapshot in each data response so callers can distinguish runs.

## Interpret field coverage

`meta.sample_size` is the count of valid normalized records contributing to the overall snapshot. For group endpoints, `meta.known_count` is the number of records with a known field. A posting can have multiple skills. A group count is a fixture-record count and does not estimate market demand.

The field-completeness endpoint counts observed or inferred values. Missing, ambiguous or conflicting values that were not normalized contribute to the unavailable count. It does not backfill missing values. An empty region response is expected because this fixture contract has no verified region field.

## Source status

The sources endpoint exposes live and fixture availability separately. Live collection is disabled for all registered sources. Synthetic records should not be used as real Moroccan labor market statistics.
