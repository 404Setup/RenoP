---
title: GPG 암호화 API
order: 11
category: API 참조
description: 사용자 OpenPGP 공개 키 관리 및 서명 검증 끝점
---

# GPG 암호화 API

이러한 프로필 경로에는 브라우저 쿠키 세션이 필요합니다. Basic 자격 증명 및 API 토큰이 허용되지 않습니다.
요청 및 성공적인 응답은 JSON이 아닌 바이너리 protobuf (`application/x-protobuf`)를
사용합니다. `proto/api/v1/api.proto` 의 메시지를 인코딩합니다. 아래 스키마 예시에서는 텍스트
요청 본문이 아닌 필드를 설명합니다. 제어 본문은 1 MiB로 제한됩니다. 키 및 게시 기록 읽기 세트
`Cache-Control: no-store` .

## 엔드포인트

| 방법 및 경로                                | 성공             | 메시지 또는 효과                       |
|:--------------------------------------------|:-----------------|:---------------------------------------|
| `GET /api/auth/profile/gpg`                 | `200 OK`         | `GpgKeyList`                           |
| `POST /api/auth/profile/gpg`                | `201 Created`    | `GpgKeyReferenceRequest` → `GpgKeyDto` |
| `DELETE /api/auth/profile/gpg/:fingerprint` | `204 No Content` | 현재 사용자의 키 연결 제거             |
| `GET /api/auth/profile/gpg/releases`        | `200 OK`         | `GpgReleaseList`                       |

## 등록된 키 나열

`GpgKeyList.keys` 에는 `fingerprint` , `key_id` ,
`primary_identity` , `key_created_at` 의 `GpgKeyDto` 레코드가 포함되어
있습니다. `key_expires_at` , `added_at` , `refreshed_at` . 시간은 Unix
밀리초입니다. 만료가 없는 경우는 0입니다. 누락된 `username` 쿼리가 현재 계정을 읽습니다. 다른 계정을
읽으려면 실시간 관리자 권한이 필요합니다. 일반 계정은 `403 Forbidden` 을 받고 다른 사용자의 키나
게시 기록을 찾아볼 수 없습니다.

## 공개키 참조 등록

아머드 키 업로드가 아닌 키 ID 또는 전체 지문을 제공하세요. RenoP는 구성된 HTTPS 키 서버 또는 확인된
캐시를 통해 공개 키를 확인합니다. 개인 키는 RenoP을 입력하지 않습니다. 모호한 ID를 피하기 위해 전체
지문을 선호합니다.

```protobuf
message GpgKeyReferenceRequest {
  string key_id = 1;
}
```

메시지를 보내기 전에 이진 파일로 직렬화합니다.

```bash
curl --cookie 'renop_session=REDACTED' \
  -H 'Content-Type: application/x-protobuf' \
  --data-binary @gpg-key-reference.pb \
  https://packages.example.com/api/auth/profile/gpg
```

성공하면 `GpgKeyDto` 과 함께 `201 Created` 이 반환되고 감사 이벤트가 기록됩니다. 잘못된 참조
또는 잘못된 형식의 메시지가 `400` 를 반환합니다. 10개의 키 계정 제한은 `409` 을 반환합니다.
모호하거나 해결되지 않은 참조는 `422` 를 반환합니다. 대형 본체는 `413` 를 반환합니다. 인프라 오류는
성공적인 등록으로 보고되지 않습니다.

## 키 연결 제거

`DELETE /api/auth/profile/gpg/:fingerprint` 의 전체 지문을 사용합니다. 이렇게
하면 인증된 계정의 연결만 변경되고 감사 이벤트가 기록됩니다. 다른 계정의 키를 삭제하기 위한 대상 사용자 이름은
허용되지 않습니다. 돌연변이에는 MFA가 활성화된 경우 새로운 보안 증명이 필요하고, MFA가 비활성화된 경우
충분히 최근의 Basic 인증이 필요합니다. 브라우저 바인딩 증명 흐름은
[로그인 및 토큰 보안](./login-security.md) 을 참조하세요.

## 게시 내역

`GpgReleaseList` 에는 `releases` , `total` , `limit` 및 `offset` 가
포함됩니다. `limit` 기본값은 20이고 1–100으로 고정됩니다. `offset` 의 기본값은 0이며 음수가
될 수 없습니다. 선택적 `username` 쿼리에는 키 읽기와 동일한 관리자 전용 규칙이 있습니다. 기록에는 현재
격리된 업로드뿐만 아니라 `queued` , `validating` , `success` 및 `failed`
레코드가 포함됩니다. 각 레코드에는 저장소/경로, 상태 및 실패 이유, 서명 플래그, Unix-밀리초 타임스탬프가
포함됩니다. 보류 중인 아티팩트는 기존 게시 및 서명 확인이 성공할 때까지 표시되지 않습니다.
