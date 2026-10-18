---
title: 快取模式
order: 5
category: 配置
description: 記憶體、Redis 和 Valkey 快取及憑據失效機制
---

# 快取模式

RenoP 預設使用記憶體快取。管理員可以在服務設定中選擇 Redis 或 Valkey。
快取模式的更改將在重啟後生效。

## 配置

```yaml
cache:
  mode: memory
  address: localhost:6379
  username: ""
  password: ""
  database: 0
  tls: false
  timeout_ms: 1000
```

`mode` 支援 `memory`、`redis` 和 `valkey`。`address` 使用 `host:port` 格式，IPv6 主機需要加方括號。
使用者名稱可選，支援密碼認證和 TLS。TLS 會驗證伺服器證書。
資料庫編號範圍為 0–65535，並且必須在所選快取服務中存在。
`timeout_ms` 範圍為 10–10000 毫秒，適用於連線、連線池等待、讀取和寫入。
連線池最多使用八個連線。配置外部模式時，啟動需要能夠連線外部快取。

## 快取資料

所選模式適用於製品後設資料內容、解析後的 Maven 後設資料、認證結果、資料庫賬號、
會話、資料和身份查詢、儲存庫快取策略、上游 Docker 令牌及 SPA 靜態資源內容。
生成的 HTML 頁面也使用所選模式。資料庫儲存、活動會話、鎖、連線和工作佇列
保留原有的歸屬及持久化方式。

外部快取值使用程序獨立金鑰加密並驗證完整性。快取鍵不包含憑據或請求路徑。
本地索引只保留容量淘汰和定向失效所需的欄位。
撤銷憑據時，即使遠端刪除失敗，也會丟棄本地引用。
在失效前開始的認證查詢無法重新填充快取。

原有快取容量和邏輯有效期仍然生效。檔案內容容量繼續由
`server.file_cache_size_mb` 控制。每個外部快取值最大 2 MiB，最長保留 24 小時。
檔案、策略及 SPA 快取的有效期為一小時。請在快取伺服器上配置總記憶體上限及淘汰策略。
RenoP 不會修改共享快取伺服器的設定。

快取重啟、淘汰、缺失、密文校驗失敗或執行期間連線失敗時，會回退到資料庫、儲存或生成邏輯。
連線失敗後會繞過共享快取五秒，再次嘗試連線。
RenoP 重啟會使用新的名稱空間和金鑰，舊值按有效期清除。快取不作為權威資料來源。

## 管理 API

```http
GET /api/settings/cache
PUT /api/settings/cache
POST /api/settings/cache/test
```

這些介面需要系統管理員或獲准使用 `admin:settings` 的令牌。
GET 和 PUT 響應不會返回已儲存的密碼。`password_configured` 表示是否已配置密碼。
`restart_required: true` 表示修改需要重啟 RenoP。密碼留空會保留原密碼。
`clear_password: true` 會移除原密碼。

PUT 接受上方展示的欄位。測試介面接受同樣的配置，密碼省略時保留已有密碼，
僅檢查連線，不儲存配置。請求體最大 8 KiB。
穩定錯誤碼包括 `cache_settings_invalid`、`cache_settings_save_failed` 和 `cache_connection_failed`。

快取賬號需要對 `renop:*` 執行 PING、SET、GETRANGE、DEL 的許可權，以及伺服器要求的認證和資料庫選擇命令許可權。
這些介面不配置 Sentinel 或叢集發現。

資料庫讀取快取會合並併發遠端查詢和快取未命中。遠端 I/O 在分片鎖之外執行。快取失效後，新請求不會加入舊的載入任務，舊結果也不能重新填充快取。憑據撤銷仍依靠有界的本地失效記錄。

索引負快取和原生索引解析記錄也使用所選快取後端。檔案與目錄歸屬、待發布隔離標記及私有內容引用仍以本地狀態為準。快取故障只會導致未命中，不能使已安裝檔案消失或暴露待發布內容。

快取鍵和條目後設資料採用單獨的有界預算，最低為 4 KiB。空值和長路徑不能繞過淘汰機制。
