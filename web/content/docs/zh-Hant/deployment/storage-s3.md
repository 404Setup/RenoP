---
title: 儲存架構
order: 3
category: 部署
description: 本地檔案系統與倉庫獨立的 S3 相容物件儲存
---

# 儲存架構

RenoP 支援本地 Disk 與 S3 相容物件服務。每個倉庫獨立選擇後端。切換後端時，分片倉庫門控會與活躍操作進行
序列化。

## 本地檔案系統

根目錄由 系統設定 的 `storage_path` 配置，預設值為 `storage`。

### 目錄組織

- **Maven/files**：`{storage_path}/{repo}/{path}`
- **Cargo**：索引與歸檔資料隔離在倉庫目錄下
- **Docker**：Blob、Manifest 與引用相互隔離，並按映象校驗

物理名稱屬於內部實現。應使用協議 API，不得直接修改儲存目錄。

### 寫入可靠性

- 上傳使用有界臨時檔案，提交前校驗大小、雜湊與策略。
- 檔案系統支援時，最終釋出使用原子操作。
- 映象提交、刪除、遷移和 GPG 釋出會與後端變更同步。

---

## S3 相容物件儲存

S3 適合託管物件儲存。多節點執行還需要外部資料庫，以及符合 RenoP 保證範圍的協調機制。僅使用 S3 不會
將單個程序變成叢集。

### 服務提供方

- **AWS S3**
- **MinIO**
- **Cloudflare R2**
- 實現所需 S3 API 的其他服務

### 舊配置遷移示例

倉庫定義包含在資料庫備份中。只有資料庫尚無倉庫配置時才匯入舊 YAML，已有配置不會被覆蓋。
如需回退到舊版 RenoP，請另外保留遷移歸檔。

```yaml
repositories:
  releases:
    name: releases
    s3:
      enabled: true
      endpoint: "https://minio.internal:9000"
      bucket: "renop-storage"
      key_prefix: "releases/"
      region: "us-east-1"
      access_key_id: "ACCESS_KEY"
      secret_access_key: "SECRET_KEY"
      force_path_style: true
      redirect_downloads: false
```

應先建立 Bucket。憑據需要對 `key_prefix` 下物件具有讀取、寫入、列表與刪除許可權。必須使用 TLS 與金鑰管理
工具，不得將訪問金鑰提交到 Git。

### 下載方式

- **代理流式傳輸 (`redirect_downloads: false`)**：RenoP 完成授權後從 S3 流式返回資料。Bucket 可保持私有，
  不會暴露 S3 URL。
- **直接跳轉 (`redirect_downloads: true`)**：RenoP 完成授權後返回指向短時預簽名 URL 的 `302 Found`，降低
  RenoP 頻寬佔用。

S3 內容共享會將實際資料儲存到私有 `.renop-content-v1` 名稱空間。備份時應同時包含它和倉庫物件，並保留私有索引以減少重啟後的後設資料讀取。索引採用帶版本的
JSON 記錄流，仍可讀取舊快照。去重和恢復行為詳見[倉庫配置](/docs/configuration/repositories)。
