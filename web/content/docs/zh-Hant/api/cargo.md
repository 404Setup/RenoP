---
title: Cargo 倉庫 API
order: 5
category: API 參考
description: Cargo Sparse Index、crate 釋出、下載與 yank
---

# Cargo 倉庫 API

RenoP 實現 Cargo Registry 與 Sparse Index 規範。

## Sparse Index 配置 (`config.json`)

- **路徑**：`GET /{repo}/config.json` 或 `GET /{repo}/index/config.json`
- **用途**：Cargo 首次連線時讀取此檔案，以發現倉庫介面。

### JSON 響應

```json
{
  "dl": "http://localhost:3000/{repo}/api/v1/crates",
  "api": "http://localhost:3000/{repo}",
  "auth-required": false
}
```

---

## Sparse Index 後設資料

- **路徑**：`GET /{repo}/index/{prefix}/{crate_name}`
- **用途**：按照 Cargo 標準 crate 名稱分片規則返回逐行 JSON 後設資料。

---

## 釋出 crate

- **路徑**：`PUT /{repo}/api/v1/crates/new`
- **認證**：需要在 `Authorization: <token>` 中提供 Token。
- **正文**：4 位元組小端序 JSON 長度、JSON 中繼資料、4 位元組小端序封存檔長度，接著是 `.crate` 二進位本文。
- **名稱衝突**：首次釋出時，若規範化名稱已存在於本地或適用映象，返回 `409 Conflict`。無法確定上游結果時
  返回 `503 Service Unavailable`。

釋出時，RenoP 會解析 `Cargo.toml` 中的 `package.readme` 宣告，
從歸檔中提取對應檔案供軟體包詳情頁展示說明文件（上限 512 KiB）。
目錄瀏覽與檢索結果不載入 README 正文以提升列表查詢效能。

---

## 下載 crate

- **路徑**：`GET /{repo}/api/v1/crates/{crate_name}/{version}/download`
- **響應**：`application/x-tar` 型別的 `.crate` 歸檔。

---

## Yank 與 unyank

- **Yank**：`DELETE /{repo}/api/v1/crates/{crate_name}/{version}/yank`
- **Unyank**：`PUT /{repo}/api/v1/crates/{crate_name}/{version}/unyank`
- **認證**：crate 所有者或管理員。

## 資源鎖定

管理員和此倉庫的版主使用有效的瀏覽器會話 Cookie，呼叫 `PUT /{repo}/api/v1/crates/{crate_name}/locks`。
API 令牌和包客戶端憑據不能管理鎖定。

```json
{"version":"1.2.3","mode":"read","reason":"trojan"}
```

省略 `version` 或使用 `""` 可鎖定整個包。模式為 `write` 和 `read`。支援本地化公開顯示的原因有：
`hold`、`prohibited`、`expired`、`trojan`、`abuse`、`dmca`、`reup`、`squatting` 和 `quality`。
修改成功返回 `{"ok":true}`。移除指定的人工鎖定時，呼叫
`DELETE /{repo}/api/v1/crates/{crate_name}/locks`，請求體為 `{"version":"1.2.3"}`。

禁止寫入會凍結修改和上游重新整理，已儲存的檔案仍可下載。禁止讀取還會阻止所有檔案下載和文件預覽，包括工作人員。
後設資料僅對管理員、倉庫版主、所有者和協作者可見，包括 L0 成員及繫結的全域性團隊成員。其他訪問者無法在後設資料、
稀疏索引、搜尋、使用者資料或團隊資源列表中看到被鎖定的包或版本。

包和版本後設資料中的公開 `locks` 記錄包含 `mode`、`reason`、`source` 和 `locked_at`。
系統鎖定與人工鎖定相互獨立，移除人工鎖定不會解除系統限制。修改請求返回 `423` 及
`X-Renop-Error-Code: resource_locked`，被拒絕的讀取返回 `404`。版本鎖定會阻止整個包的歸檔、
永久棄用和刪除，但仍可釋出其他版本。存在資源鎖定時，倉庫不可重新配置或刪除。
