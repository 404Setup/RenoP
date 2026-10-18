---
title: 安裝與構建
order: 2
category: 快速開始
description: 下載二進位制、微架構選型與原始碼編譯
---

# 安裝與構建

## 下載預編譯二進位制

你可以從 Web 介面中的 [下載頁面](/download) 或以下地址獲取純 Brotli 預編譯更新包：

- **穩定版 (Stable)**：`https://mvnc.pkg.one/update/renop/stable/`
- **開發版 (Nightly)**：`https://mvnc.pkg.one/update/renop/nightly/`

## x86-64 微架構等級說明

RenoP 針對 64 位 x86 架構提供了不同指令集等級的構建版本：

| 等級                  | 指令集支援                          | 適用場景                                                                         |
|:----------------------|:------------------------------------|:---------------------------------------------------------------------------------|
| **x86-64-v1**         | 通用 64 位基線指令集                | 相容所有 64 位 x86 處理器，適用於較舊的 CPU 或老舊虛擬機器                       |
| **x86-64-v2**         | SSE3, SSSE3, SSE4.1, SSE4.2, POPCNT | 適用於 2008 年及之後的主流 Intel 與 AMD 處理器                                   |
| **x86-64-v3**（推薦） | AVX, AVX2, BMI1, BMI2, FMA3         | 適用於 Intel Haswell (2013+)、AMD Zen 2 (2019+) 及更新的處理器，推薦生產環境使用 |
| **x86-64-v4**         | AVX-512 基礎與擴充套件指令集        | 適用於支援 AVX-512 的伺服器級 CPU（如 Intel Skylake-X/Ice Lake, AMD Zen 4 等）   |
| **ARM64**             | NEON, Crypto                        | 適用於 Apple Silicon、AWS Graviton 及各類 ARM64 Linux 伺服器                     |

## 校驗與執行

首次安裝建議使用下載中心，它會在儲存檔案前驗證簽名和未過期的金鑰狀態。
下面的命令只能校驗完整性；不要執行未經驗證的直接下載檔案，應使用通過驗證的下載，或從可信原始碼構建。

通道 `info.json` 會為每個平臺包提供 SHA-256。建議在解壓 `.br` 前校驗檔案完整性：

```bash
# Linux
sha256sum -c SHA256SUMS --ignore-missing

# Windows (PowerShell)
Get-FileHash -Algorithm SHA256 .\renop-windows-amd64v3.br
```

將純 Brotli 流解壓為 `renop` 或 `renop.exe` 後直接執行。下載頁面也可以完全在瀏覽器中將新版 `.br`
轉換為舊版 ZIP 佈局。

- **Linux / macOS**：`./renop`
- **Windows**：`.\renop.exe`

服務預設監聽 `0.0.0.0:3000`。首次啟動建議先設定管理員密碼，參見 [快速開始](./quickstart.md)。

## 註冊為系統服務

RenoP 內建了跨平臺的系統服務安裝與解除安裝功能：

```bash
# Install and register as an auto-starting system service
./renop --install

# Stop and remove the system service
./renop --uninstall
```

支援 Windows 服務（SCM）、Linux systemd / OpenRC、macOS LaunchDaemons 及 BSD
rc.d。詳細說明請參考 [系統服務管理](../deployment/daemon.md)。

## 從原始碼構建

如需從原始碼編譯 RenoP，需要準備以下環境：

- **Go 編譯器**：請使用我們維護的 [404Setup/go](https://github.com/404Setup/go/releases) 分支（不可使用 Go 官方標準發行版）。
- **前端工具**：Node.js 26+，以及 `package.json` 指定的 pnpm 版本。
- **指令碼環境**：PowerShell 7 (`pwsh`)。
- **Protobuf**：`protoc` 與 `protoc-gen-go`（用於更新 API 協議定義）。

### 構建步驟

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

構建指令碼會先生成 protobuf 繫結和前端資源，再編譯程式；使用以上命令時，不需要單獨構建前端。
編譯和壓縮分別使用獨立、併發數受限的工作池。

線上更新僅接受官方源，且必須通過可信、未篡改的官方簽名驗證。
離線更新遇到未簽名、簽名無效、未知簽名或已吊銷簽名時，會警告並要求手動確認。
SHA-256 本身只校驗檔案完整性，不證明發布者身份。下載中心會使用構建時固定的 Ed25519 公鑰，
核驗所選作業系統、架構以及更新包和執行檔的雜湊，再儲存 `.br` 或 ZIP 檔案。
缺失或無效的簽名會阻止下載，歷史未簽名 ZIP 也不例外。
線上更新和網站下載還必須取得由獨立金鑰簽署、未過期的金鑰狀態；重放舊狀態不能移除已知吊銷記錄。
瀏覽器需要支援 Web Crypto Ed25519、Web Locks 和本地儲存。
請將離線包與簽名檔案一起儲存，伺服器會在安裝前再次驗證簽名。
