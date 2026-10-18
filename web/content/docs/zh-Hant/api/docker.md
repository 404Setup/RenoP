---
title: Docker / OCI Registry v2 API
order: 6
category: API 參考
description: OCI Distribution v2 與 Docker Registry v2 介面
---

# Docker / OCI Registry v2 API

RenoP 實現 OCI Distribution Spec v2 與 Docker Registry v2 規範。

容器映象是顯式資源。請求推送憑據前，必須通過 `POST /api/docker/repositories/:repo/images` 或倉庫頁面建立
映象。Blob 與 Manifest 介面不會隱式建立映象。私有映象不出現在未授權目錄中，讀取 Manifest 與關聯 Blob
要求 L0-L4 成員許可權或管理員許可權。

規範化名稱已在本地或適用的已啟用上游映象中存在時，建立返回 `409 Conflict`。無法確定上游結果時不會佔用
名稱，並返回 `503 Service Unavailable`。

管理 API 失敗時返回對應錯誤體與 `X-Renop-Error-Code` 響應頭。
OCI Distribution 端點則嚴格遵循規範要求的 `errors` 結構。

映象詳情頁支援展示 Markdown 說明文件。L3/L4 映象成員或管理員可通過
`PUT /api/docker/repositories/{repo}/images?image={name}` 更新映象描述（上限 512 KiB）。

## 版本檢查

- **路徑**：`GET /v2/` 或 `HEAD /v2/`
- **響應**：
    - `200 OK`，並帶有 `Docker-Distribution-API-Version: registry/2.0`。
    - 需要認證時返回 `401 Unauthorized`，並帶有
      `Www-Authenticate: Bearer realm="http://.../v2/token",service="renop"`。

---

## Bearer Token 認證

- **路徑**：`GET /v2/token` 或 `GET /v2/auth`
- **用途**：將 Basic Auth 憑據換取短期 Docker Token。API Token 拉取需要 `repository:read`，推送需要
  `repository:publish`，刪除需要 `repository:delete`。每個動作還會獨立檢查映象可見性與 L0-L4 許可權。

---

## 目錄與標籤

### 映象列表

- **路徑**：`GET /v2/_catalog`
- **JSON**：`{"repositories": ["my-org/my-app"]}`

### 標籤列表

- **路徑**：`GET /v2/:name/tags/list`
- **JSON**：`{"name": "my-org/my-app", "tags": ["latest", "1.0.0"]}`

---

## Manifest 操作

- **獲取**：`GET /v2/:name/manifests/:reference`
- **釋出**：`PUT /v2/:name/manifests/:reference`（要求映象已建立且許可權不低於 L1）
- **刪除**：`DELETE /v2/:name/manifests/:reference`

Manifest JSON 上限為 4 MiB。本地上傳、映象源響應以及已持久化的 Disk/S3 物件使用同一限制。超限內容會在解析或
快取前被拒絕。
持久化或返回前，系統還會驗證宣告的 SHA-256 摘要與 JSON 原始位元組完全一致。

Manifest 必須包含 `schemaVersion: 2`、`config` 描述符及 `layers` 陣列；索引必須包含 `manifests` 陣列。
每個描述符必須宣告媒體類型、非負的位元組大小及規範的 SHA-256 摘要。允許空陣列，未知的設定或層媒體類型作為
不透明資料保留。選用的 `subject` 描述符使用相同的驗證；空設定 OCI 製品還必須宣告 `artifactType`。
Manifest 專用的 `Content-Type` 必須與本文一致，允許字元集參數。無效內容會在配額准入、儲存或發布審核前被拒絕。

引用的 Blob 必須同時存在於儲存與資料庫中、關聯至目標映像，且實際位元組數與宣告一致。索引引用的子項必須已在
該映像中發布，其儲存 JSON、媒體類型、大小與摘要必須一致。巢狀引用最多檢查 32 層，去除重複後的 Manifest JSON
總量限制為 64 MiB。核准發布審核時會重新執行這些檢查。缺少內容傳回 `MANIFEST_BLOB_UNKNOWN`，中繼資料不一致
傳回 `MANIFEST_INVALID`，兩者皆使用 HTTP 400。核准失敗時審核仍維持待處理狀態。有效的 `subject` 可以引用
尚未上傳的 Manifest。
每次驗證最多處理 100,000 個不重複的 Blob 與 Manifest 引用。

Blob 掛載必須同時具備來源映像的目前讀取權限，以及憑證對來源的讀取範圍與目標授權。Docker Bearer 權杖還必須
授予來源的 `pull`；只有目標推送權限不能掛載來源資料。API 權杖的讀取授權會依目前設定重新驗證。
只有目標儲存中已存在 Blob 且中繼資料一致時才傳回 201。跨獨立儲存倉庫掛載時，若目標尚無 Blob，會傳回 202 和
一般上傳工作階段，不會建立沒有實際內容的引用。來源或目標儲存不一致時會安全拒絕操作。

---

## Blob 操作

- **檢查**：`HEAD /v2/:name/blobs/:digest`
- **下載**：`GET /v2/:name/blobs/:digest`
- **開始上傳**：`POST /v2/:name/blobs/uploads/`（支援 `?mount=<digest>&from=<other_repo>`）
- **追加分塊**：`PATCH /v2/:name/blobs/uploads/:uuid`
- **完成上傳**：`PUT /v2/:name/blobs/uploads/:uuid?digest=sha256:...`

## 資源鎖定

管理員和倉庫版主通過 `PUT /api/docker/repositories/{repo}/locks?image={name}` 設定手動鎖定，通過
`DELETE /api/docker/repositories/{repo}/locks?image={name}` 解除。兩種操作都需要有效的瀏覽器會話 Cookie，API Token
不能管理鎖定。請求使用已存在的不可變清單摘要。`version` 為空時鎖定整個映象。

```json
{"version":"sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef","mode":"read","reason":"trojan"}
```

型別為 `write` 和 `read`。公開原因為 `hold`、`prohibited`、`expired`、`trojan`、`abuse`、`dmca`、`reup`、`squatting` 和
`quality`。讀取鎖定也會禁止寫入：只有管理員、倉庫版主、所有者和協作者（包括
L0）可以檢視後設資料，任何人都不能從該映象下載或掛載層與配置內容。目錄、搜尋、標籤分頁、個人主頁和團隊資源遵守相同的可見性規則。

摘要鎖定覆蓋所有標籤別名，以及多架構索引引用的子清單和 blob。記錄的引用在重啟後保留，直到解除來源鎖定。檢查響應通過 `locks`、
`inherited`、`moderator`、`member` 和 `version_locked` 欄位顯示公開狀態，不公開操作人員身份。解除手動鎖定不會移除系統鎖定或繼承的限制。每次鎖定最多處理
8,192 個摘要和 64 MiB 清單後設資料。無效或超限的引用圖返回 `400`，保留原有鎖定。

鎖定後的修改返回 `423` 和 `X-Renop-Error-Code: resource_locked`，包括標籤改指向、釋出稽核通過、映象鎖定後的團隊修改，以及存在版本鎖定時的整映象刪除或廢棄。刪除或替換共享
blob 時，還會檢查同倉庫其他映象的鎖定。已凍結的映象內容不會被重新整理或替換。
