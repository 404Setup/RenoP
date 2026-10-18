---
title: 儲存與上傳 API
order: 10
category: API 參考
description: 倉庫直接操作與有界可恢復分塊上傳
---

# 儲存與上傳 API

直接儲存介面用於 Maven、`files` 及受管理的原生倉庫。npm、Cargo 和 Docker 使用各自原生協議。所有修改操作都會同時檢查
API Token 許可權、倉庫許可權、倉庫引擎及 Maven 域策略。

## 倉庫直接操作

標準路徑為 `/{repo}/{path...}`。讀取支援 HTTP 條件請求與位元組範圍。`HIDDEN` 不參與列表發現，但精確路徑
仍可讀取。`PRIVATE` 要求授權。

### 下載

- **請求**：`GET /{repo}/{path}` 或 `HEAD /{repo}/{path}`
- 本地缺失檔案可通過已啟用映象解析，並按照配置的快取策略寫入本地。

### 上傳

- **請求**：`PUT /{repo}/{path}`
- **認證**：帶有 `repository:publish` 的 API Token，並要求目前帳號具有寫入或網域權限；Basic 不接受帳號密碼。
- Maven 僅接受已驗證域下的有效座標與後設資料。`files` 接受清理後的任意路徑並支援覆蓋。

### 刪除

- **請求**：`DELETE /{repo}/{path}`
- **認證**：帶有 `repository:delete` 的 API Token 或其他允許的憑據，並要求當前刪除許可權。

## 可恢復分塊上傳

後設資料使用 protobuf，分塊使用原始二進位制。服務端控制最終路徑，限制分塊大小和會話數量，並清理廢棄的
臨時檔案。

### 初始化

- **路徑**：`POST /api/upload/chunked/`
- **Content-Type**：`application/x-protobuf`，本文為二進位 `ChunkedUploadInitRequest`，不接受 JSON。
- `purpose` 為 `storage` 或 `updater`。storage 的 `path` 以倉庫名稱開頭。

以下範例僅展示解碼後的欄位，並非 JSON 請求。成功回應是二進位 `ChunkedUploadInitResponse`，
包含 `upload_id`、`chunk_size`、`chunk_count` 和 `purpose`。

```json
{
  "purpose": "storage",
  "filename": "app-1.0.0.jar",
  "size": 524288000,
  "path": "releases/com/example/app/1.0.0/app-1.0.0.jar",
  "generate_checksums": true,
  "chunk_size": 4194304,
  "gpg_signature_expected": false
}
```

### 上傳分塊

- **路徑**：`PUT /api/upload/chunked/{upload_id}/{index}`
- **Content-Type**：`application/octet-stream`。
- 分塊可併發上傳。重試已接收的 index 是冪等操作，長度不符的分塊會被拒絕。

### 完成或中止

- **完成**：`POST /api/upload/chunked/{upload_id}/complete`
- **中止**：`DELETE /api/upload/chunked/{upload_id}`
- 完成操作只允許一個呼叫成功，會重新檢查全部分塊與許可權，並通過倉庫門控提交。

成功回應是二進位 `ChunkedUploadCompleteResponse`，以下僅展示解碼後的欄位。中止傳回 `204 No Content`。

```json
{
  "status": "created",
  "message": "",
  "path": "releases/com/example/app/1.0.0/app-1.0.0.jar",
  "release_id": ""
}
```

Maven 強制 GPG 時，隔離階段可返回帶 `release_id` 的 `202 Accepted`。

`purpose=updater` 的已驗證候選傳回 `ready_to_restart`，沒有倉庫路徑。若程式本體簽章缺失、無效、過期或與目前程式不一致，
則傳回 `400` 和 `signature_verification_failed` 並拒絕安裝；可透過 `GET /api/updater/status` 檢視狀態，詳見
[更新 API](./updater.md)。

## 受管理的原生資源 API

