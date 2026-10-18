---
title: 데모 모드
order: 5
category: 시작하기
description: 데모 데이터를 바꾸지 않고 사전 설정된 환경 둘러보기
---

# 데모 모드

`--demo`로 실행하면 첫 시작 때 격리된 사전 설정 데이터를 만들고 읽기 전용으로 제공합니다. 로그인 폼은
`admin` / `12345678`을 미리 입력합니다. 계정, 세션, 팀, Maven/Cargo/npm/Docker 패키지, 파일 메타데이터,
리뷰, 티켓, 할당량, 알림, 통계, 감사 기록, 메일 이력이 포함됩니다.

```bash
./renop --demo
./renop --demo --demo-temp
```

`--demo --demo-temp`는 시스템 설정과 저장소 정의 저장을 허용합니다. 변경은 유지되며 이후 `--demo`만으로
재시작하면 읽기 전용으로 표시합니다. `--demo-temp` 단독은 거부합니다. 다른 계정·콘텐츠 변경과 로그 쓰기는
두 모드 모두 비활성 상태입니다.

기본 파일은 `renop-demo.db`, `renop-demo-settings.db`이며 `RENOP_DEMO_DATABASE`, `RENOP_DEMO_SETTINGS_DB`로
바꿀 수 있습니다. 일반 설치 데이터와 분리됩니다. 빈 저장소 목록을 포함해 기존 데모 데이터는 유지합니다.
데이터베이스만 만들며 아티팩트 다운로드와 문서 미리보기는 제공하지 않습니다. 아티팩트, 인덱스, 로그 파일도
쓰지 않습니다. 인증 세션은 제한된 프로세스 메모리에 있고 사전 설정 세션 행으로 로그인할 수 없습니다.

`GET /api/demo`는 `enabled`, `temporary`, 공개 데모 자격 증명을 담은 `DemoInfo` 바이너리 protobuf를 반환합니다.
일반 모드에는 자격 증명이 없습니다. 거부된 변경은 `403`과 `demo_read_only`, 사용할 수 없는 아티팩트는
`demo_file_unavailable`을 사용합니다. 메일, 미러, 유지 관리, 업데이트 백그라운드 작업자는 실행하지 않습니다.
