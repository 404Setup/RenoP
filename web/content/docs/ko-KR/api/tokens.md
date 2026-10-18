---
title: API 토큰 및 사용자
order: 3
category: API 참조
description: 세분화된 API 토큰 수명 주기, 인증 경계 및 관리자 사용자 엔드포인트
---

# API 토큰 및 사용자

API 토큰은 하나의 계정이 소유한 지속 가능한 시스템 자격 증명입니다. RenoP는 각 256비트 무작위 비밀의
SHA-256 조회 다이제스트만 저장합니다. 일반 텍스트 값은 토큰이 생성되거나 순환될 때 한 번 반환되며 나중에
복구할 수 없습니다.

모든 요청은 두 가지 독립적인 검사를 통과해야 합니다.

- 토큰에는 엔드포인트에 필요한 기능이 포함되어야 합니다.
- 소유 계정은 대상 리소스에서 해당 작업을 수행하도록 계속 허용되어야 합니다.

따라서 계정의 역할이나 패키지 팀 멤버십 변경은 토큰을 다시 생성하지 않고도 적용됩니다.

## API 토큰 관리

요청 및 응답 본문은 `application/x-protobuf` 과 함께 바이너리 protobuf를 사용합니다.
JSON은 허용되지 않습니다. 아래 JSON 블록은 유선 페이로드가 아닌 디코딩된 필드를 보여줍니다. 생성 및 편집
사용 `APITokenRequest` ; 생성, 편집 및 회전 반환 `APITokenResult` . 목록은
`APITokenList` 또는 `APITokenScopes` 를 사용하고, 상태 변경은
`APITokenState` 를 사용합니다. 각 대상 항목에는 `values` 배열이 포함되어 있습니다.

계정이 두 번째 요소를 활성화하는 경우 모든 토큰 변형에는 새로운 확인이 필요합니다. 증명이 없는 요청은
`SECURITY_VERIFICATION_REQUIRED` 과 함께 HTTP 428을 반환합니다.
`SecurityVerificationRequest` 을
`POST /api/auth/profile/security/verify` 로 전송하여 `method` ,
`path` 및 `request_body` 의 원본 원시 바이트를 바인딩합니다. 새 TOTP 코드를 사용하거나
`POST /api/auth/profile/security/passkey/begin` 을 통해 보조 Passkey
어설션을 시작하세요. 원래 요청을 재시도할 때 `X-Renop-Security-Verification` 에 반환된
`verification_id` 을 보냅니다. 증명은 1분 후에 만료되며 해당 계정, 브라우저 세션, 계정 보안
스냅샷 및 정확한 변형에 대해 한 번만 유효합니다.

토큰 관리 엔드포인트에는 `renop_session` HttpOnly 브라우저 쿠키가 필요합니다. API 토큰,
비밀번호, `Authorization: Session` 및 쿼리 문자열 자격 증명은 토큰 비밀을 관리할 수
없습니다.

### 할당 가능한 범위 나열

`GET /api/auth/profile/api-tokens/scopes`

응답은 현재 계정으로 필터링됩니다. 관리자 범위는 일반 사용자에게 제공되지 않습니다.

```json
{
  "scopes": ["repository:read", "repository:publish", "package:metadata"],
  "target_kinds": {
    "repository:read": "repository",
    "repository:publish": "repository",
    "package:metadata": "package"
  },
  "target_limit": 128
}
```

### 토큰 생성

`POST /api/auth/profile/api-tokens`

```json
{
  "name": "CI publishing",
  "scopes": ["repository:read", "repository:publish"],
  "targets": {
    "repository:publish": {"values": ["releases"]}
  },
  "expires_at": 1798761600000
}
```

`expires_at` 은 생성 후 5분에서 5년 사이의 선택적 Unix-밀리초 타임스탬프입니다. null 또는
생략된 값은 만료 없이 토큰을 생성합니다. 계정은 최대 50개의 API 토큰을 소유할 수 있습니다.

```json
{
  "token": {
    "id": "07cdcf2e-0828-4a29-9817-cf771cc9fb0a",
    "name": "CI publishing",
    "scopes": ["repository:publish", "repository:read"],
    "targets": {"repository:publish": {"values": ["releases"]}},
    "created_at": 1787731200000,
    "expires_at": 1798761600000
  },
  "secret": "rnp_pat_EXAMPLE_REDACTED_COPY_THE_REAL_VALUE_ONCE"
}
```

