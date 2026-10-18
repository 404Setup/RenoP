---
title: OAuth 授權伺服器
description: 用戶端註冊、審核、瀏覽器同意、PKCE 與身分授權撤銷。
category: API
order: 90
---

# OAuth 授權伺服器

## 設定與審核

此功能與第三方登入分開。管理員在 **OAuth 應用程式** 中啟用服務並設定公開簽發者來源位址。
除本機回環開發位址外必須使用 HTTPS，預設關閉。
使用者提交名稱、說明、HTTPS 網站與隱私政策、精確回呼網址以及要求的權限範圍。
公開用戶端沒有密鑰；機密用戶端僅取得一次密鑰，且只能將其保存在伺服器端。
註冊與中繼資料修改均須管理員審核。申請中的新回呼位址及範圍不會生效。
編輯、審核、停用、刪除或輪替密鑰會使該應用程式現有的授權碼與存取權杖失效。

| 瀏覽器操作         | 端點                                                               |
|--------------------|--------------------------------------------------------------------|
| 服務狀態           | `GET /api/oauth/status`                                            |
| 自己的應用程式     | `GET /api/oauth/applications`                                      |
| 註冊               | `POST /api/oauth/applications`                                     |
| 提交中繼資料       | `PUT /api/oauth/applications/{id}`                                 |
| 審核或生命週期操作 | `POST /api/oauth/applications/{id}/actions`                        |
| 準備同意請求       | `GET /api/oauth/authorization`                                     |
| 回答同意請求       | `POST /api/oauth/consent`                                          |
| 自己的授權         | `GET /api/oauth/grants`                                            |
| 撤銷授權           | `DELETE /api/oauth/grants/{id}`                                    |
| 管理員設定         | `GET /api/settings/oauth-server`, `PUT /api/settings/oauth-server` |

瀏覽器操作使用二進位 `application/x-protobuf` 與工作階段 Cookie，不接受 API 權杖或密碼。
啟用 MFA 後，應用程式變更與設定修改使用現有的單次安全驗證流程。
審核綁定目前應用程式修訂號，並重新檢查審核人的即時權限。

## 協定與同意

探索端點是 `GET /.well-known/oauth-authorization-server`。透過 `GET /oauth/authorize` 發起請求，提供 `response_type=code`、
已註冊的 `client_id`、精確的 `redirect_uri`、`scope`、非空且不可預測的 `state`、`code_challenge` 與
`code_challenge_method=S256`。禁止回呼片段、萬用字元比對及重複參數。
瀏覽器先在本地登入，然後顯示已核准的應用程式、隱私連結、精確目的位址及要求的資訊。
同意請求五分鐘後過期，綁定該瀏覽器工作階段且只能回答一次。拒絕時傳回
`error=access_denied`。接收回呼後必須核對 `state` 與 `iss`，再接受授權碼。

在 `POST /oauth/token` 用表單編碼與原始 PKCE 驗證值交換兩分鐘有效的授權碼：

```sh
curl --request POST "$RENOP_URL/oauth/token" \
  --data-urlencode "grant_type=authorization_code" \
  --data-urlencode "client_id=$CLIENT_ID" \
  --data-urlencode "code=$CODE" \
  --data-urlencode "redirect_uri=$REDIRECT_URI" \
  --data-urlencode "code_verifier=$CODE_VERIFIER"
```

機密用戶端還須採用 `client_secret_basic` 或 `client_secret_post` 驗證，不可同時傳送兩種方式。
存取權杖有效期為十五分鐘。`GET /oauth/userinfo` 僅接受其 Bearer 授權標頭。
成對的 `sub` 因用戶端而異。`profile` 僅分享使用者名稱與顯示名稱；`email` 在可用時分享
已驗證的主要電子郵件。角色、儲存庫權限、外部服務授權及憑證均不會被分享。
這是 OAuth 授權碼服務而非 OpenID Connect：不提供身分權杖、隱含或密碼授權、更新權杖。

## 撤銷與界限

`POST /oauth/revoke` 使用表單編碼、權杖及相同的用戶端驗證。未知或已撤銷的
權杖也傳回成功，不洩漏歸屬。有效授權碼重播會撤銷該碼已簽發的存取權杖。
帳號安全變更、有效封禁、註銷、過期及應用程式擁有者被封禁皆會使存取失效。
關閉服務或更改簽發者同樣會撤銷舊授權；重新啟用不會恢復它們。
公開協定端點允許不攜帶瀏覽器憑證的 CORS；瀏覽器管理介面仍遵循執行個體來源策略。
每個帳號最多註冊 32 個應用程式，執行個體最多接納 2,048 個。同意、授權碼及權杖記錄分別具有
帳號與全域上限、過期清理及有界網路准入。憑證不會寫入日誌。
