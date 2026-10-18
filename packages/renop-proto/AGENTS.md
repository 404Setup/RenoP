# packages/renop-proto AGENTS.md

Browser Protocol Buffers bindings and TypeScript definitions for RenoP.

## Overview

`@renop/proto` contains compiled Protocol Buffers definitions and TypeScript type declarations for browser clients,
`renop-ts-sdk`, and the frontend SPA.

## Subpaths & Exports

| Export Subpath   | Target Files                                             | Primary Schemas                                                                                |
|------------------|----------------------------------------------------------|------------------------------------------------------------------------------------------------|
| `.`              | `js/index.js`, `js/index.d.ts`                           | Main control-plane API schemas (`LoginRequest`, `UserDto`, `RepositoryDto`, `SuperTeam`, etc.) |
| `./traffic`      | `js/traffic-index.js`, `js/traffic-index.d.ts`           | Traffic quota, rate limiting, and reset card payloads                                          |
| `./security`     | `js/security-index.js`, `js/security-index.d.ts`         | WebAuthn/FIDO security keys, MFA challenge/response, session proofs                            |
| `./oauth-server` | `js/oauth-server-index.js`, `js/oauth-server-index.d.ts` | OAuth2/OIDC client configurations, grants, and scopes                                          |
| `./updates`      | `js/updates-index.js`, `js/updates-index.d.ts`           | Server version manifests, update status, and signing signatures                                |
| `./i18n`         | `js/i18n.pb.js`, `js/i18n.pb.d.ts`                       | Binary localization resource bundles                                                           |

## Operational Rules & Invariants

- **Source of Truth:** Wire definitions live in `proto/api/v1/api.proto`.
- **Never Hand-Edit Generated Code:** All files in `packages/renop-proto/js/` are generated. Regenerate via
  `pnpm run proto`.
- **Binary Wire Protocol:** Control-plane endpoints use binary protobuf serialization (`application/x-protobuf`). No
  ProtoJSON fallback.

## Verification Commands

- Regenerate protobuf bindings from `.proto` source:
  ```pwsh
  pnpm --filter renop-html run proto
  ```
- Build UI consumers and verify type compatibility:
  ```pwsh
  pnpm run build:ui-consumers
  ```
