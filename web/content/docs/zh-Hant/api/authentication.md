---
title: 認證 API
order: 2
category: API 參考
description: 瀏覽器會話、個人資料、登入方式、恢復程式碼與會話撤銷
---

# 認證 API

瀏覽器端認證使用具備 `HttpOnly` 屬性的 `renop_session` Cookie。為保障安全性，使用者資訊與會話列表中均不包含會話私鑰，介面也不支援通過請求頭或
URL 引數傳遞該金鑰。賬號核心安全設定僅限有效瀏覽器會話訪問。

Web 登入入口為 `/account/login`，支援通過 `return_to`
引數指定登入成功後跳轉的本站站內路徑（外部連結或無效路徑將預設重定向至首頁）。會話失效時自動引導至登入頁，許可權不足時返回首頁並保留當前登入態。

關於驗證器配置、二次驗證、等待驗證響應及離線恢復機制，請參閱[二次驗證](../security/two-step-verification.md)
。離線恢復時將重置雙重驗證。通過郵件找回密碼則繼續保留原有二步驗證設定。

## 使用密碼或郵箱登入

- **路徑**：`POST /api/auth/login`
- **認證**：無需認證。
- **正文**：protobuf `LoginRequest`，下方展示其 JSON 欄位名。`name` 可填寫使用者名稱或私有登入郵箱。

### 請求

```json
{
  "name": "admin",
  "secret": "your_password"
}
```

### 會話結果

成功後設置帶有 `HttpOnly`、`SameSite=Lax` 的 `renop_session`。檢測到 HTTPS 時同時設定 `Secure`。protobuf
`SessionDetails` 包含賬號許可權與路由，但 `session_token` 始終為空。

## Passkey 與 GitHub 登入

- **Passkey 開始**：`POST /api/auth/fido/login/begin`
- **Passkey 完成**：`POST /api/auth/fido/login/finish`
- **GitHub 開始**：`GET /api/auth/oauth/github/start` (`GET /api/auth/github/start`)
- **GitHub 回撥**：`GET /api/auth/github/callback`
- **GitHub 可用狀態**：`GET /api/auth/github/status`

GitHub 登入需由管理員配置 OAuth 參數後啟用。RenoP 請求使用者與組織讀取權限，儲存不可變 Provider ID 與帳號快照，
並將登出與撤銷所需的提供方授權保存在加密工作階段授權中。該授權綁定公開工作階段 ID 與目前提供方設定進行認證。
公開資料與工作階段清單不會傳回 OAuth 憑證。

首次使用未繫結的 GitHub 賬號登入時，需先完成[賬號註冊](../security/registration.md)並設定密碼。授權請求範圍為
`read:user read:org user:email`，回撥過程嚴格校驗安全會話 Cookie。

Microsoft、Google、GitLab 等其他身份提供商請參閱[第三方登入 API](../security/oauth-login.md)，支援賬號繫結、郵箱所有權校驗與統一的二次驗證流程。

## 當前賬號與公開個人資料

- **當前會話**：`GET /api/auth/me`
- **私有個人資料**：`GET /api/auth/profile`
- **更新使用者名稱或暱稱**：`PUT /api/auth/profile`
- **更新密碼**：`PUT /api/auth/profile/password`
- **登出**：`POST /api/auth/logout`
- **公開個人資料**：`GET /api/users/:username/profile`
- **包成員關係**：`GET /api/users/:username/memberships?format=cargo|docker|maven|npm`

啟用二次驗證後，修改密碼必須提供已配置的 TOTP 驗證碼或二次驗證 Passkey。啟用發件服務時也可向當前主郵箱傳送驗證碼。
`PUT /api/auth/profile/password` 接收二進位制 `UpdatePasswordRequest`，包含 `factor`（`totp`、`passkey`、`email`）及對應證明（
`totp_code`、`challenge_id` 加 `passkey_credential`、或 `email_code`）。Passkey 證明通過
`POST /api/auth/profile/password/passkey/begin` 開始，綁定當前瀏覽器會話和憑據狀態，僅可使用一次。成功後撤銷其他會話。

可見路由使用使用者名稱，不可變使用者 ID 保持內部使用。`HIDDEN` 儲存庫成員關係不會返回。私有成員關係只對有權
檢視者顯示。

## 賬號安全

賬號安全介面要求當前瀏覽器會話，並返回 `Cache-Control: no-store`。

### 郵箱與密碼登入策略

- **讀取狀態**：`GET /api/auth/profile/security`
- **設定郵箱**：`PUT /api/auth/profile/email`。郵件入隊後的確認流程及 GitHub
  驗證見[安全郵箱驗證](../security/email-verification.md)。
- **啟用或停用密碼登入**：`PUT /api/auth/profile/password-login`
- 只有仍保留用於主要登入的 Passkey 或第三方賬號時才能停用密碼登入。重新啟用前必須已經設定密碼。

