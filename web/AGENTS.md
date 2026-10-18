# web AGENTS.md

Official documentation and download website for RenoP.

## Overview

`web` contains the source code for RenoP's multilingual documentation and release download portal.
Static pages are compiled using `web/build.mjs` with Rolldown and LightningCSS into distribution assets.

## Architecture & Subsystems

| Domain               | Paths                                                            | Key Responsibilities                                                                                                 |
|----------------------|------------------------------------------------------------------|----------------------------------------------------------------------------------------------------------------------|
| Site Generator       | `build.mjs`, `rolldown.config.mjs`, `preview.mjs`                | Markdown parsing via `marked`, template rendering, CSS bundling, asset compression                                   |
| Documentation Trees  | `docs/<locale>/`                                                 | Localized documentation covering setup, architecture, databases, storage, and ecosystem guides across all 10 locales |
| Downloads & Matrix   | `js/pages/download.ts`, `js/lib/official.ts`                     | Target platform matrix (OS/Arch/Go runtime), browser architecture detection, release metadata                        |
| Trust & Verification | `js/lib/update-source.ts`, `js/lib/update-trust.ts`, `js/workers/update-package-worker.ts` | Embedded APK v2 executable signature verification, certificate validity/pinning, digest validation               |
| Client Workers       | `js/workers/`                                                    | Brotli decompression to ZIP archive, multi-threaded package processing                                               |
| Interactive UI       | `js/pages/`, `js/shell.ts`, `js/main.ts`                         | Search index, clipboard code snippets, dark/light theme switching, responsive navigation                             |

## Operational Rules & Invariants

- **TypeScript Only:** All website script sources must be TypeScript (`web/js/**/*.ts`).
- **Signature & Trust Integrity:** Official update sources reject non-canonical URLs, unsigned artifacts, and digest
  mismatches. Never bypass root key checks.
- **Documentation Parity:** Headings, code fences, and links must remain synchronized across all 10 supported locale
  directories.
- **Worker Concurrency:** Web workers for download decompression and verification must stay within memory bounds and
  throttle worker count.

## Verification Commands

- TypeScript typecheck:
  ```pwsh
  pnpm --filter renop-web exec tsc --noEmit
  ```
- Run website test suite:
  ```pwsh
  pnpm run test:web
  ```
- Build full static website:
  ```pwsh
  pnpm --filter renop-web run build
  ```
