---
title: GPG 加密 API
order: 11
category: API 參考
description: OpenPGP 公鑰管理與簽名驗證狀態
---

# GPG 加密 API

這些個人資料路由需要瀏覽器 Cookie 工作階段，不接受 Basic 憑證或 API Token。
請求及成功回應使用二進位 Protobuf（`application/x-protobuf`），不使用 JSON。
請依 `proto/api/v1/api.proto` 編碼訊息；下方結構僅說明欄位，不是可直接傳送的文字本文。
控制請求本文上限為 1 MiB。公鑰及發佈歷史讀取設定 `Cache-Control: no-store`。

## 介面

| 方法與路徑                                  | 成功狀態         | 訊息或效果                             |
|:--------------------------------------------|:-----------------|:---------------------------------------|
| `GET /api/auth/profile/gpg`                 | `200 OK`         | `GpgKeyList`                           |
| `POST /api/auth/profile/gpg`                | `201 Created`    | `GpgKeyReferenceRequest` → `GpgKeyDto` |
| `DELETE /api/auth/profile/gpg/:fingerprint` | `204 No Content` | 刪除目前使用者的公鑰關聯               |
| `GET /api/auth/profile/gpg/releases`        | `200 OK`         | `GpgReleaseList`                       |

## 查詢已註冊公鑰

`GpgKeyList.keys` 包含 `GpgKeyDto`，欄位為 `fingerprint`、`key_id`、`primary_identity`、`key_created_at`、
`key_expires_at`、`added_at` 及 `refreshed_at`。時間採 Unix 毫秒；沒有到期時間時為零。
省略查詢參數 `username` 時讀取目前帳號。讀取其他帳號需要即時有效的管理權限；
一般帳號會收到 `403 Forbidden`，無法查看其他使用者的公鑰或發佈歷史。

## 註冊公鑰參照

提交公鑰 ID 或完整指紋，而非上傳 ASCII Armor 公鑰文字。RenoP 透過已設定的 HTTPS 公鑰伺服器
或已驗證快取解析公鑰。私鑰不會進入 RenoP。建議使用完整指紋，避免公鑰 ID 的歧義。

```protobuf
message GpgKeyReferenceRequest {
  string key_id = 1;
}
```

傳送前請將這項訊息序列化為二進位檔案：

```bash
curl --cookie 'renop_session=REDACTED' \
  -H 'Content-Type: application/x-protobuf' \
  --data-binary @gpg-key-reference.pb \
  https://packages.example.com/api/auth/profile/gpg
```

成功時回傳 `201 Created` 與 `GpgKeyDto`，並記錄稽核事件。無效參照或損壞訊息回傳 `400`；
每個帳號最多十把公鑰，達到上限回傳 `409`；有歧義或無法解析的參照回傳 `422`。
本文超限回傳 `413`。基礎設施故障不會被回報為註冊成功。

## 刪除公鑰關聯

在 `DELETE /api/auth/profile/gpg/:fingerprint` 中使用完整指紋。這項操作僅修改目前認證帳號的關聯，
並記錄稽核事件；不能透過目標使用者名稱刪除其他帳號的公鑰。
啟用 MFA 時需要新的安全證明，未啟用時需要足夠近期的主認證。
瀏覽器綁定的證明流程請參閱[登入與權杖安全](./login-security.md)。

## 發佈歷史

`GpgReleaseList` 包含 `releases`、`total`、`limit` 及 `offset`。`limit` 預設 20，限制為 1～100；
`offset` 預設零，不允許負值。選用的 `username` 參數遵循與公鑰讀取相同的管理權限規則。
歷史包含 `queued`、`validating`、`success` 及 `failed`，不限於目前隔離中的上傳。
每筆記錄包含儲存庫與路徑、狀態及失敗原因、簽章標記與 Unix 毫秒時間。
待處理成品在既有發佈檢查及簽章檢查成功前保持不可見。
