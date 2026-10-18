---
title: 設定 API
order: 8
category: API 參考
description: 按域管理服務設定、儲存庫與索引重建
---

# 設定 API

設定介面要求管理員賬號，或根據操作提供帶有 `admin:settings`、`admin:repositories` 的 API Token。
`proto/api/v1/api.proto` 中定義的響應使用 protobuf。

## 查詢設定域

- **路徑**：`GET /api/settings/domains`
- **響應**：服務端當前支援的穩定域名，包括 `server`、`proxy`、`storage`、`updater` 與 `frontend`。

## 瀏覽器設定分頁

設定中心將系統配置按功能劃分為獨立的設定域，支援按需獨立拉取與更新，避免全量拉取服務配置。
在前端介面中，分類切換支援本地草稿保護，提交操作僅儲存並校驗當前分類的配置項。

已配置的敏感金鑰（如資料庫密碼、S3 金鑰、OAuth 客戶端金鑰）在介面中保持脫敏，
儲存成功後自動清除前端快取的臨時輸入。
在未儲存狀態下離開或切換頁面時，介面提供防丟失提示。

GPG 金鑰屬於核心服務配置。全域性團隊配額、註冊、快取、郵件、OAuth 服務商及釋出域安全策略均有獨立頁面。法律文件及統一 OAuth
設定使用二進位制 protobuf，其他頁面保留其文件規定的格式。標籤與提示仍關聯到控制元件，頁面導航會將焦點移至標題。

## 讀取與更新設定域

- **讀取**：`GET /api/settings/domain/:name`
- **更新**：`PUT /api/settings/domain/:name`
- **行為**：請求與響應結構取決於 `:name`。未知欄位和無效值會被拒絕。主機、埠、TLS、資料庫及部分執行時
  引數變更可能要求重啟服務。

**第三方登入**：`GET /api/settings/oauth-providers` 返回二進位制 protobuf `OAuthSettings`，包含內建 GitHub 條目、脫敏客戶端和預設。
`PUT /api/settings/oauth-providers` 必須包含 `replace_providers: true` 及 `providers` 列表，在 128 KiB 內原子儲存兩組配置。支援
GitHub 加最多 12 個其他客戶端。省略 GitHub 會保留其配置。關閉該條目並使用 `clear_client_secret` 清除憑據。空列表僅移除其他客戶端。
`revocation_secret` 為只寫，同一客戶端留空時保留，使用 `clear_revocation_secret` 清除。相容端點
`GET /api/settings/github-oauth` 和 `PUT /api/settings/github-oauth` 保留 JSON，管理同一份 GitHub 配置。

[OAuth](../security/oauth-login.md)

## 儲存庫設定

優先使用 `/api/settings/repositories`。帶 Maven 字首的舊介面繼續用於相容。

倉庫變更先提交資料庫，再替換執行中的配置。刪除最後一個倉庫後，重啟仍保留空集合。舊 YAML 僅作為首次遷移的來源。

### 查詢儲存庫

- **路徑**：`GET /api/settings/repositories`
- **相容別名**：`GET /api/settings/maven/repositories`

### 建立、更新、刪除與遷移

- **建立或更新**：`PUT /api/settings/repositories/:name`
- **刪除**：`DELETE /api/settings/repositories/:name`
- **Maven/files 遷移**：`POST /api/settings/repositories/:name/migrate/:target`，`:target` 為 `maven` 或
  `files`。儲存物件保持原位，切回 Maven 時重建目錄。

## 重建搜尋索引

- **路徑**：`POST /api/settings/index/rebuild`
- **行為**：提交可合併的後臺重建任務，不會併發啟動重複任務。

## 釋出域保留週期

`GET /api/settings/maven-domains` 和 `PUT /api/settings/maven-domains` 使用 JSON。
設定發現列表包含 `maven_domains`，預設值為：

```json
{"release_value":2,"release_unit":"year"}
```

`release_value` 是 1–100 的整數。`release_unit` 支援 `month` 或 `year`，按 UTC 日曆計算。
設定資料庫在 `maven_domains` 下儲存相同欄位。儲存後僅影響新建安全鎖，
不會改變已有釋放日期，也不會改變主動關閉的獨立 31 天保留期。
參見 [Maven 釋出域狀態](maven.md)。

[法律文件與 Cookie 偏好](../configuration/legal.md)

設定分頁、服務提供方編輯器和關聯欄位使用可取消的過渡動畫，並尊重減少動態效果偏好。未配置提供方或郵箱時採用統一提示樣式。關閉的下拉控制元件不會保留選項選單或文件監聽器，開啟時才按需建立。

內建資源從執行檔流式傳送。RenoP 快取資源型別、長度和 ETag，不再在 Go 堆中額外保留每個指令碼包與壓縮版本的完整副本，仍支援預壓縮協商和條件請求。

[安全驗證](../security/captcha.md)

`capacity_limit_bytes` 是單個儲存庫的已安裝位元組上限，`0` 表示不限。介面使用 MiB。Disk 和 S3
的軟體包、生成的校驗檔案、待稽核物件及映象快取均計入，臨時暫存副本不計入。提交前預留容量，併發上傳共享同一上限。超限寫入返回
`507` 和 `repository_capacity_exceeded`。有效的映象響應仍可直接傳輸，但不寫入快取。上限降至已有用量以下不會刪除檔案或阻止讀取。通過
RenoP 之外的方式修改儲存後，請重建索引或重啟以重新統計。舊客戶端省略該可選欄位時保留原上限。

法律文件合併到前端設定並與品牌設定原子儲存。省略 `legal` 時保留原文件。索引控制合併到儲存設定，原法律與索引相容介面仍可使用。服務設定展示監聽
IP、埠、TLS、資料庫和效能選項。監聽與資料庫變更需重啟。
