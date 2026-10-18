---
title: 全域性日誌與行為日誌
order: 13
category: API 參考
description: 檢視系統診斷並篩選賬號操作記錄
---

# 全域性日誌與行為日誌

## 訪問

管理員可從儀表盤開啟 **全域性日誌**。全域性介面要求當前賬號具有系統管理員許可權。API Token 還需要 `admin:audit`
。倉庫版主不具有此許可權。個人行為日誌僅包含當前賬號，管理員可檢視其他賬號的行為日誌。

觸發者是發起操作的賬號，操作者是實際執行操作的賬號或系統任務。現有直接操作及歷史記錄使用操作者作為觸發者。個人檢視對兩種身份採用相同的隱藏和篩選規則，觸發來源仍使用
`trigger`。賬號改名及登出清理同時處理這兩種身份。

```http
GET /api/auth/logs?kind=system&severity=error&trigger=http&page=1&page_size=20
GET /api/auth/profile/audit-logs?action=LOGIN&from=1788739200000&until=1788825599999
GET /api/auth/users/alice/audit-logs?operator=admin&trigger=web
```

## 篩選

所有條件使用 AND 組合。文本精確匹配，留空表示不篩選。時間控制元件使用瀏覽器本地時間併發送 Unix 毫秒值。無效條件返回 `400` 和
`LOG_FILTER_INVALID`。操作型別和觸發來源最長 64 位元組，賬號和操作者最長 255 位元組。

| 引數                | 取值                                                             |
|---------------------|------------------------------------------------------------------|
| `kind`              | `audit`, `system`                                                |
| `action`            | 精確匹配操作 ID，例如 `LOGIN`, `SYSTEM_LOG`, `SYSTEM_HTTP_ERROR` |
| `operator`          | 精確匹配使用者名稱，個人檢視還可使用 `@administrator`            |
| `initiator`         | 精確匹配使用者名稱，個人檢視還可使用 `@administrator`            |
| `username`          | 受影響的賬號，僅全域性檢視                                       |
| `trigger`           | 精確匹配來源 `web`, `api`, `http`, `system`, `unknown`           |
| `severity`          | `info`, `warning`, `error`                                       |
| `from`, `until`     | 包含邊界的 Unix 毫秒值，可省略任意一側                           |
| `page`, `page_size` | 預設 `1`、`20`，每頁 `1`–`200`，偏移量最多 `1000000`             |

## 可見性

響應繼續使用 `AuditLogList` protobuf，並新增 `kind`、`trigger`、`initiator`、`severity` 欄位。個人和指定賬號介面固定返回
`audit` 型別。個人檢視將其他操作者統一顯示為管理員，`operator=@administrator` 可選擇這一組。直接猜測其他操作者使用者名稱一律返回
`400`，不存在的使用者名稱也相同，避免洩露隱藏的管理員身份。`username` 條件無法擴大賬號介面的範圍。

## 系統診斷

後臺服務啟動後開始收集程序日誌。HTTP 服務錯誤會被記錄，診斷內容不會返回給公共呼叫方。入庫前會隱藏常見的密碼、認證頭、令牌和
URL 使用者資訊，每條記錄最多 4096 位元組。現有日誌根據認證方法推導觸發來源，遷移的歷史記錄使用 `unknown`
。無結構程序日誌按關鍵詞推測級別，結構化
HTTP 錯誤使用 `error`。

## 保留與寫入

系統採用非同步緩衝佇列記錄行為與系統日誌，保障高併發下的處理效能。
入庫前自動對密碼、認證 Header、API Token 及敏感 URL 引數執行脫敏處理。

行為日誌遵循全域性配置的保留策略（預設保留 14 天或 10,000 條，可按需調整）。
系統診斷日誌獨立統計，最多保留 30 天或 10,000 條。
後臺定時任務會自動清理過期記錄。當賬號登出時，關聯日誌記錄同樣在保留期滿後安全釋放。
