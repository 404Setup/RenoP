---
title: 反向代理
order: 2
category: 部署
description: 使用 Nginx 與 Caddy 進行 TLS 終止、流式傳輸與可信客戶端 IP 轉發
---

# 反向代理

可用反向代理處理 HTTPS，再將請求轉送到 RenoP。下列 Nginx 與 Caddy 範例保留串流上傳；只有設定的代理位址才應獲得轉送用戶端 IP
標頭的信任。

## Nginx

```nginx
server {
    listen 80;
    server_name renop.example.com;
    return 301 https://$host$request_uri;
}

server {
    listen 443 ssl http2;
    server_name renop.example.com;

    ssl_certificate     /etc/ssl/certs/renop.example.com.crt;
    ssl_certificate_key /etc/ssl/private/renop.example.com.key;

    # Allow large artifact uploads
    client_max_body_size 0;

    location / {
        proxy_pass http://127.0.0.1:3000;
        proxy_http_version 1.1;

        proxy_set_header Host $http_host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;

        # Disable buffering for real-time streaming
        proxy_request_buffering off;
        proxy_buffering off;

        proxy_read_timeout 600s;
        proxy_send_timeout 600s;
    }
}
```

必須保留 Docker 使用的 `Location`、`Range`、`Content-Range` 與 `Docker-Upload-UUID` 請求頭。釋出大型製品時，
代理的正文上限不可低於 RenoP 限制。

## Caddy

```caddy
renop.example.com {
    reverse_proxy 127.0.0.1:3000 {
        flush_interval -1
    }
}
```

Caddy 自動管理 TLS。`flush_interval -1` 可避免延遲流式響應。

### 自動配置

在 RenoP 的部署目錄中執行安裝命令。程式會搜尋常見位置中的 Caddyfile，呼叫 Caddy 校驗新站點，然後以事務方式
更新 Caddyfile 和設定資料庫，失敗時回滾並重載 Caddy。同時，`renop-settings.db` 會同步公開主機名、迴環監聽地址和由 Caddy 接管的
TLS 設定。

```bash
./renop --install-caddy --hostname renop.example.com

# Explicit paths or offline preparation
./renop --install-caddy --hostname renop.example.com \
  --caddyfile /etc/caddy/Caddyfile \
  --settings-db /opt/renop/renop-settings.db \
  --skip-reload
```

命令成功後需重啟 RenoP。正常部署不要傳入 `--skip-reload`。當系統中找不到 Caddy 執行檔時，離線模式會明確
跳過 Caddy 校驗與過載。

## RenoP 信任配置

只配置公開主機名及由自己控制的代理 CIDR：

```yaml
server:
  domains:
    - "renop.example.com"
  trusted_proxies:
    - "127.0.0.1"
    - "10.0.0.0/8"
  cdn_ip_header: "X-Forwarded-For" # or "CF-Connecting-IP" for Cloudflare
```

直接連線來源不受信任時，RenoP 會忽略轉發 IP 請求頭。過寬的信任範圍會允許客戶端偽造行為日誌與速率限制所
使用的 IP。
