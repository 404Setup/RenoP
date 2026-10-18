---
title: 郵件 API 許可權
order: 7
category: 配置
description: 郵件服務商授權、已核對的 API 契約及接入要求
---

# 郵件 API 許可權

本文覆蓋[郵件傳送](mail.md)中的八類 API 服務商，並補充 SMTP OAuth。
介面地址和許可權名稱已於 2026-09-08 對照文中連結的官方資料核對。
RenoP 直接發起 HTTP 請求，無需安裝服務商 SDK。

## 許可權對照

為配置的發信身份授予傳送許可權，並按所用能力新增查詢許可權。
提交成功不代表投遞成功。查詢郵箱狀態的讀取許可權也可能讓憑據持有者訪問郵件內容。

| 服務商          | 傳送                                         | 狀態                                               | 配額 / 餘額                                               |
|-----------------|----------------------------------------------|----------------------------------------------------|-----------------------------------------------------------|
| Cloudflare      | 限定賬號的 Email Sending: Edit               | 首次響應                                           | RenoP 未接入對應查詢                                      |
| Microsoft Graph | `Mail.Send`                                  | 擴充套件屬性查詢需要 `Mail.Read`                   | 未接入對應查詢                                            |
| Amazon SES v2   | `ses:SendEmail`                              | `ses:GetMessageInsights`                           | `ses:GetAccount`，無餘額查詢                              |
| SendGrid        | `mail.send`                                  | `messages.read` 和 Email Activity 歷史記錄附加產品 | `user.credits.read`，無現金餘額查詢                       |
| Gmail           | `https://www.googleapis.com/auth/gmail.send` | `https://www.googleapis.com/auth/gmail.metadata`   | 無發信額度或餘額查詢                                      |
| 阿里雲郵件推送  | `dm:SingleSendMail`                          | —                                                  | `dm:DescAccountSummary`，可選 `bss:DescribeAcccount`      |
| 騰訊雲 SES      | `ses:SendEmail`                              | `ses:GetSendEmailStatus`                           | 可選 `finance:DescribeAccountBalance`，未接入發信額度查詢 |
| 飛書 / Lark     | `mail:user_mailbox.message:send`             | `mail:user_mailbox.message:readonly`               | 未接入對應查詢                                            |

OAuth 賬號還需要首次使用者授權。自動續期需要重新整理令牌。
RenoP 負責重新整理已儲存的憑據，郵件設定不提供互動式 OAuth 回撥。
請使用註冊應用的授權碼流程及準確登記的回撥地址取得重新整理令牌，並私密儲存。

## Cloudflare Email

為賬號啟用 Email Sending，接入發信域名並配置要求的 DNS 記錄。
建立限定該賬號的 **Email Sending: Edit** 令牌，填入 `api_key`，並設定所屬 `account_id`。
Email Routing 許可權不能代替對外發送許可權。域名和 DNS 配置許可權與執行時發信許可權分別管理。

