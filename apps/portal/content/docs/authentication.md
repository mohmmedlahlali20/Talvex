---
title: Authentication
description: Issue, use and revoke a sandbox bearer key.
---

## Issue a key

Send `POST /api/v1/sandbox/keys` with no body, or use [Get API key](/api-key). The response includes your key, its expiry and per-key quotas. The full token is shown once. Store it somewhere secure.

## Send the key

Set `Authorization: Bearer <key>` on sandbox data requests. Use HTTPS outside a local test environment. Keep keys out of URL parameters, repositories, logs and shared screenshots.

## Revoke access

Send `POST /api/v1/sandbox/keys/revoke` with the key in the Authorization header, or paste it into the revocation form. A successful revocation returns HTTP 204. The same key can no longer query data.

Keys expire after 30 days by default. Administrators can revoke keys and see lookup IDs and usage, while the complete key is only returned to its issuer.
