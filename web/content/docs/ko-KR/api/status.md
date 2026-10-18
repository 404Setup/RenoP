---
title: 상태 및 원격 측정 API
order: 9
category: API 참조
description: 공중 보건, 런타임 지표, 스냅샷 및 보호된 진단
---

# 상태 및 원격 측정 API

상태 응답은 명시된 경우 protobuf을 사용합니다. 상태 및 런타임 상태는 공개됩니다. 메모리 진단을 위해서는
관리자가 필요하며 프로세스가 시작될 때 `server.debug_mode` 이 활성화됩니다.

스키마 지원 상태 엔드포인트는 바이너리 protobuf를 반환합니다.
`Accept: application/json` 은 해당 형식을 변경하지 않습니다. 응답을 파일에 저장하고 일치하는
스키마의 `InstanceStatus` 을 사용하여 디코딩합니다. 아래 예는 디코딩된 논리값을 보여줍니다. 상태
텍스트 및 프로파일러 다운로드는 자체 형식을 유지합니다.

```sh
curl --fail -H "Accept: application/x-protobuf" -o instance-status.pb http://localhost:3000/api/status/instance
```

## 상태 및 프런트엔드 해시

- **Health**: `GET /api/status/health`은 프로세스가 제공되는 동안 `"UP"`을 반환합니다.
- **프런트엔드 해시**: `GET /api/status/hash`는 다시 로드 감지에 사용되는 내장 자산 해시를 반환합니다.

## 현재 인스턴스 상태

- **경로**: `GET /api/status/instance`
- **형식**: protobuf `InstanceStatus`.
- **콘텐츠**: 버전, 가동 시간, RSS/VSS 메모리, 디스크 사용, 고루틴, CPU 토폴로지, 실패 횟수, 디버그 상태 및
  업데이트 상태.

### 디코딩된 예

```json
{
  "version": "1.0.0",
  "uptime": 86400,
  "used_memory": 33554432,
  "vss_memory": 268435456,
  "renop_used_disk": 5242880000,
  "disk_used": 107374182400,
  "disk_total": 536870912000,
  "used_threads": 24,
  "logical_cores": 16,
  "failures_count": 0,
  "debug_mode": false
}
```

## 기록 스냅샷 및 진단

- **스냅샷**: `GET /api/status/snapshots`은 protobuf `StatusSnapshotList`을 반환합니다. 샘플에는 타임스탬프, 메모리,
  고루틴, 열린 파일 및 VSS 값.
- **힙 프로필**: `GET /api/debug/memory/heap`(`?gc=0`은 기본 GC를 건너뜁니다.)
- **할당 프로필**: `GET /api/debug/memory/allocs`.
- **고루틴 프로필**: `GET /api/debug/memory/goroutine`.
- **런타임 분석**: `GET /api/debug/memory/runtime` (`?gc=1`은 GC를 먼저 실행합니다).

```json
{
  "snapshots": [
    {
      "timestamp": 1787731200000,
      "used_memory": 33554432,
      "used_threads": 24,
      "open_files": 18,
      "vss_memory": 268435456
    }
  ]
}
```

바이너리 pprof 응답은 `go tool pprof` 또는 Speedscope를 사용하여 열 수 있습니다.
호출자가 관리자인 경우에도 프로세스 시작 시 디버그 모드가 활성화되지 않은 경우 진단 경로는 `403` 을
반환합니다.