### 목록 토큰 메타데이터

`GET /api/auth/profile/api-tokens`

응답에는 비밀이 아닌 메타데이터와 계정 제한이 포함되어 있습니다. 토큰 비밀은 포함되지 않습니다.

```json
{
  "tokens": [
    {
      "id": "07cdcf2e-0828-4a29-9817-cf771cc9fb0a",
      "name": "CI publishing",
      "scopes": ["repository:publish", "repository:read"],
      "targets": {"repository:publish": {"values": ["releases"]}},
      "created_at": 1787731200000,
      "expires_at": 1798761600000,
      "disabled": false
    }
  ],
  "limit": 50
}
```

### 토큰 편집

`PUT /api/auth/profile/api-tokens/{token_id}`

비밀을 수정하지 않고 기존 토큰의 표시 이름, 범위 또는 대상 제한 사항을 업데이트합니다.

```json
{
  "name": "CI publishing updated",
  "scopes": ["repository:read", "repository:publish", "package:metadata"],
  "targets": {
    "repository:publish": {"values": ["releases"]}
  }
}
```

엔드포인트는 업데이트된 토큰 메타데이터를 반환합니다.

```json
{
  "token": {
    "id": "07cdcf2e-0828-4a29-9817-cf771cc9fb0a",
    "name": "CI publishing updated",
    "scopes": ["package:metadata", "repository:publish", "repository:read"],
    "targets": {"repository:publish": {"values": ["releases"]}},
    "created_at": 1787731200000,
    "expires_at": 1798761600000
  }
}
```

### 토큰 회전

`POST /api/auth/profile/api-tokens/{token_id}/rotate`

이름, 범위, 대상 제한 사항을 유지하면서 토큰의 비밀을 다시 생성합니다. 이전 보안 비밀은 즉시 작동을
중지합니다.

```json
{
  "token": {
    "id": "07cdcf2e-0828-4a29-9817-cf771cc9fb0a",
    "name": "CI publishing updated",
    "scopes": ["package:metadata", "repository:publish", "repository:read"],
    "targets": {"repository:publish": {"values": ["releases"]}},
    "created_at": 1787731200000,
    "expires_at": 1798761600000
  },
  "secret": "rnp_pat_NEW_REGENERATED_SECRET_VALUE_COPY_ONCE"
}
```

### 토큰 상태 업데이트

`PUT /api/auth/profile/api-tokens/{token_id}/state`

API 토큰을 취소하지 않고 일시적으로 비활성화하거나 다시 활성화합니다.

```json
{
  "disabled": true
}
```

엔드포인트는 업데이트된 상태 확인을 반환합니다.

```json
{
  "disabled": true
}
```

### 토큰 취소

`DELETE /api/auth/profile/api-tokens/{token_id}`

취소에 성공하면 HTTP 204 콘텐츠 없음이 반환되고 캐시된 인증이 즉시 무효화됩니다.

## 활성 세션 및 IP 차단 관리

활성 브라우저 세션, Basic 인증 요청 및 API 토큰 액세스를 검토합니다. 최근 IP 주소를 추적하고 신뢰할
수 없는 클라이언트를 직접 차단하세요.

### 활성 세션 나열

`GET /api/auth/profile/sessions`

기기별로 통합된 활성 세션을 반환합니다. 각 세션에는 최대 10개의 최근 IP 주소가 포함됩니다.

```json
{
  "sessions": [
    {
      "public_id": "a1b2c3d4",
      "username": "alice",
      "ip": "192.168.1.100",
      "user_agent": "Mozilla/5.0 (Windows NT 10.0 Win64 x64)",
      "created_at": 1787731200000,
      "last_active": 1787734800000,
      "expires_at": 1788940800000,
      "current": true,
      "login_method": "password+totp",
      "recent_ips": ["192.168.1.100", "192.168.1.101"]
    }
  ]
}
```

### 활성 세션 취소

`DELETE /api/auth/profile/sessions/{session_id}`

식별자로 개별 세션을 취소합니다. 현재 장치를 활성 상태로 유지하면서 다른 모든 세션을 취소하려면:

`POST /api/auth/profile/sessions/revoke-others`

두 끝점 모두 성공 시 StatusOk와 함께 HTTP 200을 반환합니다.

