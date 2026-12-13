---
title: Rate limits
description: Account for UTC windows, key issuance limits and shared capacity.
---

## Default limits

- 10 requests per key per minute and 100 per UTC day.
- 3 issuances per IP per UTC day and 200 total issuances per UTC day.
- 120 shared requests per minute and 5,000 per UTC day across sandbox routes.
- Sandbox query strings and payloads are limited to 1 KiB. The API accepts only documented query parameters.
- Keys expire after 30 days.

Limits are deployment settings. The issuance response includes the current per-key quotas.

## Read quota headers

Successful protected requests return `X-RateLimit-Limit`, `X-RateLimit-Remaining`, and `X-RateLimit-Reset` for the minute window, plus the equivalent `X-DailyLimit-*` headers. Reset values are Unix timestamps in UTC seconds. HTTP 429 returns `Retry-After` in seconds. Shared or issuance limits can also return 429.

## Retry carefully

Wait for the indicated reset and spread retry attempts across clients. A request admitted to a key quota can count even if its query fails validation or no fixture snapshot is available.
