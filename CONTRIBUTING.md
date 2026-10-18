# Contributing to RenoP

Thank you for your interest in contributing to RenoP. This document outlines the process and requirements for submitting
issues and pull requests.

## License

Contributions are licensed under the terms of the component they modify (see [README.md](README.md#license)):
[MPL-2.0](LICENSE) ("Incompatible With Secondary Licenses") by default, [Apache-2.0](pkg/sdk/LICENSE) for SDK and
protobuf packages, [LGPL-3.0-only](web/LICENSE) for `web/` code, and
[CC-BY-SA-4.0](https://creativecommons.org/licenses/by-sa/4.0/) for documentation and `openapi.yaml`. UI code contributed
to `web/` may be moved into [`packages/renop-ui/`](packages/renop-ui/) and relicensed under [MPL-2.0](LICENSE).

## AI Usage Policy

We enforce strict rules around AI-generated contributions to keep review queues usable and maintain codebase
reliability:

- **Strictly no fully AI-generated pull requests or PR descriptions.** Pull requests or PR descriptions produced
  entirely by LLMs or automated coding agents without direct human authorship will be closed immediately. Write your own
  PR title and description in plain, concrete engineering terms: state what broke or what is being added, why, and how
  you verified it.
- **Code generated with AI assistance must be reviewed and practically tested by a human.** If you use AI tools while
  drafting code, you must personally inspect every line of the diff, run the affected test suites and builds, and test
  the behavior in a running RenoP instance before submitting. Do not submit code you have not executed or cannot explain
  line by line.

## Prerequisites

Building and testing RenoP from source requires:

- [Illium Go](https://github.com/404Setup/go/releases) matching the version in [`go.mod`](go.mod)
- PowerShell 7 (`pwsh`)
- Node.js 26 or newer
- `pnpm` matching the `packageManager` pin in [`package.json`](package.json)
- `protoc` and `protoc-gen-go` on your `PATH`

Install dependencies:

```powershell
pnpm install --frozen-lockfile
```

Build an unpackaged binary for your host platform:

```powershell
pwsh ./build.ps1 c nb
```

## Engineering Requirements

- **TypeScript for Frontend and Website:** All new code for the embedded SPA (`packages/renop-html/`) and the official
  website (`web/`) must be written in TypeScript (`.ts`). New JavaScript (`.js`) code is strictly prohibited.
- **License headers:** New source files must include the header for their component (`MPL-2.0` by default, `Apache-2.0`
  for SDK and protobuf packages, `LGPL-3.0-only` for `web/`). When third-party dependencies change, run
  `go run ./cmd/renop-actions -step licenses`.
- **Control-plane APIs:** New or modified internal and control-plane endpoints must use binary Protocol Buffers
  (`application/x-protobuf`) defined in [`proto/api/v1/api.proto`](proto/api/v1/api.proto), with Go bindings in
  `pkg/pb/` and browser bindings in `packages/renop-proto/`. Do not introduce ad-hoc JSON control endpoints unless
  mandated by an external package ecosystem protocol.
- **Database portability:** Persistence changes must work across SQLite, PostgreSQL (`pgx`), MySQL, and native
  ClickHouse. Production `DELETE` statements require a statically provable `WHERE` clause.
- **Localization:** User-facing strings, stable API error codes, and audit actions must be updated across all 10
  supported locales (`de-DE`, `en-US`, `es-ES`, `fr-FR`, `ja-JP`, `ko-KR`, `pt-PT`, `ru-RU`, `zh-Hans`, `zh-Hant`) with
  matching interpolation tokens. Validate with `pnpm run check:i18n`.
- **Generated files:** Never hand-edit generated protobuf code (`pkg/pb/*.pb.go`, `packages/renop-proto/js/*`), locale
  catalogs, or frontend bundles. Edit the source schemas or locale files and regenerate outputs.

## Verification

Run the checks covering your changes before opening a pull request:

```powershell
# Focused Go package tests (run serially with -p 1 on Windows)
go test -count=1 -p 1 ./internal/service/<package>
go vet ./...

# Frontend and website tests
pnpm run test:frontend
pnpm run test:web

# Localization and UI consumer builds
pnpm run check:i18n
pnpm run build:ui-consumers

# Whitespace and patch hygiene
git diff --check
```

## Pull Request Checklist

1. Keep each pull request focused on a single logical change. Avoid bundling unrelated formatting or speculative
   refactors.
2. Use concise English commit messages (for example, `fix: reject unverified OAuth email aliases during binding`).
3. Describe the problem, root cause, affected layers, and exact verification commands/manual tests you ran in the PR
   body.
4. Ensure all CI checks pass and respond to review feedback with tested updates.
