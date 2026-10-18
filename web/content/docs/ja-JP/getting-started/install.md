---
title: インストールとビルド
order: 2
category: はじめに
description: Brotli パッケージ、CPU ティア、検証、ソースビルド
---

# インストールとビルド

## ビルド済みバイナリ

[ダウンロードセンター](/download)または公式チャネルから Brotli パッケージを取得します。

- **Stable**: 本番環境推奨 — `https://mvnc.pkg.one/update/renop/stable/`
- **Nightly**: 最新変更を含む日次ビルド — `https://mvnc.pkg.one/update/renop/nightly/`

新形式は RFC 7932 の `.br` ストリームです。ダウンロードセンターはブラウザー内で従来の ZIP に変換できます。

## x86-64 tier

| Tier                   | Instruction                     | 推奨用途                             |
|:-----------------------|:--------------------------------|:-------------------------------------|
| **x86-64-v1**          | baseline x86-64                 | 旧サーバーと汎用 VM                  |
| **x86-64-v2**          | SSE3, SSSE3, SSE4.1/4.2, POPCNT | 2008 年以降の一般 Intel/AMD          |
| **x86-64-v3** *(推奨)* | AVX, AVX2, BMI1/2, FMA3         | Intel Haswell、AMD Zen 2 以降        |
| **x86-64-v4**          | AVX-512 foundation              | AVX-512 を確認済みの高性能サーバー   |
| **ARM64**              | NEON, Crypto                    | Apple Silicon、Graviton、ARM64 Linux |

CPU が実際に対応するティアを選びます。v3/v4 バイナリは古い CPU へ動的にフォールバックしません。

## 検証と実行

初回導入には、保存前に署名と有効期限内の鍵状態を検証するダウンロードセンターをお勧めします。
以下のコマンドが確認するのは内容の整合性だけです。直接取得した未検証のファイルは実行せず、
検証済みの配布ファイルを使うか、信頼できるソースからビルドしてください。

チャネルの `info.json` は各ターゲットの SHA-256 を含みます。展開前に `.br` を検証します。

```bash
# Linux
sha256sum -c SHA256SUMS --ignore-missing

# Windows (PowerShell)
Get-FileHash -Algorithm SHA256 .\renop-windows-amd64v3.br
```

ストリームを `renop` または `renop.exe` へ展開し、必要なら実行権限を付けて実行します。

- **Linux / macOS**: `./renop`
- **Windows**: `.\renop.exe`

既定は `0.0.0.0:3000` です。初期 password は[クイックスタート](./quickstart.md)を参照してください。

## システムサービス登録

```bash
# Install and register as an auto-starting system service
./renop --install

# Stop and remove the system service
./renop --uninstall
```

Windows SCM、systemd、OpenRC、LaunchDaemons、rc.d に対応します。
[サービス管理](../deployment/daemon.md)を参照してください。

## ソースビルド

必要なツールチェーン:

- **Go**: [404Setup/go](https://github.com/404Setup/go/releases) fork、Go 1.28+
- **Frontend**: Node.js 26 以降と `package.json` で指定された pnpm
- **Script**: PowerShell 7 (`pwsh`)
- **Protobuf**: `protoc` と `protoc-gen-go`

### ビルドコマンド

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

ビルドスクリプトはコンパイル前に protobuf の生成コードと画面の配布ファイルを作成します。
上のコマンドでは画面を別途ビルドする必要はありません。
コンパイルと圧縮はそれぞれ独立した、同時実行数に上限のある処理群で実行します。

オンライン更新は公式配布元だけを許可し、改変されていない信頼済みの公式署名を必須とします。
オフライン更新では、署名の欠落、不正、不明な署名、失効した署名を警告し、実行前に明示的な確認を求めます。
SHA-256 だけでは内容の整合性しか確認できず、配布元を保証できません。
ダウンロードセンターは、ビルド時に固定された Ed25519 公開鍵、選択した OS と CPU 構成、
配布ファイルと実行ファイル双方のハッシュを検証してから `.br` や ZIP を保存します。
署名がない、または不正な配布ファイルは保存できません。過去の未署名 ZIP も同様です。
オンライン更新とダウンロードには、独立した鍵で署名された最新の鍵状態も必要です。
古い状態を再送しても、確認済みの鍵の失効は取り消されません。
ブラウザーには Web Crypto の Ed25519、Web Locks、ローカル保存機能が必要です。
オフライン用パッケージと署名ファイルを一緒に保存してください。サーバーはインストール前に署名を再検証します。
