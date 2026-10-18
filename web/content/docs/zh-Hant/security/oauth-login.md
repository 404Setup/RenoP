---
title: 第三方登入
order: 7
category: 安全
description: 配置 Microsoft、Google、GitLab、Cloudflare、Stack Exchange 和自定義 OAuth 服務
---

# 第三方登入

## 配置服務

在管理員設定中開啟 **第三方登入**，統一配置 GitHub 和其他服務。GitHub 是內建條目，固定 ID 為 `github`，可在此啟用或關閉。還可新增最多
12 個其他客戶端，ID 最長 32 個字元，以小寫字母開頭，可包含小寫字母、數字、下劃線和連字元。已儲存的 ID 用於識別現有繫結，不可編輯。每個賬號支援一個
GitHub 繫結和最多 12 個其他服務繫結。

為保持相容，GitHub 繼續使用 `server.github_oauth` 和回撥 `/api/auth/github/callback`。現有配置和繫結自動顯示在統一介面中。客戶端
ID 最長 128 位元組，金鑰最長 512 位元組。只有客戶端 ID 不變時，空白金鑰才保留原值。GitHub 使用者與組織授權、已驗證郵箱及手動同步頭像功能繼續可用。

下文的服務配置與協議細節描述其他 OAuth 客戶端。GitHub 保留現有授權流程和相容回撥。

向服務提供商註冊 Web 應用，並允許完整回撥地址 `https://renop.example/api/auth/oauth/<provider-id>/callback`。OAuth
端點及回撥必須使用 HTTPS，開發時的 HTTP 迴環地址除外。儲存的配置立即用於新的授權。配置變更會使正在進行的授權失效。

