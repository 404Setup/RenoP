---
title: API 概覽
order: 1
category: API 參考
description: 端點路徑、憑證、二進位 protobuf 與回應處理
---

# RenoP HTTP API

RenoP 提供管理介面、套件客戶端協定與 OAuth 授權端點，預設本機位址為 `http://localhost:3000`。

先閱讀[客戶端整合](./client-integration.md)，確定憑證與編碼格式，再透過 [API 參考](/api)
查找端點，也可下載 [OpenAPI 規格](/assets/openapi.yaml)。

## 路由結構

| 路由字首                        | 用途                                         |
|:--------------------------------|:---------------------------------------------|
| `/api/*`                        | 認證、賬號、設定、狀態與訊息等管理 API       |
| `/{repo}/*`                     | 按倉庫引擎執行上傳、下載與刪除               |
| `/{npm-repo}/*`                 | npm packument、tarball、釋出、釋出標籤與搜尋 |
| `/index/*` 或 `/{repo}/index/*` | Cargo Sparse Index                           |
| `/v2/*`                         | Docker 與 OCI Distribution v2                |
| `/javadoc/*`                    | 沙箱化 Javadoc 線上預覽                      |
| `/cargodoc/*`                   | 沙箱化 Cargodoc 線上預覽                     |

## 傳輸格式與 Protobuf

### 文件與演示規範

每個介面應說明方法和路徑、鑑權型別、許可權/作用域、請求及響應訊息、大小限制、成功/失敗狀態與持久化影響。
程式碼塊必須宣告語言：`http Request`及`http Response`展示報文頭，`protobuf`展示模式，
`json Decoded protobuf`展示解碼欄位，`bash`展示可執行命令。解碼後的JSON不是JSON傳輸協議。
示例不得包含真實憑據或會話Cookie；包生態協議的例外格式應明確說明。
新增安全介面見[登入與令牌安全](./login-security.md)。

基於 schema 的管理 API 使用二進位制 protobuf。請求請傳送 `Content-Type: application/x-protobuf`。也接受
`application/protobuf` 和 `application/octet-stream`，未指定 Content-Type 時預設採用 protobuf。JSON 請求體
會被拒絕，端點返回 `400` 或 `415` 錯誤。響應固定使用 `application/x-protobuf`，`Accept` 不會啟用 JSON。
請使用與部署版本對應的 `proto/api/v1/api.proto` 訊息定義。

控制請求上限仍為 1 MiB，並保留端點的更小限制。protobuf 訊息旁的 JSON 示例僅展示解碼後的欄位，
不表示支援 JSON 傳輸。僅支援 JSON 的端點、包管理器原生協議、上傳二進位制部分、健康檢查文本與
各端點的錯誤響應保留各自宣告的格式。

管理介面在處理器緩衝請求體前檢查大小，也覆蓋沒有 `Content-Length` 的請求；超限返回 `413`。
法律文件設定保留較大的文件預算。頭像、更新包、MMDB 和原始上傳分塊分別執行自己的上傳限制。
Docker Blob 上傳以流式方式寫入暫存檔案；讀取或寫入失敗會丟棄未完成的上傳，不會返回成功。

## 認證方式

- **瀏覽器 Cookie**：使用 HttpOnly 的 `renop_session=<session_id>`，僅限瀏覽器互動，不支援通過 Header 或 URL 引數傳遞。
- **Bearer API Token**：在請求頭中傳入 `Authorization: Bearer <token>`。Token 的實際可用許可權受賬號自身許可權約束，二者取交集。
- **包客戶端 Basic Auth**：在請求頭中傳入 `Authorization: Basic <base64(user:api_token)>`。

Basic Auth 僅適用於包客戶端操作，不可用於管理 API。系統不接受在 URL 查詢引數或使用 `Authorization: Session` 傳遞憑據。

## 常用 HTTP 狀態碼

| 狀態碼                    | 含義       | 說明                           |
|:--------------------------|:-----------|:-------------------------------|
| `200 OK`                  | 成功       | 請求成功並返回響應正文         |
| `201 Created`             | 已建立     | 資源或上傳任務初始化成功       |
| `204 No Content`          | 成功       | 請求成功且無響應正文           |
| `400 Bad Request`         | 請求錯誤   | 引數或請求正文無效             |
| `401 Unauthorized`        | 未認證     | 缺少認證資訊或憑據無效         |
| `403 Forbidden`           | 無許可權   | 許可權不足或 IP 被臨時封禁     |
| `404 Not Found`           | 未找到     | 目標資源不存在                 |
| `409 Conflict`            | 衝突       | 當前狀態不允許操作或資源已存在 |
| `429 Too Many Requests`   | 請求過多   | 超出允許的請求速率             |
| `503 Service Unavailable` | 服務不可用 | 服務過載或依賴暫時不可用       |

## API 參考目錄

### 開始串接

- [HTTP API 整合](./client-integration.md)

### 身分與安全

- [認證 API](./authentication.md)
- [API Token 與使用者](./tokens.md)
- [登入與令牌安全](./login-security.md)
- [OAuth 授權伺服器](./oauth-server.md)

### 套件協定

- [儲存與上傳 API](./storage.md)
- [Maven 倉庫 API](./maven.md)
- [Cargo 倉庫 API](./cargo.md)
- [npm 倉庫 API](./npm.md)
- [Docker / OCI Registry v2 API](./docker.md)
- [GPG 加密 API](./gpg.md)

### 伺服器管理

- [設定 API](./settings.md)
- [狀態與遙測 API](./status.md)
- [線上更新 API](./updater.md)
- [全域性日誌與行為日誌](./logs.md)
- [下載統計 API](./statistics.md)
- [速率限制與防護](./rate-limit.md)

### 團隊、訊息與配額

- [超級團隊](./global-teams.md)
- [工單 API](./tickets.md)
- [訊息中心 API](./messages.md)
- [流量池與重置卡](./traffic.md)
- [釋出配額](./publication-quotas.md)
