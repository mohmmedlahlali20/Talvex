---
title: Errors
description: Handle sanitized sandbox errors by status and code.
---

## Error envelope

Sandbox errors return an `error` object with a stable `code` and a readable `message`. The `meta` object identifies the sandbox and fixture version.

| Status | Example codes | What to do |
| --- | --- | --- |
| 401 | `invalid_key`, `expired_key`, `revoked_key` | Check the bearer header or issue a current key. |
| 413 | `request_too_large` | Shorten the request and use documented inputs. |
| 422 | `invalid_query` | Correct unsupported parameters or pagination bounds. |
| 429 | `key_limit`, `issuance_ip_limit`, `issuance_global_limit`, `global_limit` | Wait for the `Retry-After` value. |
| 503 | `unavailable`, `snapshot_unavailable` | Check [Status](/status) and retry later. |

The public health and readiness probes use their own small status envelope.
