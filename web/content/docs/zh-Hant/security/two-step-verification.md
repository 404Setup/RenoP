---
title: 二次驗證
order: 4
category: 安全
description: Passkey 二次驗證、驗證器配置、賬號恢復與私有驗證 API
---

# 二次驗證

## 登入行為

在賬號安全面板配置二次驗證。密碼或第三方賬號驗證成功後，RenoP 會要求完成已配置的二次驗證，然後才簽發瀏覽器會話。同時啟用驗證器和
Passkey 二次驗證時，可任選一種完成此步驟。用於二次驗證的 Passkey 不能單獨登入。用於初次登入的 Passkey 則可以繼續搭配驗證器驗證碼。

需要二次驗證時，密碼或初次 Passkey 登入返回 `409`，並帶有 `X-Renop-Error-Code: MFA_REQUIRED`。GitHub 和其他已配置的 OAuth
服務返回 `/account/login?mfa=1`，保留本地 `return_to` 目標。私有 HttpOnly `renop_mfa` Cookie
僅授權待完成驗證介面，不屬於瀏覽器會話。挑戰有效期為兩分鐘，僅可使用一次，重啟後失效。程序最多保留 4,096 個挑戰，每個賬號最多八個。

Passkey 登入、二次驗證和註冊會在操作按鈕上顯示倒計時。每次系統驗證提示最多等待 60
秒，若伺服器要求更短的時間則採用該時間。
超時會取消提示並結束本次登入，包括待完成的二次驗證挑戰。遲到的憑據會被丟棄。請重新開始登入以重試。離開頁面也會取消未完成的提示。取消、憑據不可用或被拒絕、環境不支援或不安全、重複註冊以及無法滿足驗證要求等情況均顯示本地化提示，不會暴露瀏覽器異常。

## 配置驗證器

在“驗證器應用”旁選擇“設定”。掃描二維碼，或手動輸入顯示的金鑰，引數為基於時間、SHA-1、六位數字、30 秒週期。二維碼由 RenoP
本地生成，配置內容不會發送至外部二維碼服務。請在兩分鐘內輸入驗證器中的驗證碼確認。未確認的配置不會改變登入策略。

