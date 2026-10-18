---
title: API Token 與使用者
order: 3
category: API 參考
description: 細粒度 API Token 生命週期、認證邊界與管理員使用者介面
---

# API Token 與使用者

API Token 是用於自動化任務與客戶端的長期憑證。系統僅儲存金鑰的 SHA-256 安全雜湊，明文僅在建立或輪換時展示一次，後續無法找回。

每個請求都必須通過兩項獨立驗證：

- Token 具備目標介面所要求的許可權範圍（Scope）。
- 簽發該 Token 的賬號當前對目標資源具備對應操作許可權。

當賬號角色或所屬團隊許可權變更時，鑑權判定即時生效，無需重新生成 Token。

## 管理自己的 API Token

請求與響應正文使用 `application/x-protobuf` 二進位制 protobuf，不接受 JSON。下方 JSON 僅表示解碼後的欄位，
不是傳輸格式。建立和編輯使用 `APITokenRequest`；建立、編輯和輪換返回 `APITokenResult`。
列表使用 `APITokenList` 或 `APITokenScopes`，狀態修改使用 `APITokenState`。每個目標項包含 `values` 陣列。

賬號啟用二次驗證後，每次修改令牌都需要重新驗證。缺少證明時返回 HTTP 428 和 `SECURITY_VERIFICATION_REQUIRED`。
向 `POST /api/auth/profile/security/verify` 傳送 `SecurityVerificationRequest`，將原請求的方法、路徑和原始正文
位元組分別放入 `method`、`path` 和 `request_body`。使用未消費的 TOTP 驗證碼，或通過
`POST /api/auth/profile/security/passkey/begin` 發起第二因素 Passkey 驗證。重試原請求時，在
`X-Renop-Security-Verification` 中攜帶返回的 `verification_id`。證明一分鐘後過期，僅能使用一次，
且繫結賬號、瀏覽器會話、賬號安全狀態及準確的修改內容。

Token 管理介面僅接受 HttpOnly `renop_session` 瀏覽器 Cookie。API Token、密碼、`Authorization: Session` 與 URL
查詢引數均不可管理憑證金鑰。

### 查詢可分配許可權

`GET /api/auth/profile/api-tokens/scopes`

響應按照賬號當前許可權過濾，普通賬號不會獲得管理員許可權項。

```json
{
  "scopes": ["repository:read", "repository:publish", "package:metadata"],
  "target_kinds": {
    "repository:read": "repository",
    "repository:publish": "repository",
    "package:metadata": "package"
  },
  "target_limit": 128
}
```

### 建立 Token

`POST /api/auth/profile/api-tokens`

```json
{
  "name": "CI publishing",
  "scopes": ["repository:read", "repository:publish"],
  "targets": {
    "repository:publish": {"values": ["releases"]}
  },
  "expires_at": 1798761600000
}
```

`expires_at` 為可選 Unix 毫秒時間戳，範圍為建立後 5 分鐘至 5 年。省略或傳入 null 表示 Token 永不過期。每個賬號最多可建立 50
個 API Token。

```json
{
  "token": {
    "id": "07cdcf2e-0828-4a29-9817-cf771cc9fb0a",
    "name": "CI publishing",
    "scopes": ["repository:publish", "repository:read"],
    "targets": {"repository:publish": {"values": ["releases"]}},
    "created_at": 1787731200000,
    "expires_at": 1798761600000
  },
  "secret": "rnp_pat_EXAMPLE_REDACTED_COPY_THE_REAL_VALUE_ONCE"
}
```

### 查詢 Token 後設資料

`GET /api/auth/profile/api-tokens`

響應包含非敏感後設資料與賬號配額上限，不包含 Token 金鑰明文。

```json
{
  "tokens": [
    {
      "id": "07cdcf2e-0828-4a29-9817-cf771cc9fb0a",
      "name": "CI publishing",
      "scopes": ["repository:publish", "repository:read"],
      "targets": {"repository:publish": {"values": ["releases"]}},
      "created_at": 1787731200000,
      "expires_at": 1798761600000,
      "disabled": false
    }
  ],
  "limit": 50
}
```

### 編輯 Token

`PUT /api/auth/profile/api-tokens/{token_id}`

更新已有 Token 的名稱、許可權範圍或精確目標限制，該操作不會改變 Token 金鑰。

```json
{
  "name": "CI publishing updated",
  "scopes": ["repository:read", "repository:publish", "package:metadata"],
  "targets": {
    "repository:publish": {"values": ["releases"]}
  }
}
```

介面返回更新後的 Token 後設資料：

```json
{
  "token": {
    "id": "07cdcf2e-0828-4a29-9817-cf771cc9fb0a",
    "name": "CI publishing updated",
    "scopes": ["package:metadata", "repository:publish", "repository:read"],
    "targets": {"repository:publish": {"values": ["releases"]}},
    "created_at": 1787731200000,
    "expires_at": 1798761600000
  }
}
```

### 輪換 Token

`POST /api/auth/profile/api-tokens/{token_id}/rotate`

重新生成指定 Token 的金鑰，保留其名稱、許可權範圍與目標限制。原金鑰立即失效。

