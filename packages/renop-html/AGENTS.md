# packages/renop-html AGENTS.md

Embedded Single-Page Application (SPA) for the RenoP package repository server.

## Overview

`packages/renop-html` contains the web management UI and package browser for RenoP.
It compiles via Rolldown into static assets embedded directly in the RenoP binary under
`internal/service/frontend/renop-html/`.

## Architecture & Subsystems

| Domain               | Paths                                                                                                                    | Key Responsibilities                                                                               |
|----------------------|--------------------------------------------------------------------------------------------------------------------------|----------------------------------------------------------------------------------------------------|
| Core & Shell         | `js/main.ts`, `js/shell.ts`, `js/bootstrap.ts`, `js/app-ui.ts`                                                           | SPA entry point, global navigation, header/sidebar shell, route dispatching                        |
| API & Auth           | `js/api.ts`, `js/auth.ts`, `js/sdk-client.ts`, `js/login-route.ts`                                                       | Binary protobuf transport, session management, CSRF/cookie handling, route access guards           |
| Package Browser      | `js/browser.ts`, `js/browser/`, `js/repositories.ts`                                                                     | Repository explorer, artifact inspection, package READMEs, version lists across package ecosystems |
| Repository Plugins   | `js/repository-formats.ts`, `js/repository-engines/` ([guide](js/repository-engines/AGENTS.md)), `js/browser/engines.ts` | Modular format plugins, capability matrices, `disabledTags`, snippets, drafts, and UI hooks        |
| Repository Admin UI  | `js/repositories.ts`, `js/repositories/` ([guide](js/repositories/AGENTS.md))                                            | Capability-driven repository settings cards, mirrors, migrations, S3/Git backend sections          |
| Ecosystem Presenters | `js/browser/maven/`, `js/browser/cargo/`, `js/browser/docker/`, `js/browser/native/`, `js/browser/protocol-ui.ts`        | Ecosystem-specific artifact tables, install snippets, mirror badges, coordinate dialogs            |
| Settings & Admin     | `js/settings/`, `js/settings.ts`, `js/storage.ts`, `js/database.ts`, `js/oauth-server.ts`                                | Instance configuration, storage/database status, OAuth client admin, API token IP policies         |
| Account & Security   | `js/profile/`, `js/account-security.ts`, `js/mfa-login.ts`, `js/fido-utils.ts`, `js/login-security.ts`                   | Password change, TOTP/WebAuthn enrollment, session invalidation, account retirement                |
| Users & Teams        | `js/users/`, `js/users.ts`, `js/super-teams.ts`, `js/permission-editor.ts`                                               | User provisioning, ban/unban workflows, Super Team resource binding, RBAC matrix                   |
| Tickets & Workflow   | `js/tickets/`, `js/tickets.ts`, `js/messages.ts`, `js/audit.ts`                                                          | Issue ticketing, review workflows, notification feed, mutation audit logs                          |
| Quotas & Traffic     | `js/traffic-*.ts`, `js/publication-quota.ts`, `js/resource-locks.ts`                                                     | Bandwidth limits, reset cards, publication quota allocation, concurrency locks                     |

## Operational Rules & Invariants

- **TypeScript Only:** All source files must be TypeScript (`.ts`). New JavaScript (`.js`) code is prohibited.
- **Binary Protobuf:** Control-plane communication uses binary Protocol Buffers (`@renop/proto`,
  `application/x-protobuf`). No ProtoJSON fallback.
- **Generated Bundle Boundary:** Build outputs go to `internal/service/frontend/renop-html/`. Never hand-edit files in
  that output directory.
- **Localization Parity:** Strings must resolve through `@renop/i18n` with identical key and placeholder coverage across
  all 10 locales.
- **Accessibility & Focus:** Interactive dialogs, drawers, and menus must trap focus and restore focus on dismiss using
  `@renop/ui/modal` and `@renop/ui/disclosure`.

## Verification Commands

- TypeScript typecheck:
  ```pwsh
  pnpm --filter renop-html exec tsc --noEmit
  ```
- Frontend test suite:
  ```pwsh
  pnpm run test:frontend
  ```
- Build distribution bundle:
  ```pwsh
  pnpm --filter renop-html run build
  ```
- Localization catalog check:
  ```pwsh
  pnpm run check:i18n
  ```
