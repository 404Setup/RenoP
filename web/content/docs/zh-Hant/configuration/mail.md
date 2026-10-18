---
title: 郵件傳送
order: 6
category: 配置
description: 郵件服務、持久佇列、配額、計費、模板及管理 API
---

# 郵件傳送

在 **設定 → 服務**中配置郵件。新增郵件賬號、選擇服務預設、填寫憑證並儲存。
設定例項公開 HTTPS 地址後啟用郵件。配置立即應用於後續佇列操作，無需重啟 RenoP。

## 配置

```yaml
mail:
  enabled: false
  public_url: https://packages.example.com
  site_name: RenoP
  template_style: card
  delay: {value: 5, unit: second}
  manual_rate: {limit: 1, interval: {value: 2, unit: minute}}
  account_rate: {limit: 50, interval: {value: 1, unit: minute}}
  calibration: {value: 5, unit: minute}
  list_mode: blacklist
  use_disposable_blacklist: false
  addresses: []
  accounts:
    - id: primary
      name: Main mailbox
      enabled: true
      provider: smtp
      preset: smtp-custom
      scenes: ["*"]
      from: noreply@example.com
      from_name: RenoP
      smtp_host: smtp.example.com
      smtp_port: 587
      smtp_security: starttls
      username: noreply@example.com
      password: ""
      quota: {limit: 0, period: month}
      force_send: false
      overage: {limit: -1, period: month}
      balance_micros: null
      fetch_balance: false
      pricing:
        currency: USD
        rounding: proportional
        tiers:
          - {up_to: 0, amount_micros: 100000, batch_size: 1000}
```

僅啟用一個賬號時，所有場景均使用該賬號。啟用多個賬號時，明確分配的場景優先於唯一的 `*` 預設賬號。
兩個已啟用賬號不能佔用同一場景。未分配的場景沒有發件賬號，系統不會隨意選擇其他賬號。
每個賬號使用穩定的 `id`。修改顯示名稱保留計數。移除賬號後，工作程序處理其未傳送郵件時會取消這些郵件。
停用郵件服務或單個賬號會暫停傳送。已入隊郵件的有效期仍然保留。

`delay` 支援秒、分鐘、小時，設為 0 則不額外等待，但仍按順序傳送。
`manual_rate` 在不同郵件場景間按 IP、IPv6 /64 網段、不可變賬號和收件人共享配置額度，包括測試郵件。週期支援分鐘、小時、日。收件人鍵採用帶金鑰的雜湊。額度扣減與郵件入隊原子提交，失敗會回滾。
`account_rate` 按郵件賬號統計系統及手動發件嘗試，週期還支援秒。
兩種限額及其週期數值必須大於 0。預設每個 IP 每兩分鐘一次手動請求，每個賬號每分鐘 50 次發件嘗試。

`list_mode` 可選 `blacklist` 或 `whitelist`。策略在入隊前和傳送前檢查。國際化域名的 Unicode 與 Punycode 寫法等價，末尾的域名點號會被忽略。

| 規則                     | 匹配範圍                            |
|--------------------------|-------------------------------------|
| `person@example.com`     | 該完整郵箱                          |
| `@example.com`           | 該精確提供商域名，不包含子域名      |
| `.com` 或 `.example.com` | 完整 DNS 字尾，包含基礎域名及子域名 |

