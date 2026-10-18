---
title: 訊息中心 API
order: 7
category: API 參考
description: 賬號通知、未讀數量、工作流操作與管理員公告
---

# 訊息中心 API

所有介面均要求認證。成功回應使用二進位 protobuf，且不會快取。API Token 需要 `messages:read`。管理員傳送公告還
要求 `admin:notifications`，並且所屬賬號當前具有管理員許可權。

成功回應使用 `application/x-protobuf` 二進位 protobuf。發送公告時提交二進位 `SendNotificationRequest`；
下方 JSON 範例僅展示解碼後的欄位，並非網路傳輸格式。

## 查詢或清理訊息

- **查詢**：`GET /api/messages?limit=30&cursor=...`
- **清理已完成訊息**：`DELETE /api/messages`
- `limit` 範圍為 1 至 100。`cursor` 使用上一頁返回的不透明 `next_cursor`。
- 工作流操作仍為 `pending` 的訊息不會被批次清理。

### 解碼後的響應示例

```json
{
  "messages": [
    {
      "id": "00000000-0000-4000-8000-000000000001",
      "kind": "announcement",
      "severity": "info",
      "title": "Maintenance",
      "body": "Maintenance starts at 02:00 UTC.",
      "action_status": "",
      "created_at": 1787731200000,
      "read_at": 0
    }
  ],
  "unread_count": 1,
  "next_cursor": ""
}
```

## 查詢未讀數量

- **路徑**：`GET /api/messages/unread-count`
- **解碼後的響應**：`{"unread_count":3}`

## 標記已讀或刪除訊息

### 單條訊息

- **標記已讀**：`POST /api/messages/:id/read`
- **刪除**：`DELETE /api/messages/:id`
- 刪除其他賬號的訊息返回 `404`。刪除工作流仍未完成的訊息返回 `409`。

### 全部訊息

- **全部標記已讀**：`POST /api/messages/read-all`
- 響應包含實際更新數量。

## 傳送管理員公告

- **搜尋接收者**：`GET /api/messages/admin/users?q=alice`，最多返回 8 個使用者名稱。
- **傳送**：`POST /api/messages/admin`
- 向全部賬號傳送時設定 `all: true`。否則提供精確 `recipients`。標題、正文、嚴重級別和接收者數量均受
  服務端限制。

```json
{
  "recipients": ["alice", "bob"],
  "all": false,
  "severity": "warning",
  "title": "Scheduled maintenance",
  "body": "The service will restart at 02:00 UTC."
}
```

工作流邀請與通知由對應業務服務觸發建立。團隊成員變動通知僅提示關聯資源，不洩露具體操作者身份。
釋出與轉讓工單會向有權審批的人員傳送待辦通知。任一審批人做出決定後，系統自動同步通知狀態，並向申請人推送審批結果。

## 定向會話通知

將 `session_id` 設定為瀏覽器會話的公開 ID，並指定一個收件人及 `all: false`。ID
為空時仍向該賬號的全部憑據開放通知。服務端會重新檢查會話是否活躍且屬於該使用者。目標已撤銷或過期時返回 `409`。

`GET /api/messages/admin/sessions?username=alice&cursor=...` 每頁返回最多 100 個活躍會話，通過 `next_cursor`
讀取後續頁。響應只包含公開 ID、裝置資訊和時間，不包含會話金鑰。呼叫者需要管理許可權，API 令牌還需要 `admin:notifications`。

列表、未讀數、單條和批次已讀/刪除操作都按當前認證會話隔離。其他會話及 API 令牌即使知道通知 ID，或請求同時攜帶目標
Cookie，也無法獲取或修改定向通知。定向通知不會轉發到郵件。前端在僅有一個收件人時以動畫顯示自定義下拉框，預設全量推送。

```json
{"recipients":["alice"],"all":false,"session_id":"00000000-0000-4000-8000-000000000001","severity":"info","title":"Session notice","body":"Only this browser session can read this notification."}
```
