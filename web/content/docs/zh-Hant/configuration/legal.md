---
title: 法律文件與 Cookie 偏好
order: 15
category: 配置
description: 配置協議頁面、登入註冊同意和瀏覽器偏好
---

# 法律文件與 Cookie 偏好

## 協議頁面

管理員可在法律文件設定頁編輯隱私政策、使用者協議和法律宣告。
三者共用 Markdown 編輯器與安全預覽，每篇最多 512 KiB UTF-8 文本。
留空將恢復佔位符，請替換為例項的正式文件。

文件儲存在系統設定的 `legal` 中，儲存後立即生效。
舊隱私檔案不再讀取，請在升級前將內容複製到設定中。
原外部法律宣告 URL 也已停用，已有檔案會保留。

公開頁面為 `/privacy-policy`、`/terms-of-service` 和 `/legal-notice`，
過期憑據不影響閱讀。
`GET /api/legal` 返回隱私政策與協議的當前版本及 `cookie_banner`；
`GET /api/legal/:document` 返回有大小限制的純文本。
`GET /api/privacy-policy` 保留為別名。

`GET /api/settings/legal` 和 `PUT /api/settings/legal` 需要設定管理許可權，
使用二進位制 protobuf `LegalSettings`（`application/x-protobuf`）。
欄位為 `privacy_policy`、`terms_of_service`、`legal_notice` 和 `cookie_banner`，
每份文件仍限制為 512 KiB。

`GET /api/legal` 返回二進位制 protobuf `LegalMetadata`，其中 `content_revision` 用於使文件快取失效。
後設資料和文件支援 ETag、`304` 及強制重新驗證。
配置未變化時複用雜湊與編碼後的後設資料。
瀏覽器按需或在懸停連結時獲取文件，不會在每次訪問時預取全部法律文件。

## 登入與註冊

登入和註冊必須明確同意當前隱私政策與使用者協議。
這包括密碼、Passkey、第三方登入及二次驗證完成階段。
包客戶端的密碼認證仍遵守原有協議規則。

客戶端通過 `GET /api/legal` 獲取版本，
並通過 `X-Renop-Legal-Revision` 或瀏覽器同意 Cookie 表示接受。
未同意或版本過期時返回 HTTP 428，並附帶 `X-Renop-Error-Code: legal_consent_required`。
成功登入或註冊會在現有審計事件中記錄同意版本。

## Cookie 偏好

浮窗提供僅必要、全部接受和分類偏好。
必要 Cookie 用於會話及安全；可選第三方驗證需要明確同意。
頁尾可隨時重新開啟偏好對話方塊，包括關閉浮窗通知時。

分類偏好在瀏覽器儲存中保留一年，在隱私政策或協議變化後失效。
拒絕可選服務是有效選擇；各整合必須在獲准前阻止載入相應服務。
