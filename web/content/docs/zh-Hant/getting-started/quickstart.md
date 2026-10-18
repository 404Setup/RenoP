---
title: 快速開始
order: 3
category: 快速開始
description: 首次啟動、管理員初始化、健康檢查與儲存庫建立
---

# 快速開始

## 啟動服務

首次啟動時，RenoP 會在資料庫中建立 `admin` 系統超級管理員。建議顯式設定密碼：

```bash
# Linux / macOS
RENOP_DEFAULT_ADMIN_PASSWORD='your-admin-password' ./renop

# Windows (PowerShell)
$env:RENOP_DEFAULT_ADMIN_PASSWORD='your-admin-password'
.\renop.exe
```

未設定時，RenoP 會生成隨機密碼並只在 stdout 輸出一次。應立即儲存，然後開啟 `http://localhost:3000`。
服務預設監聽 `0.0.0.0:3000`。生產環境應使用 TLS 或可信反向代理。

## 建立儲存庫

全新安裝的儲存庫清單為空。以管理員身分登入，在管理介面中逐一明確建立儲存庫。
設定客戶端前，先選擇名稱、協定、可見性、儲存方式及發佈政策。
`releases`、`snapshots` 和 `private` 僅為名稱範例，不會自動建立對應路徑。
Maven、npm、Cargo、Docker、Conan、Conda、APK、apt、rpm/yum 和 `files` 都採用這項建立流程。

儲存庫定義保存在應用程式資料庫中。只有資料庫尚無已提交的儲存庫設定時，才會匯入現有的 `repositories.yaml`，
隨後將檔案封存。主動儲存的空清單在重新啟動後仍為空。編輯已封存的 YAML 不會改變執行中的設定。

Docker 映象與 npm 軟體包必須先從對應
儲存庫頁面預留，客戶端才能推送。Cargo 名稱僅在上游名稱檢查成功後建立。Maven 釋出還要求賬號選單中已有驗證通過的域。

## 健康檢查

```bash
curl -s http://localhost:3000/api/status/health
# Output: "UP"
```

protobuf 執行時指標位於 `/api/status/instance`。健康檢查只說明程序正在響應。接收生產流量前，應通過一次真實的
認證操作驗證資料庫與儲存。

## 重要環境變數

| 變數                           | 預設值              | 用途                               |
|:-------------------------------|:--------------------|:-----------------------------------|
| `RENOP_SETTINGS_DB`            | `renop-settings.db` | 主配置檔案路徑                     |
| `RENOP_REPOSITORIES`           | `repositories.yaml` | 舊配置匯入路徑，資料庫初始化後忽略 |
| `RENOP_INDEX`                  | `index.json`        | 持久化檔案索引快照路徑             |
| `RENOP_DEFAULT_ADMIN_PASSWORD` | 首次生成            | `admin` 不存在時的初始密碼         |

賬號、會話、團隊、API Token、行為日誌與訊息屬於資料庫資料，沒有對應 YAML 路徑變數。

## 後續步驟

- [配置概覽](../configuration/overview.md) — TLS、資料庫、代理、文件預覽與更新器
- [儲存庫與映象](../configuration/repositories.md) — 引擎、可見性、上游、遷移與 S3
- [Maven 與 Gradle](../guides/maven-client.md) — 驗證釋出域並配置 JVM 客戶端
- [Cargo 儲存庫](../guides/cargo-registry.md) — 建立 Cargo 儲存庫併發布 crate
- [Docker 儲存庫](../guides/docker-registry.md) — 推送前建立映象並配置 Docker 或 Podman
- [npm 儲存庫](../guides/npm-registry.md) — 預留軟體包並配置 npm 相容客戶端
