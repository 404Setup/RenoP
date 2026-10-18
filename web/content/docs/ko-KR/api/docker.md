---
title: Docker / OCI 레지스트리 v2 API
order: 6
category: API 참조
description: OCI Distribution Spec v2 및 Docker 레지스트리 v2 API 엔드포인트
---

# Docker / OCI 레지스트리 v2 API

RenoP는 OCI Distribution Spec v2 및 Docker Registry v2 사양을 구현합니다.

컨테이너 이미지는 명시적 리소스입니다. 푸시 자격 증명을 요청하기 전에
`POST /api/docker/repositories/:repo/images` 또는 저장소 페이지를 사용하여
이미지를 생성하세요. 레지스트리 Blob 및 매니페스트 끝점은 부작용으로 이미지를 생성하지 않습니다. 생성은
이미지를 비공개로 표시할 수 있습니다. 개인 이미지는 승인되지 않은 카탈로그에서 생략되며 매니페스트 및 참조
Blob에 대한 명시적인 L0-L4 이미지 멤버십 또는 관리자 액세스가 필요합니다. 정규화된 이름이 이미 로컬에서
사용되거나 적용 가능한 활성화된 업스트림 미러에서 사용되는 경우 이미지 생성은 `409 Conflict` 을
반환합니다. 업스트림 검사에서 결과가 나오지 않으면 이름을 요청하는 대신
`503 Service Unavailable` 를 반환합니다.

브라우저 관리 엔드포인트는 사람이 읽을 수 있는 일반 텍스트 오류 본문을 유지하고 안정적인 프로그래밍 방식 처리를
위해 `X-Renop-Error-Code` 도 반환합니다. RenoP 프런트엔드는 원시 서버 텍스트를 표시하는 대신
활성 로케일을 통해 이 코드를 매핑합니다. OCI 배포 엔드포인트는 사양에 정의된 구조화된 `errors` 응답을
계속 사용합니다.

이미지 페이지는 패키지 수준 Markdown README를 제공합니다. L3/L4 이미지 구성원 또는 관리자가
`PUT /api/docker/repositories/{repo}/images?image={name}` 으로
업데이트합니다. JSON `description` 값은 512 KiB로 제한되며 공유 요소 및 URL 허용 목록을
통해 렌더링됩니다.

## 버전 확인

- **경로**: `GET /v2/` 또는 `HEAD /v2/`
- **응답**:
    - `200 OK` 헤더 `Docker-Distribution-API-Version: registry/2.0` 포함
    - `401 Unauthorized`와 `Www-Authenticate: Bearer realm="http://.../v2/token",service="renop"` 인증 시
      필요합니다.

---

## Bearer 토큰 인증

- **경로**: `GET /v2/token` 또는 `GET /v2/auth`
- **설명**: Basic 인증 자격 증명을 임시 Docker Bearer 토큰으로 교환합니다. API 토큰에는 다음이 포함되어야 합니다.
  풀의 경우 `repository:read`, 푸시의 경우 `repository:publish`, 게시된 매니페스트/Blob의 경우 `repository:delete`
  삭제; 요청된 각 작업이 승인되기 전에 이미지 가시성과 L0-L4 멤버십이 독립적으로 확인됩니다.

---

## 카탈로그 및 태그

### 저장소 나열

- **경로**: `GET /v2/_catalog`
- **응답 (JSON)**: `{"repositories": ["my-org/my-app"]}`

### 목록 태그

- **경로**: `GET /v2/:name/tags/list`
- **응답 (JSON)**: `{"name": "my-org/my-app", "tags": ["latest", "1.0.0"]}`

---

## 매니페스트 작업

- **매니페스트 가져오기**: `GET /v2/:name/manifests/:reference`
- **매니페스트 업로드**: `PUT /v2/:name/manifests/:reference` (사전 생성된 이미지 및 L1 이상이 필요함)
- **매니페스트 삭제**: `DELETE /v2/:name/manifests/:reference`

매니페스트 JSON은 4 MiB로 제한됩니다. 로컬 업로드, 미러링된 응답, 지속형 디스크/S3 객체에도 동일한
제한이 적용됩니다. 크기가 큰 콘텐츠는 구문 분석 또는 캐싱 전에 거부됩니다. 선언된 SHA-256 다이제스트는
지속성 또는 전달 전에 정확한 JSON 바이트와 일치해야 합니다.

매니페스트에는 `schemaVersion: 2` , `config` 설명자 및 `layers` 배열이 필요합니다.
인덱스에는 `manifests` 배열이 필요합니다. 각 설명자에는 미디어 유형, 음수가 아닌 바이트 크기 및 표준
SHA-256 다이제스트가 필요합니다. 빈 배열은 유효하며 알 수 없는 구성 또는 레이어 미디어 유형은 불투명하게
유지됩니다. 선택적 `subject` 설명자는 동일한 검사를 사용합니다. OCI 빈 구성 아티팩트에는
`artifactType` 도 필요합니다. 매니페스트별 `Content-Type` 값은 본문과 일치해야 합니다.
charset 매개변수가 지원됩니다. 유효하지 않은 매니페스트는 할당량 승인, 저장 또는 게시 검토 전에
거부됩니다.