設定 `use_disposable_blacklist: true`
可在黑名單規則之外啟用內建臨時郵箱名單。預設關閉，白名單模式忽略此選項。當前快照合併了 [disposable/disposable-email-domains](https://github.com/disposable/disposable-email-domains)
和 [disposable-email-domains/disposable-email-domains](https://github.com/disposable-email-domains/disposable-email-domains)
的 75,627 個域名，不按國家或提供者篩選。名單中的域名及其子域名都會被攔截，匹配時不訪問外部服務。

該名單是隨版本釋出的快照，無法窮盡不斷出現的新提供商，可通過自定義規則補充。構建會按照
`scripts/update-disposable-domains.ps1` 中固定的版本和校驗值自動生成被 Git 忽略的 `internal/mail/data/`
，已有且校驗通過的資料可離線複用。來源許可證見編譯生成的 `licenses/` 目錄。

## 服務商與入口

| 服務商           | 預設與憑證                                                                   | 遠端能力                                   |
|------------------|------------------------------------------------------------------------------|--------------------------------------------|
| SMTP             | 明文 SMTP、隱式 SSL/TLS、必須升級的 STARTTLS，使用者名稱及密碼或支援的 OAuth | 本地估算、SMTP 接收響應                    |
| Cloudflare Email | 賬號 ID、API 令牌，全球 REST 入口                                            | 首次響應中的送達、拒絕或排隊結果           |
| Microsoft Graph  | Outlook.com、Microsoft 365/Entra，全球、美國政府 L4/L5、中國入口             | 已傳送資料夾狀態                           |
| Amazon SES       | 區域 IPv4、雙棧及可用的 FIPS 入口，訪問金鑰、私鑰、可選臨時令牌              | 發件限額、郵件洞察                         |
| Twilio SendGrid  | 全球和歐盟入口，API 金鑰                                                     | 額度、Email Activity 狀態                  |
| Google Gmail     | Gmail、Workspace，委託 OAuth 憑證                                            | 已傳送標籤狀態                             |
| 阿里雲郵件推送   | 杭州、新加坡、維吉尼亞、法蘭克福，公網與 VPC 入口，訪問金鑰及私鑰            | 免費配額、賬號餘額、無法精確關聯的投遞統計 |
| 騰訊雲郵件推送   | 中國及國際版郵件、賬單入口，訪問金鑰及私鑰                                   | 賬號餘額、收件人投遞狀態                   |
| 飛書 / Lark 郵箱 | 飛書及 Lark 入口，使用者委託 OAuth 憑證                                      | 收件人投遞狀態                             |

區域支援以 [SES 入口目錄](https://docs.aws.amazon.com/general/latest/gr/ses.html)
及[阿里雲郵件推送入口目錄](https://www.alibabacloud.com/help/en/direct-mail/api-dm-2015-11-23-endpoint)為準。
阿里雲 VPC 入口需要同區域網路連通性。預設不包含已停用的悉尼入口。
SMTP 預設包含 Gmail、Outlook.com、Microsoft 365、QQ、網易 163/126、Cloudflare、SendGrid、SES、阿里雲、騰訊雲及飛書。
入口和價格均可修改。切換預設會載入對應入口及計費預設值。切換服務商不會沿用另一服務商的已儲存憑證。

手動配額與計劃外限額會保留。預設切換貨幣時會清空手動餘額，不會直接將原金額解釋為另一種貨幣。

## 憑證與許可權

SMTP 的 `smtp_security` 接受 `plain`、`tls`、`starttls`。隱式 TLS 的預設埠為 465，其他方式為 587。
TLS 會驗證證書和伺服器名稱。選擇 STARTTLS 後必須完成升級，明文 SMTP 需要明確選擇。
服務商要求時應使用應用專用密碼。OAuth SMTP 支援 Gmail、Microsoft 重新整理憑證。僅填寫訪問令牌時，需要管理員自行更新令牌。

Graph 委託賬號使用 `client_id`、可選 `client_secret` 及 `refresh_token`，個人賬號可使用租戶 `common`。
應用許可權使用 Entra 租戶 ID 和客戶端憑證。此時 `mailbox` 必須為使用者 ID 或郵箱地址，委託許可權可以使用 `me`。
傳送需要 `Mail.Send`，查詢已傳送資料夾需要相應的 `Mail.Read` 許可權。應用許可權需要管理員同意。
參見 [Graph sendMail](https://learn.microsoft.com/en-us/graph/api/user-sendmail)
及[國家雲部署](https://learn.microsoft.com/en-us/graph/deployments)。

具體許可權範圍、IAM/CAM/RAM 操作、令牌獲取、服務開通要求及已核對的請求契約見[郵件 API 許可權](mail-api-permissions.md)。
騰訊雲 API 普通賬號需要通過 `tencent_template_id` 配置已稽核模板。`Simple` 自定義正文屬於歷史受限能力。

Gmail 需要委託發件及郵件後設資料許可權。飛書/Lark 需要使用者訪問令牌，以及郵件傳送和讀取許可權。
RenoP 序列重新整理受支援的 OAuth 令牌，並在傳送前持久化輪換後的重新整理令牌。
API 欄位包括 `api_key`、`api_secret`、可選 `session_token`、`account_id`、`region`、`endpoint` 和可選 `billing_endpoint`。
發件地址必須獲得服務商授權。賬號 ID、郵箱 ID 和 API 金鑰是不同欄位，不能互相替代。

## 配額與計費

`quota.limit` 是本地發件額度：負數為無限，0 或未填寫為自動獲取，正數為手動額度。
沒有可用的遠端配額時，自動模式初始按無限處理。校準失敗會保留已知額度，不會因此補充額度。
手動週期按 UTC 自然小時、日、周、月計算，週一為每週起點。四種週期的用量分別保留。

啟用 `force_send` 後，常規配額耗盡時可使用計劃外配額。
`overage.limit` 為負數時不限制計劃外配額，0 表示禁止。週期同樣支援 `hour`、`day`、`week`、`month`。
服務商的硬性限制仍然有效，SES 技術性發件上限不能通過付費繞過。
沒有配額 API 時，應手動填寫已購買套餐包含的額度。

`pricing.tiers` 的 `up_to` 是遞增的累計數量邊界。只有最後一檔可以為 0，表示沒有上限。
每檔按 `batch_size` 封郵件收取 `amount_micros`。單封計費將每批數量設為 1。
`rounding: proportional` 按比例分攤批次價格。`batch` 在使用一批中的第一封郵件時收取整批價格。
價格和餘額使用三字母 `currency` 貨幣的百萬分之一，1000000 表示一個貨幣單位。介面顯示普通金額。

預設計價核對日期為 2026-09-08：[Cloudflare](https://developers.cloudflare.com/email-service/platform/pricing/) 計劃外郵件為每千封
0.35 美元。[SES](https://aws.amazon.com/ses/pricing/) 發件為每千封 0.10 美元。
[SendGrid 公佈的套餐](https://sendgrid.com/content/dam/sendgrid/global/en/other/sendgrid-pricing/twi121--sendgrid-pricing-pdf-st1.pdf)
提供可編輯的 Essentials 50K 和 Pro 100K 計劃外計價預設值。歐盟入口需要符合條件的套餐。
[阿里雲郵件推送](https://www.alibabacloud.com/help/en/direct-mail/billing-methods)為每千封 0.29
美元。[騰訊雲中國版](https://cloud.tencent.com/document/product/1288/47930)為每封 0.0019
元，[國際版](https://www-sg.tencentcloud.com/document/product/1084/39335)為每封 0.00028 美元。
Graph、Gmail、飛書/Lark 的邊際計費預估為 0，套餐限制仍然適用。
估算不包含訂閱、稅費、附件流量及可選服務費用，應按照實際合同調整模型。

`balance_micros` 留空表示未知。已知餘額小於等於 0，或不足以支付下一次計劃外費用時，會暫停傳送。
可選 `fetch_balance` 按配置的貨幣校準服務商餘額。無法獲取餘額不會自動產生零餘額。
發件前預留配額及計劃外費用。憑證無效、發件賬號配置無效、提交前連線失敗不會消耗配額。
其他發件嘗試會扣除配額，包括收件人拒絕和結果不確定的提交。明確不應計費的失敗只退款一次，發件限速計數仍保留。
後續投遞查詢發現失敗時，如果更新的遠端校準已包含該調整，就不會再次增加遠端額度。

`calibration` 預設為五分鐘，支援分鐘、小時、日。留空、0 或負數停用遠端配額及餘額請求。
兩次校準之間由 RenoP 本地扣減。啟用遠端校準後，賬號首次傳送前會先查詢。
服務商沒有公開配額或餘額 API 時，使用本地估算和手動配置。

## 佇列與投遞狀態

發件、OAuth 重新整理、遠端校準和投遞查詢共用一個序列工作程序，預設在一次發件嘗試結束後等待五秒。
佇列及賬號計數可跨重啟保留。資料庫租約防止多個工作程序同時提交郵件。
提交結果尚未持久化就發生中斷的任務會變為 `unknown`，不會自動重發。

`accepted` 表示服務商已接收請求，`sent` 表示已傳送資料夾或郵件狀態查詢成功。
只有明確的投遞結果才能標記 `delivered`。排隊、暫停、查詢、失敗、過期、取消和未知狀態分別記錄。
SES、SendGrid 查詢需要相應服務功能及許可權。Graph、Gmail 的已傳送狀態不代表收件人已經收到。
飛書/Lark 使用按收件人返回明細的 `send_status` API，區分投遞成功、拒收及處理中。
阿里雲公開統計響應沒有郵件 ID，RenoP 不將其用於單封郵件輪詢；已接受的提交保留 `accepted`，不會將另一封郵件的結果歸給當前任務。
Cloudflare 直接使用初始響應，不呼叫不存在的單封郵件輪詢介面。

查詢在傳送後按佇列執行，並使用有界退避。反覆查詢失敗或任務到期會產生未知結果及全域性日誌。
服務商失敗程式碼保留在管理員日誌中。公開任務狀態不包含收件地址、郵件正文、憑證和原始診斷資訊。

## 模板與通知

`template_style` 可選 `card`、`compact`、`notice`。模板採用服務介面的中性色表面、圓角卡片、膠囊按鈕及明暗配色。郵件使用收件賬號儲存的語言。新註冊及尚未儲存偏好的收件人使用發起頁面的
`Accept-Language`，預設為 `en-US`。支援前端的全部 10 種語言。郵件入隊時確定語言。舊版全域性 `locale` 配置會被忽略，設定頁面不再提供手動選擇。
各樣式均包含純文本版本、經過轉義的變數，以及限定為例項公開地址的 HTTPS 操作連結。

```text
registration_verify, registration_success, password_reset, password_changed,
email_verify, email_changed, account_banned, account_unbanned,
collaboration_invitation, super_team_invitation, unusual_login,
security_changed, account_retired, test
```

密碼和 Passkey 變更、許可權更新、封禁解封、使用者配額覆蓋、稽核事件、邀請和站內訊息使用持久事件生成郵件。
通知會去重，首次啟用郵件時不會重放舊的行為日誌。
新網路登入通知比較前一次登入的 IPv4 /24 或 IPv6 /56 網路，該訊號表示網路變化，不是地理位置判斷。
賬號相關郵件會在傳送前重新檢查存續狀態和當前安全郵箱。登出會移除該賬號的排隊郵件。

## 管理 API

```http
GET /api/settings/mail
PUT /api/settings/mail
GET /api/settings/mail/presets
POST /api/settings/mail/test
GET /api/settings/mail/accounts/:id
GET /api/settings/mail/jobs?limit=20&offset=0&status=failed
GET /api/settings/mail/templates/:scene?style=card
GET /api/auth/mail/:id
```

設定介面需要管理員許可權。JSON 整體替換郵件配置，請求體上限為 1 MiB。
GET 和成功的 PUT 不返回憑證值，而以 `secrets_configured` 將賬號 ID 對映到已配置的憑證欄位名。
同一服務商的空憑證字串表示保留。通過 `clear_secrets: {"primary":["password"]}` 明確清除已儲存的憑證。
七個只寫欄位為 `password`、`api_key`、`api_secret`、`session_token`、`client_secret`、`access_token`、`refresh_token`。
持久加密金鑰不能通過此 API 設定或讀取。

測試介面使用已儲存的配置，請求 JSON 如下：

```json
{"account_id": "primary", "to": "receiver@example.com"}
```

入隊成功返回 HTTP 202，此時尚不能確認已經送達：

```json
{"id": "opaque-job-id", "status": "queued", "ticket": "private-status-capability"}
```

使用返回的 `X-Renop-Mail-Ticket` 請求頭輪詢賬號狀態介面，或使用任務所有者的登入會話。
令牌應保密且不能放入 URL。所有權或令牌無效返回 404，儲存暫時不可用返回 503。
賬號狀態包含各週期用量、嘗試次數、剩餘配額估算、餘額、計劃外費用及最近一次校準結果。
任務列表支援 `limit` 1–50、`offset` 0–10000 和可選的精確 `status` 篩選。模板預覽返回主題、HTML 和純文本。

SMTP 只有在主機和使用者名稱均未改變時才保留已儲存的憑證。

## 儲存與限制

最多配置 64 個賬號、1000 條收件名單，每個賬號最多 20 個計費檔位。
週期最長一年，配額及檔位數量最多十億封。
純文本與 HTML 合計、服務商單次響應均限制為 128 KiB，每個任務只有一個收件人，有效期最長 24 小時。
最多保留 2048 個活躍任務及 12048 條總記錄。維護會將已完成記錄縮減至約 8000 條，並刪除超過七天的記錄。
過期 IP 計數會刪除，已移除賬號的狀態在 24 小時後清理。

任務正文與輪換憑證由私有設定資料庫 `renop-settings.db` 中的持久 `mail.encryption_key` 加密。
應同時備份該金鑰和資料庫，金鑰丟失或被替換後，無法解密排隊郵件及賬號狀態。
工作程序完成的任務會移除 HTML 和純文本。中斷提交的加密正文保留至歷史清理。
日誌和狀態 API 不公開郵件正文或收件地址。

對於沒有可用單封郵件狀態查詢能力、且初始響應沒有明確投遞結果的服務商，成功提交後記錄為 `accepted` 並停止狀態輪詢，包括
Cloudflare
和阿里雲郵件推送。接受請求不代表已投遞。舊的 `queued_provider` 記錄顯示為 `accepted`，不會重試發件。
