---
title: Installation & Build
order: 2
category: Getting Started
description: Downloading binaries, microarchitecture selection, and building from source
---

# Installation & Build

## Download Prebuilt Binaries

You can download prebuilt raw Brotli packages directly from the web [Download Center](/download) or from official
distribution channels:

- **Stable Channel**: Recommended for production environments.
  `https://mvnc.pkg.one/update/renop/stable/`
- **Nightly Channel**: Daily builds containing the latest features and fixes.
  `https://mvnc.pkg.one/update/renop/nightly/`

## x86-64 Microarchitecture Tiers

RenoP offers tiered x86-64 builds targeting specific CPU instruction sets:

| Tier                          | Instruction Set Support             | Recommended Scenarios                                                                    |
|:------------------------------|:------------------------------------|:-----------------------------------------------------------------------------------------|
| **x86-64-v1**                 | Baseline 64-bit x86                 | Compatible with all 64-bit x86 CPUs; ideal for legacy servers or generic VMs             |
| **x86-64-v2**                 | SSE3, SSSE3, SSE4.1, SSE4.2, POPCNT | Mainstream Intel and AMD CPUs released since 2008                                        |
| **x86-64-v3** *(Recommended)* | AVX, AVX2, BMI1, BMI2, FMA3         | Intel Haswell (2013+), AMD Zen 2 (2019+), and newer CPUs; **recommended for production** |
| **x86-64-v4**                 | AVX-512 foundation and extensions   | High-performance servers with AVX-512 support (Intel Skylake-X/Ice Lake, AMD Zen 4)      |
| **ARM64**                     | NEON, Crypto                        | Apple Silicon (M series), AWS Graviton, and 64-bit ARM Linux servers                     |

## Verification & Execution

For first installation, prefer the Download Center, which verifies signatures and fresh key status before saving.
The commands below only check integrity; do not execute an unverified direct download. Use a verified download
or build from trusted source instead.

Every target in the channel `info.json` includes a SHA-256 digest. Verify the downloaded `.br` package before
decompression:

```bash
# Linux
sha256sum -c SHA256SUMS --ignore-missing

# Windows (PowerShell)
Get-FileHash -Algorithm SHA256 .\renop-windows-amd64v3.br
```

Decompress the raw Brotli stream into `renop` or `renop.exe`, then run it directly. The Download Center can also
convert a new `.br` package to the legacy ZIP layout entirely in the browser.

- **Linux / macOS**: `./renop`
- **Windows**: `.\renop.exe`

The service listens on `0.0.0.0:3000` by default. See [Quickstart](./quickstart.md) for initial admin password setup.

## Registering as a System Service

RenoP includes cross-platform service management capabilities:

```bash
# Install and register as an auto-starting system service
./renop --install

# Stop and remove the system service
./renop --uninstall
```

Supported service managers include Windows SCM, Linux systemd/OpenRC, macOS LaunchDaemons, and BSD rc.d.
See [System Service Management](../deployment/daemon.md) for details.

## Building from Source

To compile RenoP from source, ensure you have the following prerequisites:

- **Go Compiler**: Must use the custom [404Setup/go](https://github.com/404Setup/go/releases) fork.
- **Frontend Toolchain**: Node.js 26+ and the pnpm version pinned in `package.json`.
- **Scripting Environment**: PowerShell 7 (`pwsh`).
- **Protobuf**: `protoc` and `protoc-gen-go`.

### Build Commands

```powershell
# 1. Point GOROOT to 404Setup/go
$env:GOROOT = "D:\tools\go"
$env:PATH = "$env:GOROOT\bin;$env:PATH"

# 2. Install workspace dependencies
pnpm install --frozen-lockfile

# 3. Generate shared inputs and compile
pwsh ./build.ps1 c nb    # Current OS only, unzipped binary output
pwsh ./build.ps1 c       # Current OS packaged as a raw Brotli stream
pwsh ./build.ps1 s       # Mainstream platforms (Linux/Windows amd64/amd64v4/arm64)
pwsh ./build.ps1         # Full cross-compilation matrix
```

The build script generates protobuf bindings and frontend assets before compilation; a separate frontend build is
not needed for the commands above. Compilation and compression use independent bounded worker pools.

Online updates accept only official sources and require an intact, trusted official signature. Offline installation
warns about missing, invalid, unknown or revoked signatures and requires explicit confirmation before proceeding.
SHA-256 alone verifies integrity, not publisher identity. The Download Center verifies signed `.br` and ZIP
downloads against build-pinned Ed25519 keys, the selected OS/architecture and both package/executable hashes
before saving a file. Missing or invalid signatures are rejected, including unsigned historical ZIPs.
Online updates and website downloads also require fresh, independently signed key status; observed revocations
cannot be removed by replaying older status. Keep the signature sidecar with an offline package; the server
checks it again before installation. Browser verification requires Web Crypto Ed25519, Web Locks and local storage.
