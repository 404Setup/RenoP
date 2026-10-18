---
title: API 개요
order: 1
category: API 참조
description: 경로, 인증 정보, 바이너리 protobuf와 응답 처리
---

# RenoP HTTP API

RenoP는 관리 API, 패키지 클라이언트 프로토콜과 OAuth 인증 API를 제공합니다. 기본 로컬 주소는 `http://localhost:3000`입니다.

[클라이언트 통합](./client-integration.md)에서 인증 정보와 인코딩을 확인하고 [API 참조](/api)에서 엔드포인트를 찾으세요. [OpenAPI 명세](/assets/openapi.yaml)도
다운로드할 수 있습니다.

## API 경로 구조

| 경로 접두어                       | 목적                                         |
|:----------------------------------|:---------------------------------------------|
| `/api/*`                          | 관리 API(인증, 토큰, 설정, 상태, 메시지)     |
| `/{repo}/*`                       | Maven/files 저장 또는 형식별 패키지 프로토콜 |
| `/{npm-repo}/*`                   | npm 패키지, tarball, 게시, dist-tags 및 검색 |
| `/index/*` 또는 `/{repo}/index/*` | Cargo sparse 인덱스 끝점                     |
| `/v2/*`                           | Docker & OCI 배포 사양 v2 엔드포인트         |
| `/javadoc/*`                      | Javadoc 온라인 HTML 뷰어                     |
| `/cargodoc/*`                     | Cargodoc 온라인 HTML 뷰어                    |

## Wire 형식 및 Protobuf

### 문서화 규칙

모든 엔드포인트 참조에는 HTTP 메서드 및 경로, 자격 증명 유형, 권한/범위, 제한된 요청 및 응답 메시지,
성공/오류 상태, 내구성 상태에 대한 영향이 명시되어 있습니다. 코드 펜스는 언어를 전달합니다. 헤더에는 `http Request` 및 `http Response`, 스키마에는 `protobuf`, 사람이 읽을 수
있는 메시지
필드에는 `json Decoded protobuf`, 실행 가능한 클라이언트 명령에는 `bash`를 사용합니다.
디코딩된 JSON 예제는 선언된 연결 형식을 변경하지 않습니다. 세션 쿠키나 실제 비밀을 예시에 붙여넣지 마세요.
패키지 생태계 예외는 명시적으로 자체 형식을 지정합니다.

보안 정책 및 해당 protobuf 메시지는 [로그인 및 토큰 보안](./login-security.md)에
색인화되어 있습니다.

스키마 지원 관리 API는 바이너리 protobuf를 사용합니다. `Content-Type: application/x-protobuf`을 보냅니다. 요청은 `application/protobuf` 및
`application/octet-stream`도 허용하며 누락된 Content-Type의 기본값은
protobuf입니다. JSON 요청 본문은 엔드포인트별 `400` 또는 `415` 오류로 인해 거부됩니다. 응답은
항상 `application/x-protobuf`를 사용합니다. `Accept`은 JSON을 활성화하지 않습니다.
배포된 릴리스에 대해 `proto/api/v1/api.proto`의 메시지 정의를 사용합니다.

제어 요청은 1 MiB로 제한되며 더 작은 엔드포인트 제한이 유지됩니다. protobuf 메시지와 함께 제공되는
JSON 예제는 JSON Wire 형식이 아닌 디코딩된 필드를 보여줍니다. JSON 전용 엔드포인트, 기본
레지스트리 프로토콜, 원시 업로드 부분, 상태 텍스트 및 엔드포인트별 오류는 선언된 표현을 유지합니다.

관리 승인은 `Content-Length`이 없는 요청을 포함하여 처리기가 본문을 버퍼링하기 전에 본문을
확인합니다. 대형 요청은 `413`을 반환합니다. 법률 문서 설정은 더 큰 문서 예산을 유지합니다. 아바타,
업데이터, MMDB 및 원시 업로드 부분 엔드포인트는 자체 업로드 제한을 적용합니다. Docker blob은
스트림을 준비 파일에 업로드하고 읽기 또는 쓰기에 실패하면 성공을 보고하는 대신 불완전한 업로드를 삭제합니다.

## 인증 전송

- **브라우저 쿠키**: `renop_session=<session_id>`; HttpOnly 세션 비밀은 헤더나 URL에서 허용되지 않습니다.
- **Bearer API 토큰**: `Authorization: Bearer <token>`; 엔드포인트 범위는 계정 권한과 교차됩니다.
- **패키지 프로토콜에 대한 Basic 인증**: `Authorization: Basic <base64(user:api_token)>`.

기본 자격 증명은 관리 API를 호출할 수 없습니다. 쿼리 문자열 자격 증명 및 `Authorization: Session`이 거부됩니다.

## HTTP 상태 코드

| 코드                      | 의미           | 설명                                                  |
|:--------------------------|:---------------|:------------------------------------------------------|
| `200 OK`                  | 성공           | 응답 본문으로 요청 성공                               |
| `201 Created`             | 생성됨         | 리소스 또는 업로드 작업이 성공적으로 초기화되었습니다 |
| `204 No Content`          | 성공           | 응답 본문 없이 요청 성공                              |
| `400 Bad Request`         | 잘못된 요청    | 잘못된 매개변수 또는 본문 형식                        |
| `401 Unauthorized`        | 무단           | 인증 자격 증명이 없거나 유효하지 않음                 |
| `403 Forbidden`           | 금지           | 권한이 부족하거나 IP가 일시적으로 금지됨              |
| `404 Not Found`           | 찾을 수 없음   | 리소스를 찾을 수 없음                                 |
| `409 Conflict`            | 충돌           | 아티팩트가 이미 존재하므로 덮어쓸 수 없습니다         |
| `429 Too Many Requests`   | 요청 빈도 제한 | 요청 비율이 구성된 제한을 초과함                      |
| `503 Service Unavailable` | 과부하         | 최대 활성 동시 요청에 도달함                          |

## API 참조 색인

### 시작하기

- [HTTP API 통합](./client-integration.md)

### 인증과 보안

- [인증 API](./authentication.md)
- [API 토큰 및 사용자](./tokens.md)
- [로그인 및 토큰 보안](./login-security.md)
- [OAuth 인가 서버](./oauth-server.md)

### 패키지 프로토콜

- [저장 및 업로드 API](./storage.md)
- [Maven 레지스트리 API](./maven.md)
- [Cargo 레지스트리 API](./cargo.md)
- [npm 레지스트리 API](./npm.md)
- [Docker / OCI 레지스트리 v2 API](./docker.md)
- [GPG 암호화 API](./gpg.md)

### 서버 운영

- [설정 API](./settings.md)
- [상태 및 원격 측정 API](./status.md)
- [내부 업데이트 API](./updater.md)
- [글로벌 및 활동 로그](./logs.md)
- [통계 API 다운로드](./statistics.md)
- [속도 제한 및 방어](./rate-limit.md)

### 팀, 메시지와 할당량

- [글로벌 팀](./global-teams.md)
- [티켓 API](./tickets.md)
- [메시지 센터 API](./messages.md)
- [트래픽 풀 및 카드 재설정](./traffic.md)
- [게시 할당량](./publication-quotas.md)
