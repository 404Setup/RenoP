---
title: 速率限制與防護
order: 12
category: API 參考
description: 請求速率限制、異常檢測與 IP 防護策略
---

# 速率限制與防護

RenoP 組合使用多層速率限制與異常檢測，降低暴力破解、拒絕服務和過量自動抓取帶來的風險。

## 匿名請求限制

未認證請求按客戶端 IP 使用滑動視窗與令牌桶進行控制：

- 公開製品下載使用較寬鬆的上限。
- 搜尋與後設資料請求使用更嚴格的上限，超出後返回 `429 Too Many Requests`。

## 連續認證失敗與 IP 封禁

- 針對攜帶無效憑據或登入失敗的請求（`401 Unauthorized` 或 `403 Forbidden`），
  系統按客戶端 IP 進行累計統計。
- 連續失敗達 10 次後，系統將自動對該 IP 實施 5 分鐘臨時攔截並返回 `403 Forbidden`。
- 常規未認證探測及前端靜態資源訪問不計入失敗計數，確保正常瀏覽不受影響。

## 併發上限 (`max_active_requests`)

在 系統設定 中配置 `server.max_active_requests`，預設值為 512。

- 活躍請求達到上限後，新請求返回 `503 Service Unavailable`。

## 可信代理

部署在反向代理或 CDN 後方時，應在 系統設定 中配置 `server.trusted_proxies` 與
`server.cdn_ip_header`。RenoP 僅使用來自可信來源且經過校驗的真實客戶端 IP 執行速率限制。