### 郵件驗證碼找回密碼

獨立找回密碼頁面為 `/account/forgot-password`。當系統郵件服務未啟用時，該功能相關端點返回 `404`，
同時介面自動隱藏郵件找回入口。離線恢復仍可通過 `/account/recovery` 進行。

- **可用狀態**：`GET /api/auth/password-reset/status` 返回當前是否允許郵件找回密碼。
- **傳送驗證碼**：`POST /api/auth/password-reset/request` 傳入 `{"email":"admin@example.com"}`，
  驗證碼生成並加入傳送佇列後返回 `202` 及發件任務標識。
- **投遞狀態**：`GET /api/auth/mail/:id` 通過 Header 憑據 `X-Renop-Mail-Ticket` 查詢郵件外發狀態。
- **重置密碼**：`POST /api/auth/password-reset/confirm` 接收重置憑據並應用新密碼。
  密碼長度需為 6–72 字元。

```json
{"email":"admin@example.com","code":"01234567","new_password":"new_secure_password"}
```

驗證碼為 8 位數字，有效期 10 分鐘，最多允許嘗試 5 次。
為防止濫用，同郵箱具備申請冷卻限制與 IP 發信速率保護。
新驗證碼入隊後舊碼失效，保證重置憑證的有效性與時效性。

為防範賬號探測，針對有效格式的郵箱均採用一致的應答策略。
驗證成功後，新密碼立即生效，同時撤銷所有活躍的瀏覽器會話以確保安全。
驗證碼無效、過期或達到嘗試上限時返回 `ACCOUNT_EMAIL_CODE_INVALID`。
限流時返回 `429`，服務異常時返回 `503`。

### 恢復程式碼

離線恢復頁面為 `/account/recovery`，無需依賴外部郵件服務。
使用恢復程式碼成功重置密碼後，瀏覽器將重定向至登入頁並自動帶入使用者名稱。

- **生成**：`POST /api/auth/profile/recovery-codes`
- **重設密碼**：`POST /api/auth/recovery/password`
- 系統一次性簽發 12 組恢復程式碼（服務端僅儲存 Argon2id 雜湊）。
  重置時需提供其中 4 組未使用的程式碼。驗證通過後程式碼立即失效並撤銷當前所有會話。

```json
{
  "identifier": "admin@example.com",
  "codes": ["CODE-ONE", "CODE-TWO", "CODE-THREE", "CODE-FOUR"],
  "new_password": "new_secure_password"
}
```

離線恢復要求當前主郵箱，或更換後 14
天內的歷史主郵箱，加四個未使用的恢復碼。使用歷史主郵箱恢復時，會強制恢復該地址、移除被替換的主郵箱並清除恢復視窗。使用者名稱和普通副郵箱不能用於恢復。正常更換主郵箱後，14
天內禁止重新生成恢復碼、增刪 Passkey 或更改二次驗證器（`ACCOUNT_SECURITY_HOLD`
）。已有驗證器可繼續使用，首次生成恢復碼不受影響。保護期內不能刪除歷史主郵箱。私有安全介面返回 `security_hold_until` 和
`previous_primary_emails`（`email`、`expires_at`）。

## 登入方式管理

- **查詢 Passkey**：`GET /api/auth/profile/fido`
- **註冊 Passkey**：先呼叫 `POST /api/auth/profile/fido/register/begin`，再呼叫
  `POST /api/auth/profile/fido/register/finish`
- **刪除 Passkey**：`DELETE /api/auth/profile/fido/:device_id`
- **查詢已關聯 GitHub**：`GET /api/auth/profile/github`
- **斷開 GitHub**：`DELETE /api/auth/profile/oauth/github` (`DELETE /api/auth/profile/github`)

最後一種可用登入方式不可刪除或停用。

## 瀏覽器會話

- **查詢**：`GET /api/auth/profile/sessions`
- **撤銷單個會話**：`DELETE /api/auth/profile/sessions/:session_id`
- **撤銷其他全部會話**：`POST /api/auth/profile/sessions/revoke-others`

會話列表包含公開 ID、登入方式、時間、IP 與 User-Agent，不包含 Cookie 金鑰。

## 永久登出賬號

`GET /api/auth/profile/retirement` 返回當前賬號的登出檢查結果。此介面及
`DELETE /api/auth/profile/retirement` 均僅接受瀏覽器會話。GET及受阻DELETE返回protobuf
`AccountRetirementPlan`；登出請求使用protobuf `AccountRetirementRequest`（最多1 KiB）。下方為解碼後的欄位：

```json
{"confirmation":"alice"}
```

