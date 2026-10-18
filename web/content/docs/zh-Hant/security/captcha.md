---
title: 安全驗證
order: 16
category: Security
description: 配置 CAPTCHA 服務商和網頁驗證範圍
---

# 安全驗證

## 服務商與範圍

在安全驗證設定頁配置 CAPTCHA。支援關閉、reCAPTCHA v2 選擇框、reCAPTCHA v2 隱形驗證、reCAPTCHA v3、Cloudflare
Turnstile、hCaptcha 和 Friendly Captcha v2，請使用對應服務商的站點金鑰與私鑰/API 金鑰。

密碼登入、註冊、手動郵件、建立全域性團隊、建立釋出域和建立包可分別開啟。若啟用了安全驗證，啟動第三方登入或 Passkey
登入前必須完成安全驗證並攜帶有效憑證。註冊驗證碼發件啟用手動郵件驗證時優先使用該範圍，否則使用註冊驗證。完成註冊是另一個受保護操作。

驗證面向網頁互動和匿名操作。已驗證的 API 令牌、協議密碼憑據豁免，服務端按真實憑據判斷，不依賴 User-Agent。Maven
網頁上傳和分片初始化會檢查是否建立新的目錄包。已有包和授權自動釋出繼續遵守原有許可權。

私鑰不回顯。服務商與站點金鑰不變時留空可保留私鑰。更改其中任意一項（包括關閉）會清除舊私鑰。reCAPTCHA v3 預設最低分數為
0.5。在伺服器域名與服務商控制台中允許實際站點域名。Friendly Captcha 可選全球或歐盟介面。

reCAPTCHA 和 Turnstile 會校驗主機名。hCaptcha 的主機名欄位僅用於統計，因此通過預期站點金鑰校驗。Friendly Captcha
校驗站點金鑰，並在服務商返回來源時校驗來源。

```yaml
captcha:
  provider: turnstile
  site_key: YOUR_SITE_KEY
  secret_key: YOUR_SECRET_KEY
  min_score: 0.5
  friendly_region: global
  scopes:
    password_login: true
    registration: true
    manual_mail: true
    super_team_create: false
    domain_create: false
    package_create: false
```

## 瀏覽器驗證

僅在 Cookie 偏好允許可選驗證服務後，才在獨立驗證框架內載入第三方程式碼。取消、離開頁面和撤回同意都會移除框架。必須通過服務商服務端校驗，錯誤、低分、操作不匹配或域名不匹配均拒絕。

只有服務端在操作開始前明確返回需要 CAPTCHA 時，瀏覽器才重試一次。網路錯誤、郵件提交結果不明和其他錯誤不會自動重放操作。

## API 約定

`GET /api/captcha` 返回公開設定並寫入必要的 HttpOnly 隨機值 Cookie。`POST /api/captcha/verify` 接收 JSON 欄位 `scope`、
`provider`、`site_key` 和 `response`。驗證響應值最多 16 KiB，JSON 請求體最多 32 KiB。成功返回一次性 `proof`，有效期為 120 秒。

重試受保護操作時，在 `X-Renop-Captcha` 請求頭或通過 query 引數（`captcha` / `proof`）中提供證明並攜帶同一瀏覽器
Cookie。證明綁定範圍、瀏覽器會話和當前服務商配置。缺少證明返回
`428`，附帶 `X-Renop-Error-Code: captcha_required` 和 `X-Renop-Captcha-Scope`。無效或重複使用返回 `400`。服務商故障返回
`503`。

`GET /api/settings/captcha` 和 `PUT /api/settings/captcha` 要求設定管理許可權，採用 JSON。響應不返回私鑰。設定立即生效，私有配置變化會使未使用的證明失效。

[reCAPTCHA](https://developers.google.com/recaptcha/docs/verify) · [reCAPTCHA v3](https://developers.google.com/recaptcha/docs/v3) · [Turnstile](https://developers.cloudflare.com/turnstile/get-started/server-side-validation/) · [hCaptcha](https://docs.hcaptcha.com/) · [Friendly Captcha](https://developer.friendlycaptcha.com/docs/v2/getting-started/verify)
