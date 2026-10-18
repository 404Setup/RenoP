---
title: 專案介紹
order: 1
category: 快速開始
description: 套件客戶端、儲存、資料庫與權限
---

# RenoP 專案介紹

RenoP 用一個 Go 程序提供套件儲存庫與檔案服務，內建管理介面，套件客戶端透過各自的協定連線。帳號、團隊、發布審核、儲存與上游鏡像在同一伺服器中設定。

## 支援的協議

- **Maven / Gradle**：全域性已驗證釋出域、現代域目錄、經典佈局相容、Maven 2 客戶端路徑、映象、Javadoc 與
  OpenPGP 分離簽名校驗。
- **Cargo**：Sparse Index、顯式包所有權、釋出、搜尋、yank/unyank、映象與 Cargodoc。
- **npm**：顯式預留軟體包、不可變版本、作用域私有包、釋出標籤、團隊與映象。
- **Docker / OCI**：Distribution v2、映象預建立、私有映象團隊、分塊 Blob、跨倉庫掛載、多架構 Manifest 與映象。
- **Conan / Conda**：原生格式發佈、中繼資料檢查、客戶端下載及儲存庫存取控制。
- **APK / apt / rpm-yum**：原生套件匯入、套件索引及可設定的儲存庫簽章。
- **Files**：支援覆蓋與映象的非結構化檔案儲存，不生成 Maven 後設資料，也不執行簽名工作流。

## 儲存與資料庫

- **儲存**：流式本地 Disk，或儲存庫獨立的 S3 相容物件儲存。
- **資料庫**：預設使用內嵌 SQLite，也支援外部 MySQL、PostgreSQL 及原生 ClickHouse。
- **一致性**：儲存庫門控協調上傳、刪除、映象提交、GPG 釋出及引擎/儲存變更，不會將大型物件完整讀入記憶體。

## 核心能力

| 能力             | 說明                                                          |
|:-----------------|:--------------------------------------------------------------|
| **單一服務**     | 內嵌前端與協議 API，無需獨立應用執行時                        |
| **全域性身份**   | 使用使用者名稱公開個人資料，內部使用不可變使用者 ID           |
| **細粒度許可權** | 儲存庫許可權、L0-L4 包/域團隊、可限定目標和有效期的 API Token |
| **驗證釋出**     | Maven 域所有權、上游名稱衝突檢查與可選 OpenPGP 隔離佇列       |
| **運維能力**     | 原生系統服務、計劃任務、持久審計/訊息與原地更新               |
| **安全防護**     | 有界流式處理、速率限制、異常封禁、可信代理與沙箱文件預覽      |

## 文件導航

- [安裝](./install.md) — 釋出包、平臺選擇與原始碼構建
- [快速開始](./quickstart.md) — 首次啟動、管理員與儲存庫建立
- [安全模型](../security/security-model.md) — 身分、授權及發佈邊界
- [配置概覽](../configuration/overview.md) — 已校驗設定與環境變數
- [Maven 與 Gradle](../guides/maven-client.md) — 已驗證域與 JVM 客戶端
- [Cargo](../guides/cargo-registry.md) — Sparse Registry 與 crate 生命週期
- [Docker 與 OCI](../guides/docker-registry.md) — 映象預建立、登入、推送與拉取
- [npm 儲存庫](../guides/npm-registry.md) — 軟體包預留、客戶端配置、釋出與團隊
