---
title: API overview
order: 1
category: API Reference
description: Routes, credentials, binary protobuf and response handling
---

# RenoP HTTP API

RenoP exposes management, package-client and OAuth authorization APIs. The default local address is
`http://localhost:3000`.

Start with [client integration](./client-integration.md) to select credentials and encoding. Use
the [API reference](/api) to find an endpoint, or download the [OpenAPI specification](/assets/openapi.yaml).

## API Route Structure

| Route Prefix                    | Purpose                                                              |
|:--------------------------------|:---------------------------------------------------------------------|
| `/api/*`                        | Management APIs (authentication, tokens, settings, status, messages) |
| `/{repo}/*`                     | Maven/files storage or format-specific package protocol              |
| `/{npm-repo}/*`                 | npm packuments, tarballs, publication, dist-tags, and search         |
| `/index/*` or `/{repo}/index/*` | Cargo Sparse Index endpoints                                         |
| `/v2/*`                         | Docker & OCI Distribution Spec v2 endpoints                          |
| `/javadoc/*`                    | Javadoc online HTML viewer                                           |
| `/cargodoc/*`                   | Cargodoc online HTML viewer                                          |

## Wire Formats & Protobuf

### Documentation convention

Every endpoint reference states its HTTP method and path, credential type, permission/scope, bounded request and
response message, success/error statuses, and effects on durable state. Code fences carry a language: use `http Request`
and `http Response` for headers, `protobuf` for schemas, `json Decoded protobuf` for human-readable message fields,
and `bash` for executable client commands. A decoded JSON example never changes the declared wire format. Do not
paste session cookies or real secrets into examples. Package ecosystem exceptions explicitly name their own format.

Security policies and their protobuf messages are indexed in [Login and token security](./login-security.md).

Schema-backed management APIs use binary protobuf. Send `Content-Type: application/x-protobuf`; requests also accept
`application/protobuf` and `application/octet-stream`, and a missing Content-Type defaults to protobuf. JSON request
bodies are rejected with endpoint-specific `400` or `415` errors. Responses always use `application/x-protobuf`;
`Accept` does not enable JSON.
Use message definitions from `proto/api/v1/api.proto` for the deployed release.

Control requests remain bounded to 1 MiB, with smaller endpoint limits retained. JSON examples accompanying protobuf
messages show decoded fields, not a JSON wire format. JSON-only endpoints, native registry protocols, raw upload parts,
health text, and endpoint-specific errors retain their declared representations.

Management admission checks the body before a handler can buffer it, including requests without `Content-Length`;
oversized requests return `413`. Legal document settings retain their larger document budgets. Avatar, updater,
MMDB and raw upload-part endpoints apply their own upload limits. Docker blob uploads stream into staging files,
and failed reads or writes discard the incomplete upload instead of reporting success.

## Authentication Transports

- **Browser cookie**: `renop_session=<session_id>`; the HttpOnly session secret is not accepted in headers or URLs.
- **Bearer API token**: `Authorization: Bearer <token>`; endpoint scopes are intersected with account permissions.
- **Basic Auth for package protocols**: `Authorization: Basic <base64(user:api_token)>`.

Basic credentials cannot call management APIs. Query-string credentials and `Authorization: Session` are rejected.

## HTTP Status Codes

| Code                      | Meaning      | Description                                       |
|:--------------------------|:-------------|:--------------------------------------------------|
| `200 OK`                  | Success      | Request succeeded with response body              |
| `201 Created`             | Created      | Resource or upload task successfully initialized  |
| `204 No Content`          | Success      | Request succeeded with no response body           |
| `400 Bad Request`         | Bad Request  | Invalid parameters or body format                 |
| `401 Unauthorized`        | Unauthorized | Missing or invalid authentication credentials     |
| `403 Forbidden`           | Forbidden    | Insufficient permissions or IP temporarily banned |
| `404 Not Found`           | Not Found    | Resource not found                                |
| `409 Conflict`            | Conflict     | Artifact already exists and cannot be overwritten |
| `429 Too Many Requests`   | Rate Limited | Request rate exceeds configured limits            |
| `503 Service Unavailable` | Overloaded   | Maximum active concurrent requests reached        |

## API Reference Index

### Getting started

- [HTTP API Integration](./client-integration.md)

### Identity and security

- [Authentication API](./authentication.md)
- [API Tokens & Users](./tokens.md)
- [Login and Token Security](./login-security.md)
- [OAuth authorization server](./oauth-server.md)

### Package protocols

- [Storage & Upload API](./storage.md)
- [Maven Registry API](./maven.md)
- [Cargo Registry API](./cargo.md)
- [npm Registry API](./npm.md)
- [Docker / OCI Registry v2 API](./docker.md)
- [GPG Cryptography API](./gpg.md)

### Server operations

- [Settings API](./settings.md)
- [Status & Telemetry API](./status.md)
- [In-Place Updater API](./updater.md)
- [Global and activity logs](./logs.md)
- [Download Statistics API](./statistics.md)
- [Rate Limiting & Defense](./rate-limit.md)

### Teams, messages and quotas

- [Global Teams](./global-teams.md)
- [Ticket API](./tickets.md)
- [Message Center API](./messages.md)
- [Traffic Pools and Reset Cards](./traffic.md)
- [Publication Quotas](./publication-quotas.md)
