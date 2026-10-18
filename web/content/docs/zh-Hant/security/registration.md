---
title: 賬號註冊
order: 6
category: 安全
description: 啟用註冊、郵箱確認和 GitHub 賬號建立
---

# 賬號註冊

## 註冊設定

註冊預設關閉。管理員可在服務設定中啟用。關閉後，`/account/register` 和註冊操作返回 `404`，公開狀態介面仍然可用。以下為頂層配置的預設值：

```yaml
registration:
  enabled: false
  default_permissions: [base]
  ip_limit: 1
  ip_interval: {value: 3, unit: week}
  provider_cooldown: {value: 12, unit: hour}
```

**預設許可權組**設定決定建立賬戶時授予的系統和倉庫許可權，第三方註冊同樣適用。預設值為 `default_permissions: [base]`
。修改此項不影響已有賬戶。舊設定客戶端省略 `default_permissions` 時保留當前配置。

僅成功註冊扣減 IP 配額。預設每個 IP 三週可註冊一個賬號，週期從首次成功註冊開始。等價的 IPv4 和 IPv6
寫法共用限額。登出賬號不會恢復此額度。限額在重啟後保留。賬號數量必須為 1–10,000，週期必須為正數，單位為 `minute`、`hour`、
`day`、`week` 或 `month`，最長 365 天。一個月按 30 天計算。

## 建立賬號

從登入頁開啟註冊頁面。使用者名稱為 4–18 個 ASCII 字母、數字或下劃線，並以小寫儲存。暱稱可選，最多 36 個 Unicode 字元。密碼必填，長度為
6–72 個 UTF-8 位元組。

啟用郵件服務時，必須填寫郵箱及收到的八位驗證碼。驗證碼十分鐘內有效，最多允許輸錯五次。確認時需使用同一瀏覽器和 IP
地址。郵件使用現有序列佇列、收件人策略、配額和限速，頁面顯示傳送狀態。未啟用郵件服務時，郵箱可選。成功後使用新憑據登入。啟用郵件服務時還會排隊傳送註冊成功通知。

## 通過 GitHub 註冊

未繫結本地賬號的 GitHub 登入會進入確認頁面。RenoP 請求 `read:user read:org user:email`，選擇已驗證的真實聯絡郵箱，排除
no-reply 地址，無需再輸入郵箱驗證碼。授權通過十分鐘有效的 HttpOnly Cookie 繫結發起操作的瀏覽器，每個回撥狀態僅可使用一次。

必須在十分鐘內確認並設定密碼，確認前不會建立可用賬號。超時後清除待確認的個人資料，並從到期時起限制同一 GitHub
身份再次發起註冊，預設冷卻時間十二小時。可選擇匯入使用者名稱、暱稱和頭像。本地名稱限制仍適用，使用者名稱不可用時須手動填寫。缺少可選資料或頭像超出大小、配額限制，不影響註冊。

## 註冊 API

公開 JSON 請求要求 `Content-Type: application/json`，請求體最多 4,096 位元組。確認還需瀏覽器的 HttpOnly 註冊
Cookie。不要在瀏覽器儲存中儲存密碼、驗證碼或郵件查詢憑據。

- `GET /api/auth/registration/status`: 讀取可用狀態及郵箱要求.
- `GET /api/auth/registration/pending`: 讀取當前瀏覽器的待確認註冊.
- `POST /api/auth/registration/code`: 排隊傳送驗證碼。返回 `202` 和私有郵件回執.
- `POST /api/auth/registration`: 確認註冊.
- `GET /api/settings/registration`, `PUT /api/settings/registration`: 讀取或更新註冊設定（管理員）.

```json
{
  "username": "new_user",
  "nickname": "New User",
  "email": "user@example.com",
  "password": "a unique long password",
  "code": "12345678"
}
```

確認 GitHub 註冊時使用 `provider: "github"`，保留已驗證郵箱並省略 `code`。設定 `import_avatar` 為 `true` 可請求匯入頭像。成功返回
`201`，包含 `username` 和 `avatar_imported`，不會建立登入會話。衝突返回 `409`，確認無效或到期返回 `400`，IP 額度耗盡或第三方冷卻期返回
`429`。賬號、郵箱、第三方繫結、IP 計數和確認憑據消費在同一事務內提交。

其他已配置的服務遵循[第三方註冊規則](./oauth-login.md)：傳送驗證碼和最終確認時都須填寫對應的服務 ID。第三方未提供郵箱或未驗證郵箱時，必須使用
RenoP 驗證碼，郵件不可用時無法完成此類註冊。已驗證的第三方郵箱無需再次收取驗證碼。
