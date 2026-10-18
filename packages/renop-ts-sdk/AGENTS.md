# packages/renop-ts-sdk AGENTS.md

Universal TypeScript client SDK for the RenoP package repository server.

## Overview

`renop-ts-sdk` provides an isomorphic TypeScript client (`RenopClient`) for interacting with RenoP control-plane APIs.
It compiles to dual ESM (`dist/index.js`) and CommonJS (`dist/index.cjs`) outputs via Rolldown.

## Architecture & Subsystems

| Domain                | Source Files                                              | Key Responsibilities                                                                                       |
|-----------------------|-----------------------------------------------------------|------------------------------------------------------------------------------------------------------------|
| Core Client           | `src/client.ts`, `src/errors.ts`, `src/types.ts`          | `RenopClient`, HTTP request engine, authorization headers, protobuf payload serialization, `RenopAPIError` |
| Authentication        | `src/auth.ts`                                             | Session initialization, MFA/TOTP/FIDO credentials, approval polling, logout                                |
| Users & RBAC          | `src/users.ts`                                            | User provisioning, profile metadata, role assignments, user bans                                           |
| Tokens                | `src/tokens.ts`                                           | API token creation, IP policies, scope restrictions, revocation                                            |
| Repositories          | `src/repos.ts`                                            | Repository listings, package search, and version metadata                                                  |
| Storage & Quota       | `src/quota.ts`                                            | Publication quota checks, storage limit queries                                                            |
| Traffic & Rate Limits | `src/traffic.ts`                                          | Bandwidth monitoring, rate-limit statistics, reset card redemption                                         |
| Teams & Review        | `src/super-teams.ts`, `src/tickets.ts`, `src/messages.ts` | Super Teams resource binding, review workflow tickets, inbox messages                                      |
| System & Status       | `src/system.ts`                                           | Health checks, version information, server status                                                          |

## Operational Rules & Invariants

- **TypeScript Only:** All source code resides in `src/*.ts`.
- **Dual Bundle Delivery:** The package must build cleanly into both ESM (`dist/index.js`) and CJS (`dist/index.cjs`).
- **Binary Wire Transport:** Requests send and receive binary protobuf (`application/x-protobuf`) using `@renop/proto`.
- **Cancellation:** All asynchronous operations accept an optional `AbortSignal` parameter and pass it to underlying
  fetch calls.

## Verification Commands

- Build distribution bundles:
  ```pwsh
  pnpm --filter renop-ts-sdk run build
  ```
- Run unit test suite:
  ```pwsh
  pnpm --filter renop-ts-sdk test
  ```