참조된 Blob은 스토리지와 데이터베이스 모두에 존재해야 하며 대상 이미지에 속하고 선언된 바이트 크기와 일치해야
합니다. 해당 이미지에는 인덱스 하위 항목이 이미 게시되어 있어야 합니다. 저장된 JSON, 미디어 유형, 크기 및
다이제스트가 일치해야 합니다. 중첩된 참조는 고유한 매니페스트 JSON에 대해 최대 깊이 32 및 64 MiB
예산으로 확인됩니다. 게시 검토를 승인할 때 동일한 검사가 다시 실행됩니다. 누락된 콘텐츠는
`MANIFEST_BLOB_UNKNOWN` 을 반환합니다. 일치하지 않는 메타데이터는 둘 다 HTTP 400을
사용하여 `MANIFEST_INVALID` 을 반환합니다. 승인이 실패하면 검토가 보류됩니다. 유효한
`subject` 는 아직 업로드되지 않은 매니페스트를 참조할 수 있습니다. 각 유효성 검사에서는 최대
100,000개의 고유 Blob 및 매니페스트 참조를 허용합니다.

Blob 탑재에는 소스 이미지와 자격 증명의 소스 읽기 범위/대상에 대한 실시간 읽기 권한이 필요합니다.
Docker 전달자 토큰은 소스 `pull` 도 부여해야 합니다. 대상 전용 푸시 권한은 소스 데이터를 탑재할 수
없습니다. API 토큰 읽기 권한이 현재 설정과 비교하여 다시 확인됩니다. 탑재는 일치하는 메타데이터가 있는 대상
스토리지에 Blob이 있는 경우에만 201을 반환합니다. 별도의 스토리지 리포지토리에서 누락된 대상 Blob은
지원되지 않는 참조를 생성하는 대신 일반 업로드 세션에서 202를 반환합니다. 소스 또는 대상 스토리지 불일치가
페일클로즈됩니다.

---

## Blob 레이어 작업

- **Blob 확인**: `HEAD /v2/:name/blobs/:digest`
- **Blob 다운로드**: `GET /v2/:name/blobs/:digest`
- **업로드 시작**: `POST /v2/:name/blobs/uploads/`(`?mount=<digest>&from=<other_repo>` 지원)
- **청크 추가**: `PATCH /v2/:name/blobs/uploads/:uuid`
- **업로드 커밋**: `PUT /v2/:name/blobs/uploads/:uuid?digest=sha256:...`

## 리소스 잠금

관리자와 저장소 중재자는
`PUT /api/docker/repositories/{repo}/locks?image={name}` 을 사용하여
수동 잠금을 설정하고
`DELETE /api/docker/repositories/{repo}/locks?image={name}` 을
사용하여 이를 제거합니다. 두 작업 모두 현재 브라우저 세션 쿠키가 필요합니다. API 토큰은 잠금을 관리할 수
없습니다. 요청은 변경할 수 없는 기존 매니페스트 다이제스트를 식별합니다. 빈 `version` 는 전체 이미지를
잠급니다.

```json
{"version":"sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef","mode":"read","reason":"trojan"}
```

모드는 `write` 과 `read` 입니다. 공개 이유는 `hold` , `prohibited` ,
`expired` , `trojan` , `abuse` , `dmca` , `reup` , `squatting` ,
`quality` . 읽기 잠금은 쓰기도 고정합니다. 관리자, 저장소 조정자, 소유자 및 공동 작업자 (L0 포함)만
메타데이터를 검사할 수 있으며 모든 사람이 해당 이미지에서 레이어/구성 다운로드 및 마운트가 거부됩니다. 카탈로그,
검색, 태그 페이지, 프로필 및 팀 리소스에는 동일한 가시성 규칙이 적용됩니다.

다이제스트 잠금은 모든 태그 별칭과 참조된 하위 매니페스트 및 다중 아키텍처 인덱스의 Blob을 포함합니다. 캡처된
참조는 다시 시작해도 유지되며 원래 잠금이 제거될 때까지 유지됩니다. 검사 응답은 운영자 ID 없이 공개
`locks` , `inherited` , `moderator` , `member` 및
`version_locked` 필드를 노출합니다. 수동 잠금을 제거하면 시스템 및 상속된 제한 사항이 유지됩니다.
잠금 처리는 다이제스트 8,192개와 매니페스트 메타데이터 64 MiB로 제한됩니다. 유효하지 않거나 크기가 너무 큰
참조 그래프는 이전 잠금을 변경하지 않고 `400` 를 반환합니다.

잠긴 변형은 태그 재할당, 게시 승인, 이미지 잠금에 따른 팀 변경, 버전이 잠겨 있을 때 전체 이미지 삭제 또는
지원 중단을 포함하여 `X-Renop-Error-Code: resource_locked` 과 함께 `423` 을
반환합니다. 공유 Blob 삭제 및 교체도 저장소의 다른 이미지에 대한 잠금을 확인합니다. 고정된 미러 콘텐츠는
새로 고쳐지거나 교체되지 않습니다.
