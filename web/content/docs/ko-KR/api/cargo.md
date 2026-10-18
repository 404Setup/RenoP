---
title: Cargo 레지스트리 API
order: 5
category: API 참조
description: Cargo 희소 인덱스 엔드포인트, 크레이트 게시, 다운로드 및 잡아당기기
---

# Cargo 레지스트리 API

RenoP는 Cargo 레지스트리 및 희소 인덱스 사양을 구현합니다.

## 희소 인덱스 구성 (`config.json`)

- **경로**: `GET /{repo}/config.json` 또는 `GET /{repo}/index/config.json`
- **설명**: 엔드포인트를 검색하기 위해 초기 레지스트리 연결에서 Cargo에서 읽습니다.

### 응답 (JSON)

```json
{
  "dl": "http://localhost:3000/{repo}/api/v1/crates",
  "api": "http://localhost:3000/{repo}",
  "auth-required": false
}
```

---

## 희소 인덱스 메타데이터

- **경로**: `GET /{repo}/index/{prefix}/{crate_name}`
- **설명**: 표준 Cargo 인덱스 샤딩 규칙에 따라 줄로 구분된 JSON 크레이트 메타데이터를 반환합니다.

---

## 게시 상자

- **경로**: `PUT /{repo}/api/v1/crates/new`
- **인증**: 토큰 필요 (`Authorization: <token>`)
- **본문**: 4바이트 리틀 엔디안 JSON 길이, JSON 메타데이터, 4바이트 리틀 엔디안 아카이브 길이, `.crate` 바이너리 페이로드.
- **이름 충돌**: 정규화된 이름이 로컬로 또는 로컬에 존재할 때 첫 번째 게시는 `409 Conflict`을 반환합니다.
  적용 가능한 활성화된 미러입니다. 결론이 나지 않은 업스트림 검사는 `503 Service Unavailable`를 반환합니다.

로컬 게시의 경우 RenoP는 검증된 `Cargo.toml` 에서 `package.readme` 선언을 읽고 상자를
버퍼링하지 않고 아카이브에서 해당 파일을 추출합니다. 패키지 세부 정보 응답은 브라우저가 공유 요소 및 URL 허용
목록을 통해 렌더링하는 최대 512 KiB의 Markdown을 노출합니다. 카탈로그 및 검색 페이지는 README
본문을 로드하지 않습니다.

---

## 다운로드 상자

- **경로**: `GET /{repo}/api/v1/crates/{crate_name}/{version}/download`
- **응답**: `.crate` 바이너리 아카이브 (`application/x-tar`).

---

## 양크 & 언양크

- **양크업**: `DELETE /{repo}/api/v1/crates/{crate_name}/{version}/yank`
- **Unyank**: `PUT /{repo}/api/v1/crates/{crate_name}/{version}/unyank`
- **인증**: 상자 소유자 또는 관리자

## 리소스 잠금

관리자와 이 저장소의 중재자는 활성 브라우저 세션 쿠키와 함께
`PUT /{repo}/api/v1/crates/{crate_name}/locks` 을 사용합니다. API 토큰 및
패키지 자격 증명은 잠금을 관리할 수 없습니다.

```json
{"version":"1.2.3","mode":"read","reason":"trojan"}
```

`version` 을 생략하거나 `""` 을 사용하여 패키지를 잠급니다. 모드는 `write` 와 `read`
입니다. 공개된 지역화된 이유는 `hold` , `prohibited` , `expired` , `trojan` ,
`abuse` , `dmca` 입니다. `reup` , `squatting` , `quality` . 성공적인
변경은 `{"ok":true}` 을 반환합니다. 정확한 수동 잠금을 제거하려면
`{"version":"1.2.3"}` 와 함께
`DELETE /{repo}/api/v1/crates/{crate_name}/locks` 를 전송하세요.

쓰기 잠금은 저장된 다운로드를 계속 사용 가능하게 유지하면서 변형 및 업스트림 새로 고침을 중지합니다. 읽기 잠금은
직원을 포함하여 모든 파일 다운로드 및 문서 미리보기도 차단합니다. 메타데이터는 관리자, 저장소 조정자, 소유자,
L0 구성원 및 글로벌 팀 구성원을 포함한 공동 작업자에게 계속 표시됩니다. 다른 뷰어는 메타데이터, sparse
인덱스, 검색, 프로필 또는 팀 리소스 목록에서 잠긴 패키지 또는 버전을 볼 수 없습니다.

패키지 및 버전 메타데이터는 `mode` , `reason` , `source` 및 `locked_at` 를
사용하여 공개 `locks` 레코드를 노출합니다. 시스템 잠금과 수동 잠금은 독립적입니다. 수동 잠금을 제거하면
시스템 제한이 유지됩니다. 돌연변이는 `X-Renop-Error-Code: resource_locked` 을
사용하여 `423` 를 반환합니다. 거부된 읽기는 `404` 을 반환합니다. 잠긴 버전은 전체 패키지 보관, 사용
중단 및 삭제를 방지하지만 다른 버전은 계속 게시할 수 있습니다. 리소스 잠금이 존재하는 동안에는 리포지토리 재구성
및 삭제가 차단됩니다.
