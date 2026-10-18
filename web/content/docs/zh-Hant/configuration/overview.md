---
title: 配置概覽
order: 1
category: 配置
description: 配置檔案、服務設定、儲存、代理、品牌與更新策略
---

# 配置概覽

RenoP 將系統設定儲存在私有 SQLite 資料庫 `renop-settings.db`，通過 `RENOP_SETTINGS_DB` 指定路徑。請在管理員設定頁面調整監聽
IP、埠和應用資料庫連線。監聽配置變更需重啟。法律文件合併到前端設定，索引控制合併到儲存設定。下文示例僅描述儲存的欄位，不要建立或編輯
YAML 配置檔案。

設定導航合併為外觀與政策、賬戶與登入、釋出管理、儲存與快取、服務與網路以及郵件分類。各子頁仍獨立保留草稿和儲存。

僅首次啟動時匯入已有的 `config.yaml`（或 `RENOP_CONFIG` 指定的檔案），提交後歸檔。之後只使用資料庫快照。請同時備份設定資料庫和應用資料庫。加密金鑰儲存在設定資料庫中。

## 配置檔案

| 檔案                | 覆蓋變數            | 用途                                             |
|:--------------------|:--------------------|:-------------------------------------------------|
| `renop-settings.db` | `RENOP_SETTINGS_DB` | 服務、資料庫、文件預覽、代理、前端、審計與更新器 |
| 資料庫              | 資料庫 DSN          | 倉庫引擎、可見性、映象、Maven 策略與 S3          |
| `index.json`        | `RENOP_INDEX`       | 持久化檔案索引快照，必要時可從儲存重建           |

賬號、API Token、會話、團隊、行為日誌與訊息均儲存在資料庫中，不通過 YAML 配置。配置檔案和資料庫備份可能
包含憑據，應只允許服務賬號讀取。

倉庫定義包含在資料庫備份中。只有資料庫尚無倉庫配置時才匯入舊 YAML，已有配置不會被覆蓋。
如需回退到舊版 RenoP，請另外保留遷移歸檔。

## 儲存的設定欄位

### 儲存與文件預覽

```yaml
storage_path: "storage"
enable_javadoc_preview: true
javadoc_extract_path: ""
max_javadoc_size_mb: 48
enable_cargodoc_preview: true
cargodoc_extract_path: ""
max_cargodoc_size_mb: 128
```

提取路徑留空時使用平臺快取目錄。通過 `/javadoc` 或 `/cargodoc` 暴露內容前，會校驗歸檔路徑與大小限制。

### `server` 網路與安全

```yaml
server:
  host: "0.0.0.0"
  port: 3000
  ssl_enabled: false
  ssl_cert_path: ""
  ssl_key_path: ""
  domains: ["localhost"]
  cors_origins: []
  file_cache_size_mb: 16
  max_active_requests: 512
  trusted_proxies: []
  cdn_ip_header: "X-Forwarded-For"
  debug_mode: false
  gpg:
    key_servers: ["https://keys.openpgp.org", "https://keyserver.ubuntu.com"]
```

`domains` 提供公開主機名與預設 CORS 主機。`cors_origins` 可增加精確 Origin、主機或通配主機，`*` 表示允許
全部 Origin。只有直接連線來源匹配 `trusted_proxies` 時才信任轉發客戶端 IP 請求頭。主機、埠、TLS、
除錯模式及部分快取設定變更要求重啟。

GitHub OAuth 同樣儲存在 `server.github_oauth` 下。應通過介面配置 Client ID 與只寫 Secret。

其他 [OAuth 服務](../security/oauth-login.md)通過 `server.oauth_providers` 配置。後臺編輯器提供官方預設，儲存但不回傳憑據，並立即將新配置應用於新的授權。

### `database` 資料庫連線

```yaml
database:
  driver: "sqlite3"
  dsn: "renop.db"
  max_open_conns: 25
  max_idle_conns: 25
  conn_max_lifetime_sec: 300
```

支援 `sqlite3`（或 `sqlite`）、`mysql`、`postgres` 與原生 `clickhouse`。詳見[資料庫配置](./database.md)。

### `proxy` 出站路由

```yaml
proxy:
  selected: ""
  proxies:
    - name: "corp_proxy"
      url: "http://proxy.internal:8080"
      username: ""
      password: ""
```

最多配置 16 個 HTTP、HTTPS 或 SOCKS5 代理。詳見[出站代理配置](./outbound-proxy.md)。

### `frontend` 品牌設定

```yaml
frontend:
  id: "renop"
  title: "RenoP Package Registry"
  description: "Self-hosted package repository"
  organization_website: ""
  organization_logo: "/svg/logo.svg"
  background_url: ""
  font_preset: "system"
  font_url: ""
  icp_license: ""
  public_security_filing: ""
```

品牌 URL 使用前會被校驗。背景圖必須滿足 WebP 格式與大小策略。
`font_preset` 支援 `system`、`inter`、`noto_sans`、`open_sans`、`source_sans` 和 `custom`。預設使用本機
已安裝字型。自定義值可使用 WOFF2、WOFF、TTF 檔案直鏈或 Google Fonts CSS URL。資源在後臺載入，主要字型
完整可用後才會啟用，因此不會阻塞首次渲染。

### `updater` 更新策略

```yaml
updater:
  channel: "release"
  mode: "manual"
```

`channel` 為 `release` 或 `nightly`。`mode` 為 `manual`、`auto_check` 或 `auto_install`。自動檢查由程序級排程器
合併執行，結果通過訊息中心傳送給管理員。

[法律文件與 Cookie 偏好](./legal.md)
