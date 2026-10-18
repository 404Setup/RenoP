---
title: 설정 개요
order: 1
category: 설정
description: 설정 저장소, 서버 설정, 스토리지, 프록시, 브랜딩 및 업데이트
---

# 설정 개요

RenoP는 `RENOP_SETTINGS_DB`로 선택하는 비공개 SQLite 데이터베이스 `renop-settings.db`에 시스템 설정을 저장합니다.
수신 IP·포트와 애플리케이션 데이터베이스 연결을 포함해 관리자 설정 페이지에서 편집하세요.
수신 설정 변경에는 재시작이 필요합니다. 법률 문서는 프런트엔드, 인덱스 제어는 스토리지 항목에 있습니다.
아래 예시는 저장되는 필드를 설명합니다. YAML 설정 파일을 만들거나 편집하지 마세요.

설정 탐색 메뉴는 외관·정책, 계정·로그인, 게시, 스토리지·캐시, 서비스·네트워크, 메일로 나뉩니다.
각 하위 페이지의 초안과 저장은 독립적으로 유지됩니다.

최초 시작 때만 기존 `config.yaml` 또는 `RENOP_CONFIG`를 가져오고 커밋 후 보관 파일로 옮깁니다.
이후에는 데이터베이스 스냅샷만 사용합니다. 설정 데이터베이스와 애플리케이션 데이터베이스를 모두 백업하세요.
암호화 키는 설정 데이터베이스에 보관됩니다.

## 설정 파일

| 파일                | 재정의              | 용도                                                               |
|:--------------------|:--------------------|:-------------------------------------------------------------------|
| `renop-settings.db` | `RENOP_SETTINGS_DB` | 서버, 데이터베이스, 미리보기, 프록시, 프런트엔드, 감사 및 업데이터 |
| 데이터베이스        | 데이터베이스 DSN    | 저장소 엔진, 공개 여부, 미러, Maven 정책 및 S3                     |
| `index.json`        | `RENOP_INDEX`       | 필요 시 스토리지에서 다시 구성하는 영속 파일 인덱스 스냅샷         |

계정, API 토큰, 세션, 팀, 감사 로그, 메시지는 데이터베이스 레코드입니다. YAML로 설정하지 않습니다.
설정과 데이터베이스 백업에는 자격 증명이 포함될 수 있으므로 서비스 계정만 읽을 수 있게 하세요.

저장소 정의는 데이터베이스 백업에 포함됩니다. 레거시 YAML은 데이터베이스에 저장소 설정이 없을 때만 가져오며
기존 스냅샷을 덮어쓰지 못합니다. 이전 RenoP로 롤백해야 한다면 마이그레이션 보관 파일도 별도로 보존하세요.

## 저장되는 설정 필드

### 스토리지와 문서 미리보기

```yaml
storage_path: "storage"
enable_javadoc_preview: true
javadoc_extract_path: ""
max_javadoc_size_mb: 48
enable_cargodoc_preview: true
cargodoc_extract_path: ""
max_cargodoc_size_mb: 128
```

추출 경로가 비어 있으면 플랫폼 캐시 디렉터리를 사용합니다.
`/javadoc` 또는 `/cargodoc`에서 콘텐츠를 공개하기 전에 경로와 크기 제한을 검증합니다.

### `server` 네트워크와 보안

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

`domains`는 공개 호스트 이름과 기본 CORS 호스트를 지정합니다.
`cors_origins`에는 정확한 출처, 호스트 또는 와일드카드 호스트를 추가할 수 있으며 `*`는 모든 출처를 허용합니다.
바로 연결된 피어가 `trusted_proxies`와 일치할 때만 전달된 클라이언트 IP 헤더를 신뢰합니다.
호스트, 포트, TLS, 디버그 모드 및 일부 캐시 변경에는 재시작이 필요합니다.

GitHub OAuth도 `server.github_oauth`에 저장됩니다. UI에서 클라이언트 ID와 쓰기 전용 비밀 값을 설정하세요.

다른 [OAuth 제공자](../security/oauth-login.md)는 `server.oauth_providers`로 설정합니다.
관리자 편집기는 공식 사전 설정을 제공하고 저장된 자격 증명을 반환하지 않으며
변경 사항을 새 인증 요청에 즉시 적용합니다.

### `database` 연결

```yaml
database:
  driver: "sqlite3"
  dsn: "renop.db"
  max_open_conns: 25
  max_idle_conns: 25
  conn_max_lifetime_sec: 300
```

지원 드라이버는 `sqlite3` 또는 `sqlite`, `mysql`, `postgres`, 네이티브 `clickhouse`입니다.
[데이터베이스 설정](./database.md)을 참고하세요.

### `proxy` 외부 요청 경로

```yaml
proxy:
  selected: ""
  proxies:
    - name: "corp_proxy"
      url: "http://proxy.internal:8080"
      username: ""
      password: ""
```

목록에는 HTTP, HTTPS 또는 SOCKS5 프록시를 최대 16개 설정할 수 있습니다.
[외부 요청 프록시 설정](./outbound-proxy.md)을 참고하세요.

### `frontend` 브랜딩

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

브랜딩 URL은 사용 전에 검증합니다. 배경 이미지는 WebP 형식과 크기 정책을 충족해야 합니다.
`font_preset`은 `system`, `inter`, `noto_sans`, `open_sans`, `source_sans`, `custom` 중 하나입니다.
사전 설정은 로컬 설치 글꼴을 사용합니다. 사용자 지정 값은 WOFF2, WOFF, TTF 직접 리소스 또는
Google Fonts CSS URL일 수 있습니다. 비동기로 가져오고 기본 글꼴 모음이 로드된 뒤 활성화하므로 초기 렌더링을 막지 않습니다.

### `updater` 정책

```yaml
updater:
  channel: "release"
  mode: "manual"
```

`channel`은 `release` 또는 `nightly`, `mode`는 `manual`, `auto_check`, `auto_install`입니다.
자동 확인은 프로세스 공통 스케줄러에서 합쳐 처리합니다. 업데이트 결과는 메시지 센터를 통해 관리자에게 전달됩니다.

[법률 문서와 쿠키 선택](./legal.md)