驗證碼遵循 [RFC 6238](https://www.rfc-editor.org/info/rfc6238/)
，接受伺服器時間前後各一個週期。請保持伺服器與裝置時鐘同步。成功使用過的週期不可重用，包括配置確認時使用的驗證碼。必要時請等待下一個驗證碼。賬號在五分鐘視窗內累計五次驗證碼驗證失敗後，該視窗結束前不再接受驗證碼嘗試。重新申請登入挑戰不會重置此限制。

## 將 Passkey 用作二次驗證

啟用“將 Passkey 用作二次驗證”前，需先在賬號中註冊 Passkey，並保留密碼登入或已繫結第三方賬號作為初次登入方式。RenoP
會阻止停用最後一種初次登入方式，也會阻止在此選項啟用時刪除最後一個二次驗證 Passkey。移除最後一個 Passkey
前，請先關閉此選項。二次驗證斷言要求 WebAuthn 使用者驗證。

## 驗證 API

以下登入和驗證器配置的 JSON 請求要求 `Content-Type: application/json`，正文限制為 4,096 位元組。
安全設定修改需要當前瀏覽器 Cookie。未啟用 MFA 時，需在兩分鐘內重新登入；較舊會話返回 `MFA_REAUTH_REQUIRED`。
啟用 MFA 時，每次修改都必須重新通過二次驗證。設定修改成功會撤銷其他瀏覽器會話。
安全響應包含 `totp_enabled` 和 `passkey_second_factor`，不會包含驗證器金鑰。

啟用 MFA 後，API 令牌變更，以及移除驗證器、Passkey、繫結賬號或簽名金鑰，均要求一次性驗證證明。
將二進位制 `SecurityVerificationRequest` 傳送至 `POST /api/auth/profile/security/verify`，
繫結目標方法、路徑和原始請求位元組。二次驗證 Passkey 通過 `POST /api/auth/profile/security/passkey/begin` 開始，
TOTP 使用當前尚未使用的驗證碼。將返回的 `verification_id` 放入 `X-Renop-Security-Verification` 後重試原請求。
證明綁定當前瀏覽器會話和賬號安全狀態，一分鐘後失效，不可重複使用。
未提供有效證明時返回 HTTP 428 和 `SECURITY_VERIFICATION_REQUIRED`。

| 方法   | 路徑                                 | JSON 正文或結果                                                         |
|--------|--------------------------------------|-------------------------------------------------------------------------|
| GET    | `/api/auth/mfa`                      | `{totp,passkey,expires_at}`                                             |
| DELETE | `/api/auth/mfa`                      | `204`                                                                   |
| POST   | `/api/auth/mfa/totp`                 | `{"code":"012345"}`                                                     |
| POST   | `/api/auth/mfa/passkey/begin`        | `{}` → `{options}`                                                      |
| POST   | `/api/auth/mfa/passkey/finish`       | `{credential}` → session                                                |
| POST   | `/api/auth/profile/mfa/totp/begin`   | `{}` → `{id,secret,uri,qr,expires_at}`                                  |
| POST   | `/api/auth/profile/mfa/totp/confirm` | `{"id":"setup-id","code":"012345"}` → security                          |
| PUT    | `/api/auth/profile/mfa`              | `{"passkey_second_factor":true}` 或 `{"totp_enabled":false}` → security |

```json
{"totp_enabled":true,"passkey_second_factor":true}
```

請勿將驗證碼、二維碼、配置金鑰或挑戰 Cookie 放入 URL、日誌或瀏覽器儲存。驗證錯誤使用 `MFA_INVALID`，服務故障使用
`MFA_UNAVAILABLE`，單獨使用二次驗證 Passkey 登入返回 `MFA_PRIMARY_REQUIRED`。驗證成功後回傳二進位 Protobuf
`SessionDetails`（`application/x-protobuf`），並設定正常的 HttpOnly 瀏覽器工作階段 Cookie。
請求本文使用 JSON，不代表成功的工作階段回應也使用 JSON。

## 恢復與運維

使用四個未使用的離線恢復程式碼，會在同一事務中重置密碼、移除驗證器、關閉 Passkey 二次驗證模式並撤銷全部瀏覽器會話。
已註冊的 Passkey 仍保留繫結，可重新用於初次登入。
通過郵件重置密碼會保留二次驗證設定。
請妥善儲存離線恢復程式碼，並在恢復賬號後重新配置二次驗證。

啟用任意二次驗證的賬號，須為包管理客戶端和自動化使用 API 令牌。
協議認證入口會拒絕賬號密碼。
現有的限權令牌和遷移後的上傳令牌繼續遵循各自許可權。
關閉二次驗證後，若密碼登入仍啟用，協議入口恢復接受密碼。

RenoP 在啟動時於配置頂層建立私有 `mfa_encryption_key`。
驗證器金鑰使用 AES-GCM 加密，並繫結不可變使用者 ID。
該加密金鑰不會出現在設定響應中。
備份時請同時儲存配置和資料庫，遷移例項時保留此金鑰。
丟失金鑰會導致驗證器無法驗證，可使用離線恢復程式碼恢復訪問。

啟用二次驗證後，修改密碼必須提供已配置的 TOTP 驗證碼或二次驗證 Passkey。
啟用發件服務時也可向當前主郵箱傳送驗證碼。
`PUT /api/auth/profile/password` 接收二進位制 `UpdatePasswordRequest`，
包含 `factor`（`totp`、`passkey`、`email`）及對應證明（`totp_code`、`challenge_id` 加 `passkey_credential`、或 `email_code`）。
Passkey 證明通過 `POST /api/auth/profile/password/passkey/begin` 開始，
綁定當前瀏覽器會話和憑據狀態，僅可使用一次。成功後撤銷其他會話。
