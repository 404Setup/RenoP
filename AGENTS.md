# AGENTS.md

RenoP is a Go package repository server with an embedded SPA (`packages/renop-html/`) and a static website (`web/`).
This guide defines operational contracts, subsystem ownership, and verification rules for development agents.

## Subproject Guides

Detailed architectures, rules, and verification steps for subprojects are defined in their dedicated guides:

| Subproject           | Path                                                                                                         | Description                                                                 |
|----------------------|--------------------------------------------------------------------------------------------------------------|-----------------------------------------------------------------------------|
| Go SDK               | [`pkg/sdk/AGENTS.md`](pkg/sdk/AGENTS.md)                                                                     | Official Go client SDK (`rpsdk.Client`)                                     |
| Embedded Frontend    | [`packages/renop-html/AGENTS.md`](packages/renop-html/AGENTS.md)                                             | Embedded SPA (Rolldown bundle into `internal/service/frontend/renop-html/`) |
| Shared UI            | [`packages/renop-ui/AGENTS.md`](packages/renop-ui/AGENTS.md)                                                 | Shared TypeScript UI primitives & stylesheets                               |
| Internationalization | [`packages/renop-i18n/AGENTS.md`](packages/renop-i18n/AGENTS.md)                                             | 10-locale runtime & translation catalogs                                    |
| Protocol Buffers     | [`packages/renop-proto/AGENTS.md`](packages/renop-proto/AGENTS.md)                                           | Browser protobuf bindings & generated types                                 |
| TypeScript SDK       | [`packages/renop-ts-sdk/AGENTS.md`](packages/renop-ts-sdk/AGENTS.md)                                         | Isomorphic TypeScript client SDK                                            |
| Official Website     | [`web/AGENTS.md`](web/AGENTS.md)                                                                             | Documentation & download website                                            |
| Engine Config        | [`internal/config/AGENTS.md`](internal/config/AGENTS.md)                                                     | `RepositoryEngine` capability registry & config defaults                    |
| Storage Protocols    | [`internal/service/storage/AGENTS.md`](internal/service/storage/AGENTS.md)                                   | Modular `storage.Protocol` plugins, base composers & hooks                  |
| API Protocol Adapter | [`internal/api/AGENTS.md`](internal/api/AGENTS.md)                                                           | `ProtocolAPIHandler` routing, search, details & read guards                 |
| Frontend Plugins     | [`packages/renop-html/js/repository-engines/AGENTS.md`](packages/renop-html/js/repository-engines/AGENTS.md) | Inheritance-based format plugins, `disabledTags` & UI hooks                 |
| Repository Admin UI  | [`packages/renop-html/js/repositories/AGENTS.md`](packages/renop-html/js/repositories/AGENTS.md)             | Capability-driven repository settings panels & controls                     |

## Working Contract

- **Scope & Preservation:** Follow the active scope. Preserve existing edits, local data, and secrets; never reset or
  clean untracked workspace state.
- **TypeScript Requirement:** All new frontend (`packages/renop-html/`), shared UI (`packages/renop-ui/`), and website
  (`web/`) code must be TypeScript (`.ts`). New JavaScript (`.js`) source code is prohibited.
- **Trace Full Stack:** Trace entry point -> authorization -> service -> persistence -> response/UI before editing;
  inspect all callers of modified helpers.
- **Binary Protobuf APIs:** Control-plane APIs use binary protobuf (`proto/api/v1/api.proto`, `pkg/pb/`,
  `internal/httpx/protohttp/`) unless external package ecosystem protocols mandate another format. No ProtoJSON
  fallback.
- **Source of Truth:** Modify source schemas, catalogs, or templates, then regenerate outputs; never hand-edit generated
  bindings (`pkg/pb/*.pb.go`, `packages/renop-proto/js/*`), bundles, or catalog outputs.
- **Plugin-Driven Protocols:** Register, inherit, and tag repository capabilities via plugin registries
  (`internal/config/repository_engine.go`,
  `internal/service/storage/protocol.go`, `internal/api/protocols.go`, `packages/renop-html/js/repository-engines/`)
  rather than adding hardcoded format switches across backend handlers or UI panels.
- **Language & Parity:** Engineering prose and commit messages are English. User-facing content uses its respective
  locale; maintain key/placeholder parity across all 10 supported locales.

## Backend Subsystem Ownership

Service paths below are relative to `internal/service/`; other paths are repository-relative.