| 預設            | 應用設定與選項                                                                                                                                                                                                                                                                                                                                        | 郵箱處理                                                                                                                 |
|-----------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|--------------------------------------------------------------------------------------------------------------------------|
| `microsoft`     | [Microsoft 標識平臺](https://learn.microsoft.com/en-us/entra/identity-platform/v2-protocols-oidc)，`tenant` 可為 `common`、`organizations`、`consumers` 或 Entra 租戶 UUID，並須與應用支援的賬號型別一致。預設授權範圍為 `openid profile email`。                                                                                                     | [UserInfo](https://learn.microsoft.com/en-us/entra/identity-platform/userinfo) 不宣告郵箱已驗證，必須使用 RenoP 驗證碼。 |
| `google`        | [Google OpenID Connect](https://developers.google.com/identity/openid-connect/openid-connect)，預設授權範圍為 `openid profile email`。                                                                                                                                                                                                                | 只有 `email_verified` 為布林值 `true` 時，才將地址視為已驗證。                                                           |
| `gitlab`        | [GitLab OpenID Connect](https://docs.gitlab.com/integration/openid_connect_provider/)，`base_url` 預設為 `https://gitlab.com`，也可指定自託管例項。預設授權範圍為 `openid profile email`。                                                                                                                                                            | 未返回已驗證的聯絡郵箱時，必須使用驗證碼。                                                                               |
| `cloudflare`    | [建立 OAuth 客戶端](https://developers.cloudflare.com/fundamentals/oauth/create-an-oauth-client/)並[完成整合](https://developers.cloudflare.com/fundamentals/oauth/integrate-with-cloudflare/)，通過 `/oauth2/userinfo` 介面提供穩定的使用者標識（`sub`）。私有客戶端僅允許所屬 Cloudflare 賬號的成員使用，公開客戶端需要通過 Cloudflare 的域名驗證。 | 若授權範圍中包含 `user-details.read`，自動檢索已驗證郵箱，否則使用 RenoP 驗證碼。                                        |
| `stackexchange` | 註冊 [Stack Apps 應用](https://stackapps.com/help/api-authentication)，填寫客戶端憑據和 API 金鑰，選擇 `site`，預設為 `stackoverflow`。RenoP 使用帶 PKCE 的[授權碼流程](https://api.stackexchange.com/docs/authentication)，並以網路級 `account_id` 作為身份。                                                                                        | 不提供聯絡郵箱，必須使用 RenoP 驗證碼。                                                                                  |
| `custom`        | 配置授權、令牌和使用者資訊 URL，以及 JSON 欄位路徑。使用 OpenID Connect 時，還需配置簽發者和 JWKS。                                                                                                                                                                                                                                                   | 只有郵箱欄位及其驗證欄位均已對映，且驗證值為布林值 `true` 時才可信，否則必須使用驗證碼。                                 |

Microsoft 根據租戶和應用註冊設定支援個人賬號與 Entra ID 賬號。Cloudflare 和 Stack Exchange
無需填寫虛構的郵箱對映。如果需要允許這類使用者註冊，請先啟用[郵件傳送](../configuration/mail.md)。

## 服務接入指引

### GitHub

訪問 GitHub 並進入 **Settings** -> **Developer settings** -> **OAuth Apps**，點選 **New OAuth App**（或使用組織下的
Developer settings）。

填寫應用資訊：

- **Application name**：輸入應用名稱（例如 `RenoP`）。
- **Homepage URL**：輸入 RenoP 例項根地址（例如 `https://renop.example`）。
- **Authorization callback URL**：輸入 GitHub 專用回撥地址 `https://renop.example/api/auth/github/callback`。注意 GitHub
  使用固定的專屬路徑，而非普通 OAuth 的子路徑。

註冊完成後，生成並複製 **Client Secret**，同時記錄 **Client ID**。在 RenoP 管理員設定的 **第三方登入**中，開啟內建的
**GitHub** 項，填入憑據，儲存並啟用。

### Microsoft Entra ID

登入 Microsoft Entra 管理中心或 Azure 門戶，進入 **標識** -> **應用程式** -> **應用註冊**，點選 **新註冊**。

填寫註冊資訊：

- **名稱**：應用名稱（例如 `RenoP`）。
- **受支援的帳戶型別**：
    - 允許任何 Microsoft 個人賬號及工作/學校組織賬號：選擇“任何組織目錄中的帳戶和個人 Microsoft 帳戶”，並在 RenoP 中配置
      `tenant: common`。
    - 僅允許工作或學校組織賬號：選擇“任何組織目錄中的帳戶”，並在 RenoP 中配置 `tenant: organizations`。
    - 僅允許個人賬號：選擇“僅限個人 Microsoft 帳戶”，並在 RenoP 中配置 `tenant: consumers`。
    - 僅限當前組織：選擇“僅此組織目錄中的帳戶”，並在 RenoP 中將 `tenant` 設定為當前目錄（租戶）ID。
- **重定向 URI**：平臺選擇“Web”，輸入 `https://renop.example/api/auth/oauth/microsoft/callback`。

在 **證書和密碼** 中新增客戶端密碼並立即複製其 **值**（Value）。在 **API 許可權** 中確保具有 `User.Read` 委託許可權，且
OpenID
範圍包含 `openid`、`profile` 與 `email`。在 RenoP 中新增型別為 `microsoft` 的服務，填入 Client ID、Client Secret 及 Tenant。

### Google Cloud

訪問 Google Cloud 控制台，進入 **API 和服務** -> **憑據**。

若尚未配置 **OAuth 同意螢幕**：

- 使用者型別選擇 **外部**（或組織內部），填寫應用資訊並新增許可權範圍 `openid`、`.../auth/userinfo.email` 與
  `.../auth/userinfo.profile`。

在 **憑據** 頁面點選 **建立憑據** -> **OAuth 客戶端 ID**：

- **應用型別**：Web 應用。
- **已獲授權的重定向 URI**：新增 `https://renop.example/api/auth/oauth/google/callback`。

儲存並複製 **客戶端 ID** 與 **客戶端金鑰**。在 RenoP 中新增型別為 `google` 的服務，填入 Client ID 與 Client Secret（預設授權範圍為
`openid profile email`）。

### GitLab

在 GitLab.com 或自建 GitLab 例項中建立應用：

- 例項全域性配置： **Admin Area** -> **Applications**。
- 使用者個人配置： **User Settings** -> **Applications**。
- 群組配置：群組 **Settings** -> **Applications**。

填寫應用引數：

- **Name**：應用名稱。
- **Redirect URI**：`https://renop.example/api/auth/oauth/gitlab/callback`。
- **Confidential**：保持勾選。
- **Scopes**：勾選 `openid`、`profile`、`email` 以及 `read_user`。

儲存後記錄 **Application ID**（Client ID）和 **Secret**。在 RenoP 中新增型別為 `gitlab` 的服務，自建例項需填寫完整的
`base_url`（例如 `https://gitlab.example.com`）。

### Cloudflare

在 Cloudflare 控制台中進入 **管理帳戶** -> **OAuth 客戶端**（Manage Account -> OAuth clients）。

點選 **建立客戶端**（Create client）並填寫應用與協議引數：

- **Client name**：輸入客戶端名稱（例如 `RenoP`）。
- **Response type**：響應型別支援 Token、ID Token 與 Code（多選）， **必須勾選 `Code`**（RenoP 使用基於授權碼的 OAuth 2.0 流程）。
- **Grant type**：授權型別支援 Authorization Code 與 Refresh Token（多選）， **必須勾選 `Authorization Code`**。
- **Redirect URLs**：輸入 RenoP 對應的完整回撥地址，例如
  `https://renop.example/api/auth/oauth/cloudflare/callback`（若自定義了服務 ID，請將 `cloudflare` 替換為實際 ID）。
- **Client URL**（可選）：可填寫 RenoP 例項主頁（例如 `https://renop.example`）。若後續需要將應用提升為公開（Public）客戶端，必須填寫此項並按要求新增
  DNS TXT 記錄完成域名驗證。若僅供當前 Cloudflare 賬號成員私有使用則可選。
- **Token authentication method**：令牌身份驗證方法（三選一，需與 RenoP 中的配置保持一致）：
    - **Client Secret POST**（預設與推薦）：客戶端在令牌兌換請求體中傳送 Client Secret。在 RenoP 中令牌認證方式預設為
      `client_secret_post`。
    - **Client Secret Basic**：客戶端通過 HTTP Basic 認證標頭髮送 Client Secret。若 Cloudflare 客戶端選擇了此項，需在 RenoP
      中將令牌認證方式對應設為
      `client_secret_basic`。RenoP 同時內建自動協商機制，當因方式不匹配收到 HTTP 401 時會自動嘗試對應方式。
    - **PKCE**：公共客戶端模式，無需客戶端金鑰。在 RenoP 中將令牌認證方式設為 `none`，此時無需配置客戶端金鑰。
- **Post-logout redirect URLs**（可選）：登出後重定向地址，例如 `https://renop.example`。
- **Allowed CORS origins**（可選）：允許跨域訪問的來源地址。由於 RenoP 授權碼兌換由服務端發起，通常可保持留空。

點選 **Continue** 並配置許可權範圍（Scopes）：

- 選擇客戶端所需的 API 許可權（至少勾選一項，如 `User Details: Read`）。
- **授權範圍說明**：在 RenoP 管理設定的 **授權範圍**（Scopes）中，可保持留空或填入在 Cloudflare 中勾選的 API
  許可權（支援空格或逗號分隔，例如
  `memberships.read, user-details.read, offline_access, openid`）。
- **郵箱與使用者資訊自動同步**：若許可權中包含了 `user-details.read`，RenoP 會在登入與註冊時自動呼叫 Cloudflare API（
  `/client/v4/user`）獲取使用者的已驗證主郵箱及使用者名稱，無需手動輸入郵件驗證碼。若未授予該許可權，新使用者通過
  `/oauth2/userinfo`
  提供的穩定主體標識（`sub`）登入，並需通過 RenoP 郵件驗證碼完成驗證。

建立後記錄 **Client ID**，以及彈窗中僅展示一次的 **Client Secret**（若使用 Client Secret POST 或 Client Secret Basic。注意必須為
OAuth 客戶端建立時生成的 Client Secret，切勿填入 Cloudflare API Token 或 Global API Key）。在 RenoP 中新增型別為
`cloudflare` 的服務，填入 Client ID、Client Secret（若有）並匹配令牌認證方式（預設為 `client_secret_post`）。系統會自動去除首尾多餘空格。

### Stack Exchange

訪問 Stack Apps 註冊頁面（`https://stackapps.com/apps/oauth/register`）。

填寫註冊資訊：

- **Application Name**：應用名稱。
- **OAuth Domain**：RenoP 例項所在主機域名（例如 `renop.example`，不含協議與埠）。
- **Enable Client Side Flow**：保持未選中。

提交後記錄 **Client Id**、 **Client Secret** 以及 **Key**（呼叫 API 和配額所需的 API 金鑰）。在 RenoP 中新增型別為
`stackexchange` 的服務，填入 Client ID、Client Secret 與 API Key。站點 `site` 預設可使用 `stackoverflow`。

### 自定義服務

對於 Keycloak、Authentik、Authelia、Casdoor 或 Dex 等標準 OpenID Connect / OAuth 2.0 服務，選擇型別 `custom`。

配置主要端點：

- **授權 URL**：使用者重定向授權端點。
- **令牌 URL**：授權碼兌換令牌端點。
- **使用者資訊 URL**：獲取使用者屬性的端點。
- **簽發者** 與 **JWKS URL**：啟用 OIDC 簽名驗證時填寫。
- **授權範圍**：空格分隔的 Scope 列表（如 `openid profile email`）。
- **客戶端認證方式**：根據提供商要求選擇 `client_secret_post` 或 `client_secret_basic`。

配置宣告對映：

- `subject`：穩定唯一使用者標識的 JSON 路徑（如 `sub` 或 `id`）。
- `username` 與 `name`：使用者名稱和暱稱路徑。
- `email` 與 `email_verified`：郵箱地址及布林驗證標記路徑。

## 配置與憑據

其他服務儲存在 `server.oauth_providers` 中。以下示例在替換憑據之前保持客戶端停用：

```yaml
server:
  oauth_providers:
    - id: microsoft
      type: microsoft
      name: Microsoft
      enabled: false
      client_id: ""
      client_secret: ""
      callback_url: https://renop.example/api/auth/oauth/microsoft/callback
      tenant: common
    - id: example
      type: custom
      name: Example Identity
      enabled: false
      client_id: ""
      client_secret: ""
      callback_url: https://renop.example/api/auth/oauth/example/callback
      authorize_url: https://identity.example/authorize
      token_url: https://identity.example/token
      userinfo_url: https://identity.example/userinfo
      scopes: ""
      token_auth: client_secret_post
      disable_pkce: false
      claims:
        subject: user.id
        username: user.username
        name: user.name
        email: user.email
        email_verified: user.email_verified
        avatar: user.picture
```

`name` 最長 80 個 UTF-8 位元組，`client_id` 最長 512 位元組，金鑰和 API 金鑰最長 4,096 位元組。`scopes` 是空格分隔的字串，最長
1,024 位元組。端點 URL 最長 2,048 位元組。內建預設提供官方端點和欄位對映。其他結構應使用 `custom`。

自定義 `claims` 通過點分隔的 JSON 路徑和數字陣列下標選擇標量值，例如 `user.id` 或 `items.0.id`，路徑最長 128 個字元。
`subject` 必須是服務提供商的穩定標識，不得以姓名或郵箱代替身份。數字標識保留完整精度。可省略可選的資料欄位。字串 `"true"`
不會使郵箱通過驗證。

自定義 `token_auth` 可為 `client_secret_post`、`client_secret_basic` 或 `none`。預設啟用 PKCE S256。只有已配置客戶端金鑰的自定義服務才能設定
`disable_pkce: true`。使用 OpenID Connect 時，同時填寫 `issuer`、`jwks_url`，並在 `scopes` 中包含 `openid`。此時 RenoP 會要求並驗證
ID 令牌。僅使用 OAuth 的自定義客戶端以經認證的使用者資訊響應作為身份依據。

僅使用 OAuth 的自定義客戶端會將身份欄位路徑納入繫結的身份邊界。修改該欄位後需要重新關聯賬號。如果從提交 `26a1c1a`
開始啟用了這類客戶端，更新到此隔離規則後也需要重新關聯。OIDC 客戶端繼續使用經過驗證的 ID 令牌使用者標識。Cloudflare 使用
`sub` 作為身分，預設不提供照片或個人資料信箱匯入操作。若 `user-details.read` 允許成功取得
已驗證信箱，註冊可使用該地址，不需 RenoP 驗證碼；否則須手動填寫帳號資料並透過 RenoP 郵件驗證碼確認。

讀取設定時會返回 `client_secret_configured` 和 `api_key_configured`，但金鑰值為空。只有 ID、服務型別、客戶端 ID
和令牌端點均未變化時，空值寫入才會保留已儲存憑據。`clear_client_secret` 和 `clear_api_key`
可明確刪除憑據。更換客戶端或端點後必須重新填寫。移除服務會停止新的授權，但保留賬號繫結供使用者自行解綁。

## 註冊與賬號操作

尚未繫結的第三方身份登入時會進入[賬號註冊](./registration.md)。使用者確認並設定密碼之前，不會建立賬號或登入會話。所有服務都遵守十分鐘確認期限、第三方註冊冷卻期、IP
配額、收件人規則、本地使用者名稱和暱稱限制，以及頭像配額。系統不會因郵箱相同而自動選擇或合併現有賬號。

待確認響應包含 `provider`、`provider_name`、`email_required`、`mail_enabled` 和 `avatar_available`。當 `email_required` 為
true 時，即使服務返回了未驗證的建議地址，使用者仍須填寫並驗證郵箱。向註冊驗證碼端點同時傳送 `provider` 和 `email`
。最終確認仍須使用相同服務 ID，並包含收到的 `code`。重新發送驗證碼不會延長原確認期限，也不會重置錯誤次數。郵件不可用時，需要驗證郵箱的服務無法完成註冊。

服務返回已驗證地址時，確認期間該地址固定，無需驗證碼。匯入使用者名稱、暱稱和頭像是可選操作。缺少頭像或頭像超限不會取消註冊。名稱仍須滿足例項限制，重名時必須手動修改使用者名稱。

在個人資料編輯頁面，可以繫結或重新整理服務、匯入頭像、使用最新驗證的郵箱，或解除繫結。郵箱驗證必須重新授權，不會改變登入繫結。沒有郵箱驗證欄位的服務不會顯示此操作。匯入頭像要求所選第三方身份已綁定當前賬號。解綁前，伺服器確保另有一種主要登入方式可用。[二次驗證](./two-step-verification.md)
、封禁和永久登出同樣適用於第三方登入。

## API

| 方法   | 路徑                                 | 約定                                                                                |
|--------|--------------------------------------|-------------------------------------------------------------------------------------|
| GET    | `/api/auth/oauth/providers`          | 公開返回已配置服務的 ID 和名稱                                                      |
| GET    | `/api/auth/oauth/:provider/start`    | `intent=login`、`register`、`link`、`email` 或 `avatar`，可選本地路徑 `return_to`   |
| GET    | `/api/auth/oauth/:provider/callback` | 一次性授權碼和與瀏覽器繫結的狀態                                                    |
| GET    | `/api/auth/profile/oauth`            | 私有繫結狀態、顯示名稱、授權時間和允許的操作                                        |
| DELETE | `/api/auth/profile/oauth/:provider`  | 解綁返回 `204`，移除最後登入方式時返回 `409` 和 `oauth_last_login_method`           |
| GET    | `/api/settings/oauth-providers`      | 管理員讀取 `providers` 和 `presets`，不含金鑰                                       |
| PUT    | `/api/settings/oauth-providers`      | 二進位制 protobuf `OAuthSettings`: `providers`, `replace_providers: true`， 128 KiB |

個人資料操作需要當前瀏覽器會話。回撥在 `oauth` 中返回穩定的結果標識，在 `provider` 中返回服務 ID。SPA
翻譯提示後移除這些引數。失敗時不會顯示原始服務響應。會話登入方式為 `oauth:<provider-id>`，可附加 `+totp` 或 `+passkey`。

## GitLab Maven 授權

最近一小時內的 GitLab.com 授權可自動驗證新建的 `io.gitlab.<namespace>` 域名。RenoP 接受賬號本人的名稱空間，以及 GitLab
群組所有者宣告中列出的頂層群組。公開群組的成員資格、子群組所有權和自託管 GitLab 身份，都不能授權父級或 GitLab.com
名稱空間。重新整理繫結可更新所有權證明。每個身份最多儲存 1,001 個名稱空間。原有公開個人簡介或群組描述驗證仍然可用。

## 安全與執行

OAuth 回撥使用十分鐘 HttpOnly Cookie、伺服器儲存的一次性狀態和 PKCE，最多保留 2,048 條外部授權狀態。配置變更使待處理回撥和註冊失效。OIDC
會驗證簽名、簽發者、受眾、使用者標識、nonce、時間範圍，以及提供時的令牌雜湊。支援 RS256 和 ES256 簽名。服務響應限制為 1
MiB，請求有明確超時，並遵循配置的出站代理。

RenoP 將穩定使用者標識與服務型別、客戶端、端點和已驗證簽發者確定的授權來源繫結，變更來源不會轉移現有繫結。瀏覽器登入使用的訪問令牌和重新整理令牌會由私有
`mfa_encryption_key` 加密並繫結到該會話，隨會話刪除，不會出現在公開會話、API 響應或日誌中。重啟時必須保留此金鑰。受保護註冊頭像仍僅在確認或過期前保留臨時加密令牌。

賬號登出會原子釋放全部第三方繫結。其他有效賬號可以繫結被釋放的身份，但原使用者名稱仍永久保留，郵箱仍佔用 14 天，行為記錄仍保留
30 天。延遲迴調或重新整理不能為已登出賬號重建繫結。

新的繫結提交前，第三方身份和取得的全部聯絡郵箱必須同時可用。身份被釋放不代表可以繞過其他賬號仍然保留的郵箱歸屬。驗證、移除和保留規則見[登入郵箱別名](./email-verification.md)。

## 第三方登出與撤銷

GitHub 應用令牌、Google、GitLab（含配置的自託管例項）、Cloudflare 和 Stack Exchange 內建支援登出撤銷。自定義客戶端或 Microsoft
僅在其授權服務公開 RFC 7009 端點時配置 `revocation_url`
。系統不會猜測端點，也不會呼叫面向整個平臺賬號的管理員登出操作。有的平臺即使只收到一個令牌，也會撤銷整個授權。此功能啟用前建立的會話需要重新登入，才能取得可撤銷的授權。

可選 `logout_url` 僅支援明確相容的服務端 POST/Bearer 登出端點，不是瀏覽器 end-session URL。
本地會話先撤銷，外部登出失敗不跳過令牌撤銷嘗試。`perms` 是有大小限制的服務商特定 JSON 物件，
不替代 `scopes`，也不能保證服務商支援。`reuse_authorization` 嘗試 OIDC 靜默登入，最多一次新的互動回退；
是否要求授權確認仍由服務商決定。

公開服務商列表與私有繫結狀態使用二進位制 protobuf，統一設定 API 使用 `OAuthSettings`，寫入必須包含
`replace_providers: true`
。簽名回撥格式見[認證 API](../api/authentication.md)。
