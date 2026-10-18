---
title: 외부 요청 프록시
order: 4
category: 설정
description: 이름이 있는 HTTP, HTTPS, SOCKS5 프록시와 미러별 경로 선택
---

# 외부 요청 프록시 설정

RenoP가 Maven Central, crates.io, Docker 레지스트리, GitHub, GitLab, GPG 키 서버에
통제된 외부 경로로 접근해야 할 때 프록시를 설정하세요.
프로세스는 경로 정책별로 크기가 제한된 HTTP 전송 객체를 공유합니다.

## 설정 스키마

```yaml
proxy:
  selected: "corp_http"
  proxies:
    - name: "corp_http"
      url: "http://10.0.0.1:8080"
      username: "proxy-user"
      password: "proxy-password"
    - name: "socks_proxy"
      url: "socks5://10.0.0.2:1080"
      username: ""
      password: ""
```

`selected`는 전역 기본값이며 빈 값은 직접 연결입니다. 이름이 있는 프록시는 최대 16개이며 이름은 고유해야 합니다.
URL은 `http`, `https`, `socks5`를 지원하고 적절한 호스트·포트를 포함해야 합니다.
자격 증명, 경로, 쿼리, fragment는 포함할 수 없습니다. 자격 증명은 `username`, `password`에만 넣으세요.

## 경로 선택 동작

| 선택자      | 결과                               |
|:------------|:-----------------------------------|
| `""`        | 전역 `proxy.selected` 값 상속      |
| `direct`    | 모든 프록시 우회                   |
| 프록시 이름 | 정확히 일치하는 설정된 프록시 사용 |

선택 프록시나 자격 증명을 바꾸면 관련 풀 클라이언트를 무효화합니다.
알 수 없는 선택자는 직접 연결로 조용히 대체하지 않고 거부합니다.

## 미러별 선택

각 저장소 미러의 `proxy` 필드로 전역 경로를 재정의할 수 있습니다.

```yaml
repositories:
  releases:
    name: releases
    format: maven
    mirrors:
      - name: "maven-central"
        url: "https://repo1.maven.org/maven2"
        proxy: "corp_http"
      - name: "internal"
        url: "https://mirror.internal/maven"
        proxy: "direct"
      - name: "default-route"
        url: "https://plugins.gradle.org/m2"
        proxy: ""
```

전역 프록시를 통과하면 안 되는 내부 서비스에는 `direct`를 쓰세요. 미러 URL과 로그에 비밀 값을 넣지 마세요.