RenoP 在 `https://api.cloudflare.com/client/v4` 下呼叫 `POST /accounts/{account_id}/email/sending/send`。
請求包含結構化地址及文本/HTML，讀取 `message_id`、`delivered`、`permanent_bounces`、`queued` 和 `suppressed_recipients`。
對於沒有可用單封郵件狀態查詢能力、且初始響應沒有明確投遞結果的服務商，成功提交後記錄為 `accepted` 並停止狀態輪詢，包括
Cloudflare
和阿里雲郵件推送。接受請求不代表已投遞。舊的 `queued_provider` 記錄顯示為 `accepted`，不會重試發件。
參見[配置和令牌許可權](https://developers.cloudflare.com/email-service/get-started/send-emails/)
及[傳送介面定義](https://developers.cloudflare.com/api/resources/email_sending/methods/send/)。

## Microsoft Graph

在郵箱所屬雲環境中註冊 Entra 應用。個人 Outlook.com 賬號使用委託授權。
Microsoft 365 組織可使用委託許可權或應用許可權。
委託模式申請 `Mail.Send Mail.Read offline_access`，儲存 `client_id`、適用的 `client_secret` 和 `refresh_token`，設定
`mailbox: me`。
全球雲中，相容的應用註冊可使用租戶 `common`。組織策略可能要求管理員批准。

應用模式需要經管理員同意的應用許可權 `Mail.Send` 和 `Mail.Read`。
設定真實租戶 ID、客戶端 ID、客戶端金鑰，以及目標 `mailbox` 使用者 ID 或郵箱地址。
RenoP 使用 `client_credentials`，請求所選 Graph 資源的 `/.default` 範圍。
應用令牌不能訪問 `/me`。請通過 Exchange 支援的應用訪問控制限定可訪問郵箱。

| 雲環境                                 | API 基址                                       | 令牌授權服務                        |
|----------------------------------------|------------------------------------------------|-------------------------------------|
| 全球 / Outlook.com / Microsoft 365 GCC | `https://graph.microsoft.com/v1.0`             | `https://login.microsoftonline.com` |
| 美國政府 L4 / GCC High                 | `https://graph.microsoft.us/v1.0`              | `https://login.microsoftonline.us`  |
| 美國政府 L5 / DoD                      | `https://dod-graph.microsoft.us/v1.0`          | `https://login.microsoftonline.us`  |
| 中國 / 世紀互聯                        | `https://microsoftgraph.chinacloudapi.cn/v1.0` | `https://login.chinacloudapi.cn`    |

發信呼叫 `POST /me/sendMail` 或 `POST /users/{mailbox}/sendMail`，使用配置的 `from` 地址並儲存已傳送副本。
狀態查詢按 RenoP 的跟蹤擴充套件屬性過濾“已傳送郵件”。`Mail.ReadBasic` 不包含這些屬性。
委託傳送其他郵箱的郵件還需要 `Mail.Send.Shared`、相應的共享讀取許可權及 Exchange Send As/Send on Behalf 許可權。直接訪問該郵箱還需要
Full Access。
HTTP 202 表示已接受。找到已儲存的郵件只表示 `sent`。
參見 [sendMail](https://learn.microsoft.com/en-us/graph/api/user-sendmail)、[擴充套件屬性許可權](https://learn.microsoft.com/en-us/graph/api/singlevaluelegacyextendedproperty-get?view=graph-rest-1.0)、
[共享傳送](https://learn.microsoft.com/en-us/graph/outlook-send-mail-from-other-user)
及[雲環境地址](https://learn.microsoft.com/en-us/graph/deployments)。

## Amazon SES

在所選區域驗證發信身份。向沙箱外地址發信時，需要先取得 SES 生產訪問許可權。
配置 IAM 訪問金鑰和金鑰密碼。臨時憑據還需要會話令牌，並由管理員在到期前更新。
SES SMTP 憑據不能代替 SES API 憑據。

在允許的身份資源上授予 `ses:SendEmail`。`ses:GetAccount` 和 `ses:GetMessageInsights` 不支援按身份資源限定，資源應為 `*`。
郵件洞察需要相應的 Virtual Deliverability Manager 能力，其費用與普通發信分開計算。
RenoP 使用 AWS SigV4 簽名，服務名為 `ses`，區域來自賬號配置。

`POST /v2/email/outbound-emails` 返回 `MessageId`。`GET /v2/email/account` 返回 `SendingEnabled` 和滾動 24 小時發信配額。
`GET /v2/email/insights/{message_id}/` 提供收件人事件。強制傳送模式也不能繞過 SES 的硬性發信限制。
參見 [IAM 操作](https://docs.aws.amazon.com/service-authorization/latest/reference/list_sesv2.html)、
[賬號查詢](https://docs.aws.amazon.com/ses/latest/APIReference-V2/API_GetAccount.html)、
[郵件洞察](https://docs.aws.amazon.com/ses/latest/APIReference-V2/API_GetMessageInsights.html)
及[區域地址](https://docs.aws.amazon.com/general/latest/gr/ses.html)。

## Twilio SendGrid

驗證發信地址或域名，按需建立含 `mail.send`、`messages.read`、`user.credits.read` 的受限 API 金鑰。
Email Activity API 需要購買額外的歷史記錄產品。僅有發信金鑰或發信套餐不足以查詢狀態。
歐盟發信需要符合要求的 Pro 或更高套餐、歐盟子使用者和歐盟 IP。歐盟預設應配置該子使用者的金鑰。

RenoP 在所選 `/v3` 基址下呼叫 `POST /mail/send`、`GET /messages` 和 `GET /user/credits`。
提交響應的 `X-Message-Id` 是收件人活動 ID 的字首。狀態查詢還會核對準確的收件人。
查詢值使用雙引號，例如 `msg_id LIKE "submission-id%"`。
Credits 表示郵件額度，不是可支取的賬號餘額。
參見 [API 金鑰許可權](https://www.twilio.com/docs/sendgrid/api-reference/api-key-permissions)、
[活動查詢許可權](https://www.twilio.com/docs/sendgrid/api-reference/email-activity/filter-all-messages)、
[查詢語法](https://www.twilio.com/docs/sendgrid/for-developers/sending-email/getting-started-email-activity-api)、
[郵件額度](https://www.twilio.com/docs/sendgrid/api-reference/users-api/retrieve-your-credit-balance)
及[區域發信](https://www.twilio.com/docs/sendgrid/api-reference/mail-send/mail-send)。

## Google Gmail

在 OAuth 客戶端所屬 Google Cloud 專案中啟用 Gmail API，並配置授權同意介面。
由郵箱使用者授權 `https://www.googleapis.com/auth/gmail.send` 和 `https://www.googleapis.com/auth/gmail.metadata`。
請求 `access_type=offline`。如未簽發首次重新整理令牌，應重新取得使用者同意。
停留在 Testing 狀態的外部應用可能獲得七天後到期的重新整理令牌。應用釋出和受限許可權稽核要求取決於應用型別。

儲存客戶端 ID、客戶端金鑰和重新整理令牌，RenoP 在 `https://oauth2.googleapis.com/token` 交換令牌。
配置的發信地址必須是授權郵箱或其已授權的發信別名。
此郵件接入未實現服務賬號 JSON 金鑰或全域委託 JWT 的生成。

`https://gmail.googleapis.com/gmail/v1` 下的 `POST /users/me/messages/send` 接受 base64url MIME 並返回郵件 ID。
RenoP 通過帶 `format=minimal` 的 `GET /users/me/messages/{message_id}` 查詢 `SENT` 標籤。
這隻能確認 `sent`，不能確認投遞。Gmail API 請求配額與郵箱發信限制也不同。
參見[傳送許可權](https://developers.google.com/workspace/gmail/api/reference/rest/v1/users.messages/send)、
[後設資料讀取](https://developers.google.com/workspace/gmail/api/reference/rest/v1/users.messages/get)
及 [OAuth 配置](https://developers.google.com/identity/protocols/oauth2/web-server)。

## 阿里雲郵件推送

開通郵件推送，在所選區域驗證域名並配置發信地址。
使用具有 `dm:SingleSendMail`、`dm:DescAccountSummary` 的 RAM 金鑰。這些操作使用資源
`*`。
可選餘額校準需要 **`bss:DescribeAcccount`**，其中連續三個 `c` 是官方許可權名稱的原有拼寫。
餘額 API 操作仍名為 `QueryAccountBalance`，版本 `2017-12-14`，不屬於 `dm:` 許可權。

RenoP 使用簽名 RPC POST 請求，郵件推送版本為 `2015-11-23`。
`SingleSendMail` 返回 `EnvId`。`DescAccountSummary` 返回免費額度及賬號狀態。
對於沒有可用單封郵件狀態查詢能力、且初始響應沒有明確投遞結果的服務商，成功提交後記錄為 `accepted` 並停止狀態輪詢，包括
Cloudflare
和阿里雲郵件推送。接受請求不代表已投遞。舊的 `queued_provider` 記錄顯示為 `accepted`，不會重試發件。
發件人別名不得超過 15 個字元。計費地址應按賬號所屬商業區域選擇，不直接等同於發信區域。價格幣種應與返回幣種一致。

參見[傳送和限制](https://www.alibabacloud.com/help/en/direct-mail/api-dm-2015-11-23-singlesendmail)、
[配額許可權](https://www.alibabacloud.com/help/en/direct-mail/api-dm-2015-11-23-descaccountsummary)、
[投遞統計](https://www.alibabacloud.com/help/en/direct-mail/api-dm-2015-11-23-senderstatisticsdetailbyparam)、
[餘額授權](https://www.alibabacloud.com/help/en/user-center/developer-reference/api-bssopenapi-2017-12-14-queryaccountbalance)
及[服務地址](https://www.alibabacloud.com/help/en/direct-mail/api-dm-2015-11-23-endpoint)。

## 騰訊雲 SES

驗證發信域名及地址，授予 CAM 操作 `ses:SendEmail` 和 `ses:GetSendEmailStatus`。
官方 CAM 策略中，這兩項操作均使用資源 `*`。
餘額讀取許可權是 `finance:DescribeAccountBalance`，儘管請求籤名所用的 API 服務名為 `billing`。
SecretId 填入 `api_key`，SecretKey 填入 `api_secret`。使用臨時憑據時，將 Token 填入 `session_token`。

普通賬號必須使用稽核通過的服務商模板，將其正整數 ID 填入 `tencent_template_id`。
可建立使用以下文本變數的 HTML 模板，提交服務商稽核，通過後配置其 ID：

```html
<div style="padding:24px;background:#f3f5f8;font-family:Arial,sans-serif">
  <div style="max-width:600px;margin:auto;padding:24px;background:white;border:1px solid #dfe5ef;border-radius:20px">
    <p style="color:#3158c9;font-weight:bold">RenoP</p>
    <h1>{{subject}}</h1>
    <div style="white-space:pre-wrap;overflow-wrap:anywhere">{{text}}</div>
  </div>
</div>
```

RenoP 提供主題及完整的純文本通知，替換前會轉義 HTML 字元。
變數只能放在文本內容中，不得放入屬性或指令碼。整個 `TemplateData` JSON 限 800 UTF-8 位元組。超限通知在提交前失敗，不會被截斷。
此示例不保證通過服務商稽核。模板模式的樣式由已稽核的服務商 HTML 決定。
ID 為 0 時保留 `Simple`，僅供歷史上取得自定義正文特批許可權的賬號使用，不能為普通賬號開啟此許可權。

`SendEmail` 和 `GetSendEmailStatus` 使用版本 `2020-10-02`，以服務名 `ses` 進行 TC3 簽名。
狀態同時匹配郵件 ID 和收件人，區分接受、投遞、拒收及暫時延遲。
`DescribeAccountBalance` 使用版本 `2018-07-09`。RenoP 將可用餘額從分轉換為貨幣百萬分之一。
中國站與國際站使用各自的賬號體系及幣種。
參見 [SendEmail](https://intl.cloud.tencent.com/document/product/1084/39408)、
[模板和狀態欄位](https://intl.cloud.tencent.com/document/product/1084/39418)、
[SES CAM 操作](https://intl.cloud.tencent.com/document/product/598/57150)、
[計費許可權](https://cloud.tencent.com/document/product/555/61542)
及[餘額 API](https://cloud.tencent.com/document/api/555/20253)。

## 飛書及 Lark 郵箱

為已啟用郵箱的組織建立併發布自建應用。
授予 `mail:user_mailbox.message:send`、`mail:user_mailbox.message:readonly` 和 `offline_access`。
將發信使用者加入應用可用範圍。如安全設定提供重新整理令牌開關，應啟用併發布，再取得使用者授權。
此處使用的發信和投遞狀態操作必須使用 **使用者**訪問令牌或重新整理令牌，不能使用租戶令牌。

配置應用 ID、應用金鑰、重新整理令牌及郵箱地址或 `me`。
飛書與 Lark 的應用註冊、憑據及 API 基址分別獨立：
`https://open.feishu.cn/open-apis` 和 `https://open.larksuite.com/open-apis`。
RenoP 當前通過相容的 `POST /authen/v2/oauth/token` 介面重新整理，並在傳送前持久化每次輪換的重新整理令牌。

`POST /mail/v1/user_mailboxes/{mailbox}/messages/send` 接受帶填充的 base64url MIME，返回 `data.message_id`。
`GET /mail/v1/user_mailboxes/{mailbox}/messages/{message_id}/send_status` 返回收件人明細：
4 表示已投遞。3、6 表示失敗。0、1、2、5 繼續查詢。
只有針對收件人的投遞結果才能確立已投遞狀態。
參見[傳送郵件](https://open.feishu.cn/document/server-docs/mail-v1/user_mailbox-message/send)、
[投遞狀態](https://open.feishu.cn/document/uAjLw4CM/ukTMukTMukTM/reference/mail-v1/user_mailbox-message/send_status)、
[Lark 投遞狀態](https://open.larksuite.com/document/uAjLw4CM/ukTMukTMukTM/reference/mail-v1/user_mailbox-message/send_status)
及[令牌續期](https://open.feishu.cn/document/authentication-management/access-token/refresh-user-access-token)。

## SMTP OAuth

Gmail SMTP 需要授權 `https://mail.google.com/`，僅有 Gmail API 發信許可權不足以使用 SMTP。
Outlook.com/Microsoft 365 SMTP 需要 `https://outlook.office.com/SMTP.Send` 和 `offline_access`。
Microsoft 365 組織或郵箱策略要求時，還必須啟用 SMTP AUTH。
將 SMTP 使用者名稱設為郵箱地址，並配置對應的客戶端和重新整理憑據。

RenoP 的自動 SMTP 重新整理使用委託憑據，不會以 `SMTP.SendAsApp` 獲取應用令牌。
可以配置由外部管理的訪問令牌，但其續期仍由管理員負責。
參見 [Google SASL OAuth](https://developers.google.com/workspace/gmail/imap/xoauth2-protocol)
及 [Microsoft SMTP OAuth](https://learn.microsoft.com/en-us/exchange/client-developer/legacy-protocols/how-to-authenticate-an-imap-pop-smtp-application-by-using-oauth)。

## 驗證與運維

儲存賬號後，在管理介面傳送測試郵件，檢視任務最終狀態及校準結果。
使用自己控制的收件箱驗證實際收信。入隊的 202 響應只能證明佇列接受了請求。
缺少狀態許可權時，已接受的發信可能最終顯示 `unknown`。不要僅因狀態查詢失敗便重發。
請檢視全域性日誌中的服務商錯誤碼，只補充缺少的能力許可權。

官方資料核對及本地 HTTP 契約測試不能證明部署所用憑據、套餐、發信域名或區域賬號可用。
此次核對未使用真實服務商憑據。真實發送、額度、餘額及投遞查詢仍需使用部署自己的賬號驗證。
未知限額按照[郵件傳送](mail.md)中的規則處理。校準失敗時保留已知限額。