```json
{
  "token": {
    "id": "07cdcf2e-0828-4a29-9817-cf771cc9fb0a",
    "name": "CI publishing updated",
    "scopes": ["package:metadata", "repository:publish", "repository:read"],
    "targets": {"repository:publish": {"values": ["releases"]}},
    "created_at": 1787731200000,
    "expires_at": 1798761600000
  },
  "secret": "rnp_pat_NEW_REGENERATED_SECRET_VALUE_COPY_ONCE"
}
```

### 更新 Token 狀態

`PUT /api/auth/profile/api-tokens/{token_id}/state`

臨時停用或重新啟用指定的 API Token，無需將其撤銷。

```json
{
  "disabled": true
}
```

介面返回更新後的狀態確認：

```json
{
  "disabled": true
}
```

### 撤銷 Token

`DELETE /api/auth/profile/api-tokens/{token_id}`

撤銷成功返回 HTTP 204 No Content，並立即清除相關認證快取。

## 管理活躍會話與 IP 黑名單

檢視當前活躍的瀏覽器會話、Basic Auth 訪問及 API Token 請求。檢視最近訪問 IP 並手動拉黑不受信任的客戶端。

### 檢視活躍會話

`GET /api/auth/profile/sessions`

返回按裝置合併的活躍會話列表，每個會話最多記錄最近 10 個訪問 IP。

```json
{
  "sessions": [
    {
      "public_id": "a1b2c3d4",
      "username": "alice",
      "ip": "192.168.1.100",
      "user_agent": "Mozilla/5.0 (Windows NT 10.0 Win64 x64)",
      "created_at": 1787731200000,
      "last_active": 1787734800000,
      "expires_at": 1788940800000,
      "current": true,
      "login_method": "password+totp",
      "recent_ips": ["192.168.1.100", "192.168.1.101"]
    }
  ]
}
```

### 撤銷活躍會話

`DELETE /api/auth/profile/sessions/{session_id}`

撤銷指定的單個活躍會話。如需保留當前裝置並撤銷其他所有會話，可呼叫：

`POST /api/auth/profile/sessions/revoke-others`

兩個介面成功時均返回 HTTP 200 及 StatusOk。

### 管理拉黑 IP 地址

賬號級 IP 黑名單可阻止特定 IP 地址繼續登入當前賬號。

查詢當前已拉黑的 IP 列表：

`GET /api/auth/profile/ip-bans`

```json
{
  "ips": ["203.0.113.195"]
}
```

拉黑指定 IP 地址：

`POST /api/auth/profile/ip-bans`

```json
{
  "ip": "203.0.113.195"
}
```

解除對指定 IP 的拉黑：

`DELETE /api/auth/profile/ip-bans/{ip}`

## 許可權參考

| Scope                 | 能力                                                 |
|:----------------------|:-----------------------------------------------------|
| `repository:read`     | 讀取儲存庫目錄、後設資料、檔案、映象與版本           |
| `repository:publish`  | 通過 Maven、npm、Cargo、Docker、files 或分塊上傳發布 |
| `repository:delete`   | 刪除儲存庫檔案、版本、標籤或映象                     |
| `package:create`      | 通過儲存庫授權後預留 npm/Cargo 軟體包或 Docker 映象  |
| `package:metadata`    | 更新包描述及其他後設資料                             |
| `package:lifecycle`   | 歸檔、恢復、yank 或 unyank 包與版本                  |
| `team:manage`         | 檢視和管理 npm、Cargo、Docker 與 Maven 域團隊及邀請  |
| `domain:read`         | 讀取 Maven 域私有配置                                |
| `domain:create`       | 建立 Maven 釋出域                                    |
| `domain:verify`       | 驗證或強制驗證 Maven 釋出域                          |
| `domain:lifecycle`    | 關閉或重新申請 Maven 釋出域                          |
| `messages:read`       | 讀取、標記和刪除賬號訊息                             |
| `account:read`        | 讀取賬號私有資料與個人行為日誌                       |
| `account:write`       | 通過 API 更新公開個人資料                            |
| `statistics:read`     | 查詢賬號有權檢視的下載統計                           |
| `admin:users`         | 管理使用者賬號及登入裝置                             |
| `admin:repositories`  | 管理儲存庫與重建索引                                 |
| `admin:settings`      | 管理系統設定與診斷                                   |
| `admin:audit`         | 讀取或清理管理員行為與狀態資料                       |
| `admin:notifications` | 編寫管理員通知                                       |
| `admin:updates`       | 檢查、上傳、安裝更新及重啟系統                       |
| `admin:statistics`    | 查詢系統級下載統計                                   |

管理員許可權項 `admin:*` 僅可由管理員建立，當賬號失去管理員角色時許可權立即失效。

## 使用 Token

在呼叫管理 API 時，將 Token 作為 Bearer 憑證傳入：

```http
Authorization: Bearer rnp_pat_REDACTED
```

包客戶端使用 Basic Auth 時必須使用 API Token 作為密碼，不允許使用賬號登入密碼。許可權嚴格跟隨該 Token 所配置的範圍。

```http
Authorization: Basic YWxpY2U6cm5wX3BhdF9SRURBQ1RFRF9UT0tFTg==
```

npm 客戶端可通過 `_authToken` 或 Basic Auth 傳送 Token。Cargo 將其作為 Authorization 頭髮送。Docker 在 `GET /v2/token`
換取短期憑證。

## 相容介面

管理員使用者介面位於 `GET /api/tokens`。舊版端點 `POST /api/auth/profile/token` 仍保持相容，新整合專案應使用細粒度的個人資料介面。
