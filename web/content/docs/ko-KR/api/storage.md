---
title: 저장 및 업로드 API
order: 10
category: API 참조
description: 직접 저장소 작업 및 제한된 재개 가능 업로드
---

# 저장 및 업로드 API

직접 스토리지 경로는 Maven, `files` 및 관리형 기본 리포지토리에 적용됩니다. npm, Cargo 및
Docker은 기본 프로토콜 API를 사용합니다. 모든 변형은 API 토큰 범위, 저장소 권한, 저장소 형식 및
Maven 도메인 정책을 기준으로 확인됩니다.

## 직접 저장소 운영

표준 경로는 `/{repo}/{path...}` 입니다. 읽기는 HTTP 유효성 검사기와 바이트 범위를 지원합니다.
`HIDDEN` 저장소는 목록에 없지만 정확한 경로는 계속 읽을 수 있습니다. `PRIVATE` 저장소에는 승인이
필요합니다.

### 다운로드

- **요청**: `GET /{repo}/{path}` 또는 `HEAD /{repo}/{path}`
- 누락된 로컬 파일은 활성화된 미러를 통해 해결되고 구성된 캐시 정책으로 스트리밍될 수 있습니다.

### 업로드

- **요청**: `PUT /{repo}/{path}`
- **인증**: `repository:publish`이 포함된 API 토큰 및 현재 쓰기/도메인 권한 Basic은 계정 비밀번호를 허용하지 않습니다.
- Maven는 확인된 도메인에서 유효한 좌표와 메타데이터만 허용합니다. `files`는 삭제된 임의 경로를 허용합니다.
  교체를 지원합니다.

### 삭제

- **요청**: `DELETE /{repo}/{path}`
- **인증**: `repository:delete` 또는 다른 허용된 자격 증명과 현재 삭제 권한이 포함된 API 토큰입니다.

## 재개 가능한 청크 업로드

청크 업로드는 protobuf 메타데이터와 원시 바이너리 부분을 사용합니다. 서버는 최종 대상을 소유하고, 부분
크기와 세션 수를 제한하고, 버려진 임시 파일을 삭제합니다.

### 초기화

- **경로**: `POST /api/upload/chunked/`
- **콘텐츠 유형**: `application/x-protobuf`(바이너리 `ChunkedUploadInitRequest` 포함); JSON은 허용되지 않습니다.
- `purpose`은 `storage` 또는 `updater`입니다. 저장소 `path`에는 저장소 이름이 포함됩니다.

다음 예에서는 JSON 요청이 아닌 디코딩된 필드를 보여줍니다. 성공하면 `upload_id` ,
`chunk_size` , `chunk_count` 및 `purpose` 가 포함된 이진수
`ChunkedUploadInitResponse` 이 반환됩니다.

```json
{
  "purpose": "storage",
  "filename": "app-1.0.0.jar",
  "size": 524288000,
  "path": "releases/com/example/app/1.0.0/app-1.0.0.jar",
  "generate_checksums": true,
  "chunk_size": 4194304,
  "gpg_signature_expected": false
}
```

### 부품 업로드

- **경로**: `PUT /api/upload/chunked/{upload_id}/{index}`
- **콘텐츠 유형**: `application/octet-stream`.
- 부분이 동시에 실행될 수 있습니다. 이미 허용된 인덱스를 다시 시도하는 것은 멱등적입니다. 길이가 잘못된 부분은
  거부되었습니다.

### 완료 또는 중단

- **완료**: `POST /api/upload/chunked/{upload_id}/complete`
- **중단**: `DELETE /api/upload/chunked/{upload_id}`
- 완료는 단일 승자입니다. 모든 부분을 확인하고 인증을 다시 확인하며 저장소 게이트를 통해 커밋합니다.

성공하면 바이너리 `ChunkedUploadCompleteResponse` 가 반환됩니다. 다음 예는 디코딩된
필드를 보여줍니다. 중단하면 `204 No Content` 이 반환됩니다.

```json
{
  "status": "created",
  "message": "",
  "path": "releases/com/example/app/1.0.0/app-1.0.0.jar",
  "release_id": ""
}
```

Maven에 GPG가 필요한 경우 게시가 격리된 상태에서 완료 시 `release_id` 과 함께
`202 Accepted` 이 반환될 수 있습니다. `purpose=updater` 의 경우 확인된 후보는 저장소
경로 없이 `ready_to_restart` 을 반환합니다. 실행 파일 서명이 누락되었거나
유효하지 않거나 만료되었거나 현재 프로그램과 일치하지 않으면 `400`과
`signature_verification_failed` 를 반환하고 거부합니다. 상태는 `GET /api/updater/status` 에서
확인하고 [업데이터 API](./updater.md) 를 참고하세요.

## 관리형 네이티브 리소스 API

이러한 JSON 엔드포인트는 APK, apt, Conan, Conda/Conda 네이티브 및 rpm/yum 게시
리소스를 관리합니다. 돌연변이에는 브라우저 쿠키 세션이 필요합니다. 패키지 클라이언트는 여전히 라이브 리소스 권한과
교차되는 저장소 토큰 범위를 사용하여 기본 경로에 업로드합니다.