確認內容必須與當前使用者名稱完全一致。登出成功返回 `204 No Content`。
確認資訊不匹配返回 `400`（`ACCOUNT_RETIREMENT_CONFIRMATION`）。
若存在未滿足的登出前置條件，返回 `409`（`ACCOUNT_RETIREMENT_BLOCKED`）及詳細檢查項。
檢查欄位包含 `eligible`、`protected_role`、`super_team_owner_count`、
`maven_domain_owner_count`、`package_owner_count` 與 `pending_review_count`。

超級管理員和倉庫版主需先卸任管理職責方可登出。
賬號不得持有處於活躍狀態的超級團隊所有者（T4）身份、
Maven 釋出域所有權、未棄用軟體包的管理許可權或待處理的稽核工單。

登出後賬號與使用者名稱將被永久鎖定，自動退出所有團隊、解綁全部第三方登入，
並清理關聯的 Token、會話憑據及訊息通知。
已釋出的開源軟體包仍保持可用。
繫結郵箱保留 14 天，行為日誌保留 30 天后自動釋放。

管理員可通過 `GET /api/tokens/:name/retention` 檢視保留期限，通過
`DELETE /api/tokens/:name/retention/email` 提前釋放郵箱，或通過
`DELETE /api/tokens/:name/retention/audit` 提前清空日誌。
時間欄位均採用毫秒級時間戳。
管理員執行 `DELETE /api/tokens/:name` 時同樣遵循登出檢查規則。

[法律文件與 Cookie 偏好](../configuration/legal.md)

[安全驗證](../security/captcha.md)

## 公開資料連結

`PUT /api/auth/profile/links` 接收最多 10 KiB 的二進位制 protobuf `UserProfileLinks`，並返回同一訊息型別。
下方 JSON 為解碼後的欄位示例，包含網站、Discord、自定義連結以及 `visibility.github` 和 `visibility.gitlab`
。兩個開關預設關閉。GitHub URL 和 `providers` 為只讀欄位：連結從當前繫結身份生成，GitLab 繫結還必須匹配配置中的服務身份。顯示偏好僅本人可見。全域性團隊的
GitHub URL 仍可手動編輯。

```json
{"website":"https://example.com","visibility":{"github":true,"gitlab":false}}
```

## 第三方登出與撤銷

`POST /api/auth/logout` 會先撤銷本地瀏覽器會話，再聯絡登入服務商。沒有第三方授權的會話返回 `204`。其他會話返回二進位制
protobuf `LogoutResponse`，包含 `local_revoked`、`provider` 和 `provider_status`（`revoked`、`failed`、`unavailable` 或
`unsupported`）。第三方失敗不會恢復本地會話。`POST /api/auth/oauth/:provider/revoke` 會在確認當前 Cookie
認證會話屬於該服務商後執行相同操作，API 令牌不能呼叫。

`POST /api/auth/oauth/:provider/backchannel-logout` 接收標準表單欄位 `logout_token`。簽名 OIDC JWT 必須包含匹配配置的簽發者、受眾、
`iat`、`exp`、`jti` 和後端登出事件，使用 `sub`、`sid` 或兩者確定目標，且不能包含 `nonce`。超過十分鐘的事件會被拒絕。

`POST /api/auth/oauth/:provider/revoked` 接收二進位制 protobuf `ProviderRevocationRequest`。先配置至少 32 位元組的只寫
`revocation_secret`，再發送 `X-Renop-Signature-256: sha256=<对原始请求字节计算 HMAC-SHA256 后的十六进制值>`。訊息包含
`event_id`、`subject`、`session_id`、Unix 毫秒時間 `issued_at`，OIDC 客戶端還需提供經過驗證的 `issuer`。純 OAuth 客戶端將其留空。使用其他
Webhook 格式的平臺需要可信介面卡，此端點不接收它們的原始請求體。

有效及重複事件返回 `200`，無效或過期宣告返回 `400`，HMAC 無效返回 `401`，請求准入或持久化暫不可用時返回 `429`/`503`
。回撥只撤銷該授權來源下匹配且早於事件的會話，保留身份繫結和 API 令牌。重放或延遲的 MFA 證明無法重建已撤銷會話。

## 賬號封禁

超級管理員可在公開使用者頁面直接封禁或解封。`GET /api/tokens/:name/ban` 讀取即時保護狀態。`PUT /api/tokens/:name/ban` 接收
JSON `reason_code`、自定義 `reason`、可選毫秒時間戳 `expires_at` 和 `ban_ip`。`DELETE /api/tokens/:name/ban`
解封。管理員和版主必須先移除受保護角色才能被封禁。下列程式碼對應本地化預設理由。`reason_code` 為空時使用自定義文本，不做翻譯。

`harassment_abuse`, `spam_misleading`, `automation`, `alternate_accounts`, `security_rules`, `harmful_content`,
`terms_violation`, `impersonation`, `copyright`.
