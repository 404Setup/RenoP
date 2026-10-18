---
title: Cargo (Rust) 倉庫
order: 2
category: 指南
description: 建立 Cargo 倉庫、配置 Sparse Index、釋出、所有權與 Cargodoc
---

# Cargo (Rust) 倉庫指南

配置客戶端前，應先建立格式為 `cargo` 的倉庫。下方示例使用名稱 `crates`。RenoP 實現 Cargo Sparse Index，
無需克隆 Git 索引即可流式提供 crate 歸檔。

## 配置 Cargo (`.cargo/config.toml`)

```toml
[registries.renop]
index = "sparse+http://localhost:3000/crates/"

# Optional: replace default crates.io upstream
# [source.crates-io]
# replace-with = "renop"
# [source.renop]
# registry = "sparse+http://localhost:3000/crates/"
```

生產環境應使用 HTTPS。倉庫 `config.json` 會宣告下載與 API 路由。私有倉庫設定 `auth-required`，索引與
crate 讀取均要求憑據。

## 認證

應建立專用且可過期的 API Token。首次釋出通常需要 `repository:read`、`repository:publish` 與
`package:create`。歸檔/yank 操作增加 `package:lifecycle`，管理所有者增加 `team:manage`。

```bash
cargo login --registry renop
# Paste your RenoP token when prompted
```

Cargo 將憑據儲存到 `~/.cargo/credentials.toml`：

```toml
[registries.renop]
token = "your_renop_token"
```

Token 會作為完整 `Authorization` 值傳送。RenoP 仍會將其許可權與目標限制和賬號當前倉庫、包團隊許可權取交集。

## 依賴與釋出

### 新增依賴 (`Cargo.toml`)

```toml
[dependencies]
my-crate = { version = "0.1.0", registry = "renop" }
```

### 釋出 crate

```bash
cargo publish --registry renop
```

首次成功釋出會佔用規範化名稱，並授予釋出者 L4。本地或適用的已啟用上游映象中已存在同名包時會被拒絕。
上游檢查無法確定時安全返回 `503`，且不會佔用名稱。後續版本要求包團隊具有釋出許可權。

啟用釋出稽核後，歸檔儲存成功時 `cargo publish` 返回 `202 Accepted`。倉庫版主或系統管理員批准前，crate 不會
寫入 sparse index，也不會出現在公共目錄中。`new_packages` 策略會持續生效，直到該 crate 擁有首個可見版本。
映象獲取的 crate 不進入釋出稽核。

### 搜尋、yank 與 unyank

```bash
# Search crates
cargo search --registry renop my-crate

# Yank a version
cargo yank --registry renop --version 0.1.0 my-crate

# Unyank
cargo yank --registry renop --undo --version 0.1.0 my-crate
```

包所有者可在包頁面管理 L0-L4 協作者與邀請。映象 crate 會標註其上游來源，不擁有本地所有者，並保持只讀。
只有使用另一個確認可用的名稱才能建立本地包。

## Cargodoc

上傳文件後，RenoP 會校驗並提取 rustdoc，在沙箱預覽器中提供。需在 系統設定 中啟用 Cargodoc 並設定
大小限制。

訪問地址：`http://localhost:3000/cargodoc/{repo}/{crate}/{version}/index.html`

## 資源鎖定

管理員和倉庫版主可在包頁面鎖定整個包或單個版本，並選擇公開原因。禁止寫入會凍結修改。禁止讀取還會將後設資料
限制為僅工作人員和協作者可見，並禁止所有檔案下載及 Cargodoc 預覽。成員仍可檢視後設資料，但不能修改被鎖定的內容。
移除人工鎖定後，系統鎖定仍然有效。某個版本被鎖定時，仍可釋出其他未鎖定的版本，但影響整個包的操作會被阻止。

鎖定請求、原因和響應碼見 [Cargo API](/api/cargo)。
