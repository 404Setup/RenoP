---
title: 통계 API 다운로드
order: 14
category: API 참조
description: 제한된 다운로드 회계, 계층적 쿼리, 저장소 제어 및 API 토큰 요구 사항
---

# 통계 API 다운로드

RenoP는 요청당 하나의 데이터베이스 행을 저장하지 않고 성공적인 패키지 다운로드를 집계합니다. 카운터에는
다운로드 횟수, 논리 바이트 및 최신 업데이트 시간이 포함됩니다. 사용자 속성은 계정의 불변 신원에 묶여 있으므로
사용자 이름 변경으로 인해 기록이 분할되지 않습니다.

Maven, npm, Cargo 및 Docker 리포지토리는 기본적으로 계산됩니다. 구조화되지 않은 `files`
엔진이 옵트인됩니다. 체크섬, 분리된 서명, Maven 메타데이터 및 Javadoc 동반 요청은 제외됩니다.
`HEAD` , `304` , 실패한 요청 및 초기가 아닌 범위 세그먼트는 계산되지 않습니다. Docker은 모든
Blob을 계산하는 대신 매니페스트가 반환될 때 한 번의 가져오기를 기록합니다.

## 계정 쿼리

`GET /api/statistics` 은 API 토큰 소유자에 대한 통계를 반환합니다.
`GET /api/statistics/users/:username` 은 동일한 계정 경계를 반환합니다. 다른 계정을
쿼리하려면 시스템 관리자 토큰이 필요합니다.

두 엔드포인트 모두 `statistics:read` 이 포함된 Bearer API 토큰이 필요합니다. 브라우저 세션
쿠키 및 Basic 자격 증명이 거부됩니다. 보류 중인 메모리 내 카운터는 쿼리 전에 플러시되므로 성공적인 응답에는
현재 서버 프로세스에서 이미 승인한 다운로드가 포함됩니다.

## 시스템 쿼리

`GET /api/statistics/system` 에는 시스템 관리자 계정과 `admin:statistics`
범위가 필요합니다. `user` , `repository` , `namespace` , `package` 또는
`version` 별로 그룹화할 수 있습니다. 계정 끝점은 `user` 을 제외한 모든 그룹화를 지원합니다.

선택적 정확한 필터는 `username` (시스템 전용), `repository` , `format` ,
`namespace` , `package` 및 `version` . 페이지 매김은 1부터 100까지 `limit`
을 사용하고 0부터 시작하는 `offset` 을 최대 1,000,000까지 사용합니다. 또한 모든 페이지는 필터링된
전체 결과에 대한 집계 `count` 및 `bytes` 와 그룹화된 레코드의 총 수를 반환합니다.

## 리포지토리 제어

관리자는 `GET /api/settings/repositories/download-statistics` 으로 유효한
스위치를 읽고
`PUT /api/settings/repositories/:name/download-statistics` 로 하나의
스위치를 업데이트합니다. JSON 본문은 `{"enabled": true}` 또는
`{"enabled": false}` 입니다.

`DELETE /api/settings/repositories/:name/download-statistics` 은
지속 카운터와 보류 카운터를 모두 영구적으로 지웁니다. Docker 리포지토리의 경우 이미지 페이지에 표시되는
호환성 가져오기 횟수도 재설정됩니다. 저장소를 제거하면 해당 통계가 자동으로 지워집니다.

전체 응답 스키마와 매개변수 제한은 `web/assets/openapi.yaml` 에 정의되어 있습니다.
