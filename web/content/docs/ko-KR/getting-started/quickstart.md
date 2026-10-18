---
title: 빠른 시작
order: 3
category: 시작하기
description: 첫 실행, 관리자 생성, 상태 확인, 저장소 만들기
---

# 빠른 시작

## 서버 시작

첫 실행 시 RenoP는 데이터베이스에 최고 관리자 `admin`을 만듭니다. 비밀번호를 명시적으로 설정하세요.

```bash
# Linux / macOS
RENOP_DEFAULT_ADMIN_PASSWORD='your-admin-password' ./renop

# Windows (PowerShell)
$env:RENOP_DEFAULT_ADMIN_PASSWORD='your-admin-password'
.\renop.exe
```

환경 변수가 없으면 임의 비밀번호를 생성해 표준 출력에 한 번 표시합니다. 즉시 보관한 뒤
`http://localhost:3000`을 여세요. 기본 수신 주소는 `0.0.0.0:3000`입니다. 운영 환경에는 TLS나 신뢰할 수 있는
역방향 프록시를 사용하세요.

## 저장소 만들기

새 설치에는 저장소가 없습니다. 관리자로 로그인하고 저장소 관리에서 하나씩 명시적으로 만드세요.
클라이언트 설정 전에 이름, 프로토콜, 공개 범위, 스토리지, 게시 정책을 선택합니다. `releases`, `snapshots`,
`private`은 예시일 뿐 자동 생성되는 경로가 아닙니다. Maven, npm, Cargo, Docker, Conan, Conda, APK, apt,
rpm/yum, `files` 모두 같은 명시적 설정 절차를 사용합니다.

저장소 정의는 애플리케이션 데이터베이스에 저장합니다. 기존 `repositories.yaml`은 커밋된 저장소 설정이
없을 때만 가져온 뒤 보관 파일로 이동합니다. 빈 목록을 의도적으로 저장했다면 재시작 후에도 비어 있습니다.
보관된 YAML을 편집해도 실행 중인 설정은 바뀌지 않습니다.

Docker 이미지와 npm 패키지는 클라이언트 push 전에 저장소 페이지에서 예약해야 합니다. Cargo 이름은 원격
이름 검사가 성공한 뒤에만 만듭니다. Maven 게시는 계정 메뉴에서 검증한 도메인도 필요합니다.

## 상태 확인

```bash
curl -s http://localhost:3000/api/status/health
# Output: "UP"
```

protobuf 실행 지표는 `/api/status/instance`를 사용하세요. 상태 확인 성공은 프로세스가 응답한다는 뜻일 뿐입니다.
운영 요청을 받기 전에 실제 인증된 작업으로 데이터베이스와 설정된 스토리지를 확인하세요.

## 주요 환경 변수

| 변수                           | 기본값              | 용도                                                 |
|:-------------------------------|:--------------------|:-----------------------------------------------------|
| `RENOP_SETTINGS_DB`            | `renop-settings.db` | 기본 설정 경로                                       |
| `RENOP_REPOSITORIES`           | `repositories.yaml` | 기존 설정 가져오기 경로; 데이터베이스 초기화 후 무시 |
| `RENOP_INDEX`                  | `index.json`        | 영속 파일 인덱스 스냅샷 경로                         |
| `RENOP_DEFAULT_ADMIN_PASSWORD` | 한 번 생성          | 계정이 없을 때 최초 `admin` 비밀번호                 |

계정, 세션, 팀, API 토큰, 감사 기록, 메시지는 데이터베이스 데이터이며 YAML 경로 환경 변수가 없습니다.

## 다음 단계

- [설정 개요](../configuration/overview.md) — TLS, 데이터베이스, 프록시, 미리보기, 업데이트
- [저장소와 미러](../configuration/repositories.md) — 엔진, 공개 범위, 원격 원본, 마이그레이션, S3
- [Maven 및 Gradle](../guides/maven-client.md) — 게시 도메인 검증과 JVM 클라이언트 설정
- [Cargo 레지스트리](../guides/cargo-registry.md) — Cargo 저장소 생성과 crate 게시
- [Docker 레지스트리](../guides/docker-registry.md) — push 전 이미지 생성과 Docker·Podman 설정
- [npm 레지스트리](../guides/npm-registry.md) — 패키지 예약과 npm 호환 클라이언트 설정
