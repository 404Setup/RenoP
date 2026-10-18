# pkg/sdk AGENTS.md

Official Go client SDK for the RenoP package repository server.

## Overview

`pkg/sdk` provides a type-safe Go client (`rpsdk.Client`) for RenoP control-plane and management APIs.
It communicates with RenoP using binary Protocol Buffers (`application/x-protobuf`) over HTTP.

## Architecture & Subsystems

| Domain            | Files                    | Key Types / Responsibilities                                                                          |
|-------------------|--------------------------|-------------------------------------------------------------------------------------------------------|
| Client Core       | `client.go`, `errors.go` | `Client`, `NewClient`, `NewClientWithHTTP`, `APIError`, HTTP request pipeline, auth header management |
| Authentication    | `auth.go`                | `LoginSession`, login initiation, MFA/TOTP/FIDO verification, email approval, logout                  |
| User Management   | `users.go`               | User creation, role changes, profile details, user bans, permissions                                  |
| Tokens & Keys     | `tokens.go`              | API token creation, scopes, rotation, and revocation                                                  |
| Storage & Quota   | `quota.go`               | Storage quotas, publication limits, usage queries                                                     |
| Repositories      | `repos.go`               | Repository inspection, package search, and format metadata                                            |
| Statistics        | `statistics.go`          | Download statistics, package metrics, telemetry queries                                               |
| System & Updates  | `system.go`              | Instance health check, server version, update status                                                  |
| Traffic Limits    | `traffic.go`             | Traffic limits, rate-limit statistics, reset cards                                                    |
| Messages & Review | `messages.go`            | Notification inbox, workflow review decisions                                                         |

## Operational Rules & Invariants

- **Protobuf Transport:** All control-plane endpoints transmit binary protobuf (`Accept: application/x-protobuf`,
  `Content-Type: application/x-protobuf`). Do not use JSON unless communicating with third-party package ecosystem
  endpoints.
- **Context Propagation:** Every public SDK method must take `context.Context` as its first parameter and honor context
  cancellation and deadlines.
- **Error Handling:** HTTP non-2xx responses must be converted to `APIError` containing HTTP status code and server
  error code from `X-Renop-Error-Code` header when available.
- **No Hand-Editing Protobuf Definitions:** Wire models are defined in `proto/api/v1/api.proto` and generated into
  `github.com/404Setup/RenoP/pkg/pb`. Never manually edit generated `.pb.go` files.

## Verification Commands

- Run all SDK unit tests:
  ```pwsh
  go test -count=1 -p 1 ./pkg/sdk/...
  ```