| 운영     | 엔드포인트                                                              | 목적                                                                                               |
|----------|-------------------------------------------------------------------------|----------------------------------------------------------------------------------------------------|
| `GET`    | `/api/native/repositories/{repo}/resources`                             | 자원을 나열하십시오. `name`는 `limit` 1~100, `offset` 최대 10000까지 세부정보를 선택합니다.        
| `POST`   | `/api/native/repositories/{repo}/resources`                             | `{"name":"example"}`을 사용하여 호스팅된 리소스를 예약합니다. 저장소 게시 권한이 필요합니다.       |
| `PUT`    | `/api/native/repositories/{repo}/resources`                             | `name`, `description` 및 공개 `signing_key`를 업데이트합니다. L3이 필요합니다.                     |
| `DELETE` | `/api/native/repositories/{repo}/resources`                             | `name`로 식별되는 빈 리소스를 해제합니다. L4가 필요하며 보류 중인 검토가 없습니다.                 |
| `PUT`    | `/api/native/repositories/{repo}/resources/members`                     | `name`, `username` 및 `level`을 설정합니다(0-4 또는 제거하려면 -1). 마지막 L4 소유자를 보존합니다. |
| `GET`    | `/api/native/repositories/{repo}/resources/key?name={name}`             | 게시자 공개 키를 다운로드합니다. 게시되지 않은 리소스 가시성은 계속 적용됩니다.                    |
| `GET`    | `/api/native/repositories/{repo}/resources/users?name={name}&q={query}` | L3 권한 편집기에 표시되는 사용자 이름을 최대 8개까지 검색하세요.                                   |

`new_packages` 은 첫 번째 게시물을 검토하고 `every_version` 은 각 버전을 검토합니다.
`202` 는 서명이 완료되거나 검토될 때까지 파일이 숨겨져 있음을 의미합니다. 리뷰는
`X-RenoP-Review-ID` 을 제공합니다. 기본 패키지 파일 이름은 해당 메타데이터와 일치해야 합니다.
생성된 색인은 업로드할 수 없습니다. APK 및 RPM에는 구성된 공개 키에 대한 유효한 기본 서명이 필요합니다.
Conan에는 `scripts/conan/sign.py` 에서 생성된 서명 매니페스트가 필요합니다. APT는 저장소
색인에 서명합니다. Conda에는 추가 분리 서명이 필요하지 않습니다.
[리포지토리 구성](/docs/configuration/repositories) 을 참조하세요.

APT 업로드는 완전한 제어 및 페이로드 TAR 스트림, 압축 트레일러 및 ar 멤버 경계를 검증합니다. 제어
아카이브는 64 MiB 디코딩 예산, 4,096개 항목 및 1 MiB 제어 파일 제한을 유지합니다. 페이로드에는
8 GiB 디코딩 예산과 100,000개의 항목이 있습니다. 페이로드 이후의 유효한 추가 ar 멤버는 계속
지원됩니다. Conda 기존 bzip2 TAR은 EOF로 확인됩니다. `.conda` 컨테이너에는 형식-2
`metadata.json` , 하나의 정보 TAR 및 하나의 페이로드 TAR이 필요합니다. 모든 ZIP 멤버는
체크섬 확인을 통해 읽혀집니다. 컨테이너는 최대 16개의 플랫 멤버와 8 GiB의 멤버 바이트를 허용합니다. 정보
TAR은 64 MiB 및 4,096개 항목을 허용합니다. 페이로드 및 레거시 TAR은 8 GiB 및 100,000개의
항목을 허용합니다. APK는 독립적인 서명/제어 gzip TAR 조각을 유지하는 반면, 최종 페이로드는 유효한
gzip 트레일러가 있는 완전한 TAR이어야 합니다. APK 제어 조각은 64 MiB/4,096개 항목 제한을
유지합니다. 페이로드는 8 GiB/100,000개 항목을 허용합니다. 아카이브 테일에는 숨겨진 연결된 TAR이 아닌
제로 패딩이 포함될 수 있습니다. 이러한 확인은 게시에 앞서 수행되며 기본 서명 확인을 대체하지 않습니다.

RPM 승인은 메타데이터 헤더뿐만 아니라 제한된 CPIO 페이로드 전체를 읽습니다. 제거된 파일 인덱스 및 하드
링크를 포함하여 `070701` , `070702` 및 `07070X` 를 지원하고 CPIO 체크섬 및 필수
`TRAILER!!!` 또는 제거된 종결자를 확인합니다. 일반, gzip, bzip2, XZ, 레거시 LZMA 및
Zstandard 페이로드에는 8 GiB 디코딩 제한과 최대 `100000` 항목이 있습니다. 디코더 사전은
64 MiB로 제한됩니다. 아카이브 종료 후에는 0 패딩만 가능합니다. 레거시 LZMA에는 체크섬이 없습니다. 형식
확인은 기본 서명 및 원시 페이로드 다이제스트 확인을 대체하지 않습니다.