| Area                                        | Starting point / Owner                                                                                                                                                                                                                                              |
|---------------------------------------------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| Startup, config, shared state, demo         | `server.go` (minimal entrypoint), `internal/app/`, `internal/config/` (`repository_engine.go`), `internal/configstore/`, `internal/core/`, `internal/demo/` (`-tags demo`)                                                                                          |
| HTTP, middleware, admission                 | `internal/api/` (`protocols.go`), `internal/httpx/`, `internal/httpx/protohttp/`, `internal/middleware/`, service `routes.go`, `internal/utils/ratelimit/`                                                                                                          |
| Database, migrations, caches                | `pkg/db/`, `internal/database/`, `internal/database/drivercheck/`, `pkg/cache/`, `pkg/cache/ttl/`, `pkg/cache/filecache/`                                                                                                                                           |
| Login, MFA, OAuth, profiles, lifecycle      | `auth/`, `internal/database/account*.go`, `internal/database/oauth_sessions.go`, `internal/config/oauth.go`                                                                                                                                                         |
| OAuth authorization server, consent, grants | `oauthserver/`, `internal/config/oauth_server.go`, `internal/database/oauth_server.go`, `settings/oauth_server.go`                                                                                                                                                  |
| Network security, mutation origins, bans    | `internal/security/`, `auth/login_security.go`, `auth/request_origin.go`, `token/routes.go`, `internal/database/account*_ban.go`                                                                                                                                    |
| CAPTCHA, legal documents                    | `internal/config/captcha.go`, `captcha/`, `settings/captcha.go`; `internal/config/legal.go`, `legal/`, `settings/legal.go`                                                                                                                                          |
| Cargo, Maven, Docker, npm                   | `cargo/`, `maven/`, `docker/`, `npm/`; docs in `cargo/docs/`, `maven/javadocs/`                                                                                                                                                                                     |
| Conan, Conda, APK, apt, rpm/yum             | `conan/`, `nativepkg/`, `internal/api/native.go`, `internal/database/native*.go`, `nativesign/`                                                                                                                                                                     |
| Git mirrors and review                      | `storage/engine_git.go`, `storage/git_upstream.go`, `internal/config/repository.go`, `internal/api/git_repo.go`, `internal/database/git_repo_review.go`                                                                                                             |
| Storage, deduplication, indexes             | `storage/` (`protocol.go`, `engines.go`, `engine_*.go`), `storage/packagestore/`, `internal/storage/artifactstore/`, `internal/storage/artifactpolicy/`, `internal/storage/repositorycapacity/`, `internal/storage/index/`, `gpg/`; `storage/native_publication.go` |
| Concurrency gates, resource locks           | `internal/storage/repositorygate/`, `internal/database/resource_lock.go`, protocol handlers                                                                                                                                                                         |
| Teams, tickets, review, notifications       | `superteam/`, `ticket/`, `ticket/notify/`, `internal/database/super_team_resources.go`, `internal/database/ticket*.go`, `internal/database/review*.go`                                                                                                              |
| Quotas, traffic, audit, migration           | `publicationquota/`, `traffic/` (`benefits.go`), `statistics/`, `audit/`, `message/`, `tasks/`, `reposilite/`                                                                                                                                                       |
| Email delivery, IP lookup                   | `internal/mail/`, `mailqueue/`, `settings/mail.go`; `ipquery/`, `internal/database/ip_query.go`                                                                                                                                                                     |
| Networking, updates, containers, shared pkg | `internal/securenet/`, `proxy/`, `proxy/outbound/`, `updater/`, `pkg/apksign/`, `cmd/renop-sign/`, `pkg/containerenv/`, `pkg/daemon/`, `pkg/fsutil/`, `pkg/inflight/`, `pkg/sysmem/`, `internal/caddy/`                                                               |
| Automation, build, release                  | `build.ps1`, `cmd/renop-actions/`, `pkg/automation/`, `scripts/`, `.github/workflows/`, `.github/scripts/`                                                                                                                                                          |

## Core Invariants

- **Databases:** Must support SQLite, MySQL, PostgreSQL (`pgx`), and native ClickHouse (`clickhouse.Open`). All
  production `DELETE` statements require an explicit `WHERE` clause.
- **Config Store:** Private `renop-settings.db` holds encryption/signing keys and startup settings. Settings are
  committed before publishing immutable snapshots. Demo mode is excluded from default/release builds and compiled only
  with `-tags demo` (for example `./build.ps1 demo` or `./build.ps1 c nb demo`); at runtime it is strictly read-only
  except `--demo-temp`.
- **Authentication & RBAC:** Immutable user IDs, live permissions, and cookie sessions for browser mutations. Profile
  privacy, bans, retirement, and session cache invalidation must be maintained.
- **Storage Commits:** Bounded staging and atomic commits (Disk/S3). Remote I/O remains outside transaction locks. A
  path cannot be both a file and a directory.
- **Localization:** 10 supported locales (`de-DE`, `en-US`, `es-ES`, `fr-FR`, `ja-JP`, `ko-KR`, `pt-PT`, `ru-RU`,
  `zh-Hans`, `zh-Hant`) must maintain key/placeholder parity. Validate with `pnpm run check:i18n`.

## Verification Commands

| Layer                      | Command                                                                                                                                |
|----------------------------|----------------------------------------------------------------------------------------------------------------------------------------|
| Local Go behavior          | `go test -count=1 -p 1 ./internal/service/<package>`                                                                                   |
| Go backend & vet           | `go test -count=1 -p 1 ./...`, `go vet ./...`                                                                                          |
| Frontend tests             | `pnpm run test:frontend`                                                                                                               |
| Website tests              | `pnpm run test:web`                                                                                                                    |
| TypeScript compile check   | `pnpm --filter renop-web exec tsc --noEmit`, `pnpm --filter renop-html exec tsc --noEmit`, `pnpm --filter @renop/ui exec tsc --noEmit` |
| UI consumers build         | `pnpm run build:ui-consumers`                                                                                                          |
| Localization check         | `pnpm run check:i18n`                                                                                                                  |
| Host application build     | `pwsh ./build.ps1 c nb`                                                                                                                |
| Whitespace & patch hygiene | `git diff --check`                                                                                                                     |