這些 JSON 介面管理 APK、apt、Conan、Conda/Conda native 及 rpm/yum 釋出資源。修改必須使用瀏覽器 Cookie 會話。包客戶端仍上傳到原生路徑，Token
的倉庫許可權與即時資源許可權取交集。

| 操作     | 介面                                                                    | 用途                                                                             |
|----------|-------------------------------------------------------------------------|----------------------------------------------------------------------------------|
| `GET`    | `/api/native/repositories/{repo}/resources`                             | 列出資源，`name` 選擇詳情，`limit` 為 1–100，`offset` 最大 10000。               |
| `POST`   | `/api/native/repositories/{repo}/resources`                             | 用 `{"name":"example"}` 登記託管資源，要求倉庫釋出許可權。                       |
| `PUT`    | `/api/native/repositories/{repo}/resources`                             | 更新 `name`、`description` 和公開的 `signing_key`，要求 L3。                     |
| `DELETE` | `/api/native/repositories/{repo}/resources`                             | 按 `name` 登出空資源，要求 L4 且沒有待處理稽核。                                 |
| `PUT`    | `/api/native/repositories/{repo}/resources/members`                     | 提交 `name`、`username` 和 `level`（0–4，-1 表示移除），保留最後一名 L4 所有者。 |
| `GET`    | `/api/native/repositories/{repo}/resources/key?name={name}`             | 下載釋出者公鑰，仍檢查未釋出資源的可見性。                                       |
| `GET`    | `/api/native/repositories/{repo}/resources/users?name={name}&q={query}` | 供 L3 許可權編輯器搜尋最多八個可見使用者名稱。                                   |

`new_packages` 稽核首次釋出，`every_version` 稽核每個版本。`202` 表示檔案仍因簽名未收齊或等待稽核而隱藏。稽核會返回
`X-RenoP-Review-ID`。原生包檔名須匹配後設資料，不能上傳自動生成的索引。APK、RPM 必須通過已配置公鑰的原生簽名驗證。Conan 必須提供
`scripts/conan/sign.py` 生成的簽名清單。APT 簽名倉庫索引，Conda
不要求額外分離簽名。詳見[倉庫配置](/docs/configuration/repositories)。

APT 上傳會檢查完整的控制與承載 TAR 串流、壓縮尾部及 ar 成員邊界。控制封存仍限制解壓縮後 64 MiB、4,096 個項目，
控制檔案不超過 1 MiB。承載限制解壓縮後 8 GiB、100,000 個項目；仍允許承載後的有效擴充 ar 成員。
Conda 舊版 bzip2 TAR 會檢查到串流結束。`.conda` 容器必須包含格式版本 2 的 `metadata.json`、一個資訊 TAR 和一個
承載 TAR；所有 ZIP 成員皆完整讀取並檢查校驗和。容器最多包含 16 個平面成員，成員位元組總量不超過 8 GiB。
資訊 TAR 限制 64 MiB、4,096 個項目；承載與舊版 TAR 限制 8 GiB、100,000 個項目。APK 保留獨立的簽名與控制
gzip TAR 片段，但最後的承載必須是完整 TAR，且 gzip 尾部有效。APK 控制片段仍限制 64 MiB、4,096 個項目，承載
限制 8 GiB、100,000 個項目。封存尾部允許零填補，不允許隱藏串接 TAR。這些檢查在發布前執行，不能取代原生簽名驗證。

RPM 准入會讀取完整且有界的 CPIO 載荷，而不只是中繼資料頭。支援 `070701`、`070702` 和 `07070X`，
包括精簡檔案索引和硬連結，校驗 CPIO 校驗和及必需的 `TRAILER!!!` 或精簡結束標記。
未壓縮、gzip、bzip2、XZ、舊版 LZMA 和 Zstandard 載荷的解碼上限為 8 GiB、最多 `100000` 個成員，解碼字典最多 64 MiB。
歸檔結束後僅允許零填充。舊版 LZMA 沒有校驗和；格式檢查不能替代原生簽名及原始載荷摘要驗證。
