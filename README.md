<p align="center">
  <img src="assets/banner.svg" alt="RenoP" width="720">
</p>

# RenoP

A self-hosted package repository for Maven, Cargo, npm, Docker/OCI, and generic files, with a web management interface
embedded in one executable.

[Website](https://renop.pkg.one/) ·
[Documentation](https://renop.pkg.one/docs) ·
[Downloads](https://renop.pkg.one/download) ·
[Releases](https://github.com/404Setup/RenoP/releases)

## Features

- Local disk or S3-compatible storage; upstream mirrors with per-mirror proxy routing.
- SQLite, PostgreSQL, MySQL, and native ClickHouse databases.
- Password, Passkey, GitHub OAuth, and scoped API tokens.
- Package and global teams, publication reviews, ownership transfers, and quotas.
- GPG verification, audit logs, messages, download statistics, and online updates.
- System service management on Windows, Linux, macOS, and BSD, plus Caddy integration.

## Quick start

[Download a build](https://renop.pkg.one/download) for your platform and extract it to `renop` or `renop.exe`.
The download page supports ZIP conversion for raw Brotli packages.

Linux / macOS:

```bash
chmod +x ./renop
RENOP_DEFAULT_ADMIN_PASSWORD='replace-this-password' ./renop
```

Windows PowerShell:

```powershell
$env:RENOP_DEFAULT_ADMIN_PASSWORD = 'replace-this-password'
.\renop.exe
```

Open `http://localhost:3000` and sign in as `admin`. If the password variable is omitted, the initial password is
generated and printed once to the server log. Configuration is created on first start; manage repositories and
settings through the web interface.

The default listener is `0.0.0.0:3000`. Follow the
[production checklist](https://renop.pkg.one/docs/deployment/production-checklist) before exposing the instance.
See [Quickstart](https://renop.pkg.one/docs/getting-started/quickstart) for repository setup.

## Building from source

Use the [Illium Go](https://github.com/404Setup/go/releases) matching [go.mod](go.mod), PowerShell 7, Node.js
26+,
the pnpm version pinned in [package.json](package.json), `protoc`, and `protoc-gen-go`.

```powershell
pnpm install --frozen-lockfile
pwsh ./build.ps1 c nb
```

This generates protobuf bindings, builds the embedded frontend, and compiles an unpackaged binary for the current
platform. Use `pwsh ./build.ps1 c` for a raw Brotli release package or `pwsh ./build.ps1` for all targets.
See [CONTRIBUTING.md](CONTRIBUTING.md) for contribution rules and [SECURITY.md](SECURITY.md) for vulnerability
reporting.

## License

Source code and art assets are licensed under [MPL-2.0](LICENSE) ("Incompatible With Secondary Licenses"), except:

- [`proto/`](proto/), [`pkg/pb/`](pkg/pb/), [`pkg/sdk/`](pkg/sdk/), [`packages/renop-proto/`](packages/renop-proto/), [`packages/renop-ts-sdk/`](packages/renop-ts-sdk/): [Apache-2.0](pkg/sdk/LICENSE)
- [`pkg/base32/`](pkg/base32/LICENSE), [`pkg/hex/`](pkg/hex/LICENSE): BSD-3-Clause
- [`web/`](web/) code: [LGPL-3.0-only](web/LICENSE) (UI code moved into [`packages/renop-ui/`](packages/renop-ui/) is relicensed under [MPL-2.0](LICENSE))
- [`web/content/docs/`](web/content/docs/), [`web/assets/openapi.yaml`](web/assets/openapi.yaml): [CC-BY-SA-4.0](https://creativecommons.org/licenses/by-sa/4.0/)
