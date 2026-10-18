---
title: 역방향 프록시 설정
order: 2
category: 배포
description: TLS 종료와 스트리밍을 위한 Nginx 및 Caddy 역방향 프록시 설정
---

# 역방향 프록시 설정

리버스 프록시에서 HTTPS를 종료하고 요청을 RenoP로 전달할 수 있습니다. 아래 Nginx와 Caddy 예시는 스트리밍 업로드를 유지합니다. 전달된 클라이언트 IP 헤더는 설정된 프록시 주소에서만 신뢰하세요.

## Nginx 설정

큰 아티팩트와 Docker 레이어를 스트리밍하려면 버퍼와 본문 제한을 조정하세요.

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

## Caddy 설정

```caddy
renop.example.com {
    reverse_proxy 127.0.0.1:3000 {
        flush_interval -1
    }
}
```

### 자동 설치

RenoP 배포 디렉터리에서 설치 명령을 실행하세요. 표준 Caddyfile 위치를 찾고 Caddy 실행 파일로 새 사이트를
검증한 뒤 Caddyfile과 설정 데이터베이스를 갱신하고 Caddy를 다시 로드합니다. 실패하면 롤백합니다.
`renop-settings.db`는 선택한 공개 호스트, 루프백 수신 주소, Caddy 관리 TLS에 맞게 동기화됩니다.

```bash
./renop --install-caddy --hostname renop.example.com

# Explicit paths or offline preparation
./renop --install-caddy --hostname renop.example.com \
  --caddyfile /etc/caddy/Caddyfile \
  --settings-db /opt/renop/renop-settings.db \
  --skip-reload
```

성공한 뒤 RenoP를 재시작하세요. 일반 운영에서는 `--skip-reload`를 생략하세요. 오프라인 모드는 Caddy
실행 파일을 찾지 못하면 의도적으로 Caddy 검증을 생략합니다.

## RenoP 신뢰 설정

요청 제한과 감사에 실제 클라이언트 IP를 유지하려면 `renop-settings.db`에서 신뢰 프록시를 설정하세요.

```yaml
server:
  domains:
    - "renop.example.com"
  trusted_proxies:
    - "127.0.0.1"
    - "10.0.0.0/8"
  cdn_ip_header: "X-Forwarded-For" # or "CF-Connecting-IP" for Cloudflare
```
