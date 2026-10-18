---
title: GPG Cryptography API
order: 11
category: API Reference
description: User OpenPGP public key management and signature validation endpoints
---

# GPG Cryptography API

These profile routes require a browser cookie session; Basic credentials and API tokens are not accepted.
Requests and successful responses use binary protobuf (`application/x-protobuf`), not JSON. Encode messages from
`proto/api/v1/api.proto`; the schema example below describes fields, not a text request body. Control bodies are
limited to 1 MiB. Key and publication-history reads set `Cache-Control: no-store`.

## Endpoints

| Method and path                             | Success          | Message or effect                         |
|:--------------------------------------------|:-----------------|:------------------------------------------|
| `GET /api/auth/profile/gpg`                 | `200 OK`         | `GpgKeyList`                              |
| `POST /api/auth/profile/gpg`                | `201 Created`    | `GpgKeyReferenceRequest` → `GpgKeyDto`    |
| `DELETE /api/auth/profile/gpg/:fingerprint` | `204 No Content` | Remove the current user's key association |
| `GET /api/auth/profile/gpg/releases`        | `200 OK`         | `GpgReleaseList`                          |

## List registered keys

`GpgKeyList.keys` contains `GpgKeyDto` records with `fingerprint`, `key_id`, `primary_identity`, `key_created_at`,
`key_expires_at`, `added_at`, and `refreshed_at`. Times are Unix milliseconds; an absent expiration is zero.
A missing `username` query reads the current account. Reading another account requires live manager authority;
an ordinary account receives `403 Forbidden` and cannot browse another user's keys or publication history.

## Register a public key reference

Supply a key ID or full fingerprint, not an armored key upload. RenoP resolves the public key through its configured
HTTPS key servers or verified cache. Private keys never enter RenoP. Prefer a full fingerprint to avoid ambiguous IDs.

```protobuf
message GpgKeyReferenceRequest {
  string key_id = 1;
}
```

Serialize that message to a binary file before sending it:

```bash
curl --cookie 'renop_session=REDACTED' \
  -H 'Content-Type: application/x-protobuf' \
  --data-binary @gpg-key-reference.pb \
  https://packages.example.com/api/auth/profile/gpg
```

Success returns `201 Created` with `GpgKeyDto` and records an audit event. Invalid references or malformed messages
return `400`; the ten-key account limit returns `409`; ambiguous or unresolved references return `422`.
Oversized bodies return `413`. Infrastructure failures are not reported as successful registration.

## Remove a key association

Use the full fingerprint in `DELETE /api/auth/profile/gpg/:fingerprint`. This changes only the authenticated
account's association and records an audit event; it does not accept a target username for deleting another account's
key.
The mutation requires a fresh security proof when MFA is enabled, or a sufficiently recent primary authentication
when MFA is disabled. See [login and token security](./login-security.md) for the browser-bound proof flow.

## Publication history

`GpgReleaseList` contains `releases`, `total`, `limit`, and `offset`. `limit` defaults to 20 and is clamped to 1–100;
`offset` defaults to zero and cannot be negative. The optional `username` query has the same manager-only rule as key
reads.
History includes `queued`, `validating`, `success`, and `failed` records, not just currently quarantined uploads.
Each record carries repository/path, status and failure reason, signature flags, and Unix-millisecond timestamps.
Pending artifacts remain invisible until the existing publication and signature checks succeed.
