---
title: 내부 업데이트 API
order: 13
category: API 참조
description: 업데이트 확인, 채널 전환, 업데이트 적용 중
---

# 인플레이스 업데이트 API

온라인 패키지는 정규 HTTPS URL 과 신뢰할 수 있는 리디렉션을 통해 공식 RenoP 업데이트 호스트 또는 GitHub 릴리스
경로에서 제공되어야 합니다. 모든 RenoP 실행 파일 끝에는 Android APK Signature Scheme v2 방식의 서명 블록이
내장되어 있으며, 시작 시와 업데이트 시 실행 파일 본문에서 직접 검증합니다. 별도 `.br.sig` 파일과 수동 우회 승인은
제거되었습니다.

변경 요청에는 관리자 세션 또는 `admin:updates` 권한 API 토큰이 필요합니다. 실패는 JSON 과 `X-Renop-Error-Code`
헤더를 반환하며, 성공 응답은 `proto/api/v1/api.proto` 의 바이너리 `UpdateState` (`application/x-protobuf`) 입니다.

## 업데이터 상태 조회

`GET /api/updater/status` 는 `UpdateState` 를 반환합니다. 상태는 `idle`, `checking`, `available`, `downloading`,
`ready_to_restart`, `restarting`, `disabled`, `error` 중 하나입니다. 컨테이너에서는 변경 요청이 `409` 및
`container_managed` 를 반환합니다.

## 채널 확인

`POST /api/updater/check?channel=release|nightly` 는 바이너리 `UpdateState` 를 반환합니다. 선택적 쿼리로 이번
요청의 채널을 지정할 수 있습니다. SHA-256 값은 내부적으로 검증되며 `UpdateState` 필드에는 포함되지 않습니다.

## 온라인 설치 시작

`POST /api/updater/install` 은 다운로드, 패키지 SHA-256 검증, `.br`/`.zip` 추출, OS/아키텍처 검사, 내장 서명
추출, 현재 실행 파일 서명과의 일치 확인, 형식·만료·서명·해시 검증을 수행합니다. 성공 응답은 바이너리
`UpdateState` 스냅샷이며 프로세스를 자동으로 재시작하지는 않습니다.

## 오프라인 패키지 설치

`POST /api/updater/upload` 은 multipart 필드 `file` 또는 `package` 로 `.br` / `.zip` 패키지를 받습니다. 대용량
패키지는 `purpose=updater` 청크 업로드와 `POST /api/upload/chunked/{upload_id}/complete` 를 사용합니다.
오프라인 패키지도 동일한 검증을 거치며 서명이 누락·무효·만료·불일치이면 `400` 과
`signature_verification_failed` 를 반환하고 임시 파일을 삭제합니다.

## 재시작

`POST /api/updater/restart` 는 준비된 실행 파일을 현재 실행 파일 서명과 다시 대조·검증한 뒤 적용하고 재시작합니다.
검증에 실패하면 파일을 제거하고 실행을 거부합니다. `status: "restarting"` 인 바이너리 `UpdateState` 응답이
클라이언트에 도착하기 전에 연결이 닫힐 수 있습니다.

## 안정 오류 코드

`X-Renop-Error-Code` 값은 `forbidden`, `insufficient_space`, `missing_file`, `install_busy`,
`invalid_package`, `incompatible_binary`, `signature_verification_failed`, `package_too_large`,
`package_processing_failed`, `check_failed`, `notification_failed`, `restart_failed`, `container_managed` 중
하나입니다.