### 차단된 IP 주소 관리

계정 수준 IP 차단은 특정 IP 주소가 계정에 로그인하는 것을 방지합니다.

현재 차단된 IP 주소를 나열합니다.

`GET /api/auth/profile/ip-bans`

```json
{
  "ips": ["203.0.113.195"]
}
```

새 IP 주소를 차단합니다.

`POST /api/auth/profile/ip-bans`

```json
{
  "ip": "203.0.113.195"
}
```

IP 주소 차단을 해제합니다.

`DELETE /api/auth/profile/ip-bans/{ip}`

## 스코프 참조

| 범위                  | 능력                                                                  |
|:----------------------|:----------------------------------------------------------------------|
| `repository:read`     | 저장소 카탈로그, 메타데이터, 파일, 이미지 및 버전 읽기                |
| `repository:publish`  | Maven, npm, Cargo, Docker, 파일 또는 청크 업로드 프로토콜을 통해 게시 |
| `repository:delete`   | 저장소 파일, 패키지 버전, 태그 또는 이미지 삭제                       |
| `package:create`      | 저장소 인증 후 새 npm/Cargo 패키지 또는 Docker 이미지 예약            |
| `package:metadata`    | 패키지 설명 및 기타 패키지 메타데이터 업데이트                        |
| `package:lifecycle`   | 패키지 및 버전 보관, 복원, 잡아당기기 또는 풀기                       |
| `team:manage`         | npm, Cargo, Docker 및 Maven 도메인 팀 및 초대 보기 및 관리            |
| `domain:read`         | 비공개 Maven 게시 도메인 구성 읽기                                    |
| `domain:create`       | Maven 게시 도메인 만들기                                              |
| `domain:verify`       | Maven-도메인 소유권 확인 요청 또는 강제                               |
| `domain:lifecycle`    | Maven 게시 도메인 폐쇄 또는 회수                                      |
| `messages:read`       | 계정의 메시지 센터 항목 읽기, 표시 및 제거                            |
| `account:read`        | 개인 계정 데이터 및 개인 감사 내역 읽기                               |
| `account:write`       | API를 통해 계정의 공개 프로필 업데이트                                |
| `statistics:read`     | 계정에 사용 가능한 쿼리 다운로드 통계                                 |
| `admin:users`         | 사용자 계정 및 로그인 장치 관리                                       |
| `admin:repositories`  | 저장소 관리 및 저장소 색인 재구축                                     |
| `admin:settings`      | 시스템 설정 및 진단 관리                                              |
| `admin:audit`         | 관리자가 볼 수 있는 감사 및 상태 데이터 읽기 또는 지우기              |
| `admin:notifications` | 관리자 알림 작성                                                      |
| `admin:updates`       | 시스템 업데이트 확인, 업로드, 설치 및 다시 시작                       |
| `admin:statistics`    | 시스템 전체 다운로드 통계 쿼리                                        |

`admin:*` 범위는 관리자만 생성할 수 있으며 소유 계정이 해당 역할을 잃으면 즉시 관리자 작업 승인을
중지합니다.

## 토큰 사용

범위가 지정된 API 자동화를 위해 베어 토큰을 Bearer 자격 증명으로 사용합니다.

```http
Authorization: Bearer rnp_pat_REDACTED
```

패키지 클라이언트는 API 토큰과 함께 Basic 인증을 비밀번호로 사용해야 합니다. Basic 인증에는 사용자
로그인 비밀번호가 허용되지 않습니다. 권한은 토큰에 구성된 범위를 엄격하게 따릅니다.

```http
Authorization: Basic YWxpY2U6cm5wX3BhdF9SRURBQ1RFRF9UT0tFTg==
```

npm 클라이언트는 `_authToken` 또는 Basic 인증을 통해 토큰을 보냅니다. Cargo은
Authorization 헤더로 보냅니다. Docker는 단기 액세스를 위해 `GET /v2/token` 에서 자격
증명을 교환합니다.

## 호환 엔드포인트

관리자 사용자 작업은 `GET /api/tokens` 에서 사용할 수 있습니다. 레거시 엔드포인트
`POST /api/auth/profile/token` 는 이전 버전과의 호환성을 위해 계속 사용할 수 있습니다.
새로운 통합은 세분화된 프로필 엔드포인트를 사용해야 합니다.
