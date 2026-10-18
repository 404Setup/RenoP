---
title: 데이터베이스 설정
order: 3
category: 설정
description: SQLite, MySQL, PostgreSQL, ClickHouse 연결과 연결 풀
---

# 데이터베이스 설정

애플리케이션 데이터베이스는 계정, 권한, API 토큰, 세션, 저장소 기록, 감사 로그와 메시지를 저장합니다. 관리자 설정에서 드라이버와 연결 정보를 선택하세요. 아래 YAML은 저장된 필드를 설명하며 설정 파일을
만들 필요는 없습니다. 비공개 설정과 키는 이 선택과 별개로 `renop-settings.db`에 저장됩니다.

## SQLite 기본값

RenoP는 외부 설정 없이 내장 SQLite 데이터베이스를 기본 사용합니다.

```yaml
database:
  driver: "sqlite3"
  dsn: "renop.db"
  max_open_conns: 25
  max_idle_conns: 25
  conn_max_lifetime_sec: 300
```

- `dsn`은 데이터베이스 파일의 상대 또는 절대 경로입니다.
- 스키마 테이블을 자동 초기화하고 높은 동시성을 위해 WAL 모드를 활성화합니다.

## MySQL 8.0 이상

애플리케이션 데이터베이스를 별도 서비스로 운영하려면 MySQL을 선택하세요. 이 연결 예시는 다중 인스턴스 배포 안내가 아닙니다.

```yaml
database:
  driver: "mysql"
  dsn: "renop_user:password@tcp(127.0.0.1:3306)/renop_db?charset=utf8mb4&parseTime=True&loc=Local"
  max_open_conns: 50
  max_idle_conns: 10
  conn_max_lifetime_sec: 600
```

### MySQL 요구 사항

- MySQL 8.0 이상을 권장합니다.
- 데이터베이스 문자 집합은 `utf8mb4`, 정렬 규칙은 `utf8mb4_unicode_ci` 또는 `utf8mb4_0900_ai_ci`여야 합니다.
- 최초 연결 시 스키마 마이그레이션이 자동 실행됩니다.

## PostgreSQL

RenoP는 `jackc/pgx/v5` 드라이버를 통해 PostgreSQL을 지원합니다.

```yaml
database:
  driver: "postgres"
  dsn: "postgres://renop_user:password@127.0.0.1:5432/renop_db?sslmode=disable"
  max_open_conns: 50
  max_idle_conns: 10
  conn_max_lifetime_sec: 600
```

### DSN 형식

PostgreSQL은 URI 또는 키-값 형식을 지원합니다.

- **URI**: `postgres://username:password@host:port/dbname?sslmode=disable`
- **키-값**: `host=127.0.0.1 port=5432 user=renop_user password=password dbname=renop_db sslmode=disable`

## ClickHouse 26.9 이상

RenoP는 `clickhouse-go/v2`의 네이티브 `clickhouse.Open`을 사용하며 `database/sql` 어댑터를 사용하지 않습니다. RenoP를 시작하기 전에 애플리케이션 데이터베이스를
만드세요.

```yaml
database:
  driver: "clickhouse"
  dsn: "clickhouse://renop_user:password@127.0.0.1:9000/renop_db?compress=lz4"
  max_open_conns: 8
  max_idle_conns: 4
  conn_max_lifetime_sec: 600
```

공식 ClickHouse 빌드에는 `EmbeddedRocksDB`가 포함되어야 합니다.
RenoP는 충돌 없는 복합 키가 구체화된 변경 가능한 키-값 테이블을 만들고 행 업데이트를 동기 네이티브 변형으로 변환합니다.
ClickHouse 26.9에는 여러 문장에 걸친 트랜잭션이 없으므로 쓰기를 직렬화하고 행 수준 영속 스냅샷을 기록합니다.
중단된 트랜잭션은 다음 시작 때 저널에서 롤백합니다. 이 저장 모드는 ClickHouse Cloud를 지원하지 않습니다. Go 드라이버 버전은 `go.mod`에 고정됩니다. 배포 전에 격리된 데이터베이스에서 선택한
ClickHouse 버전의 계약 테스트를 실행하세요.

## 연결 풀 매개변수

| 매개변수                | 기본값 | 설명                                    |
|:------------------------|:-------|:----------------------------------------|
| `max_open_conns`        | `25`   | 열려 있는 데이터베이스 연결의 최대 수   |
| `max_idle_conns`        | `25`   | 풀에 유지하는 유휴 연결의 최대 수       |
| `conn_max_lifetime_sec` | `300`  | 유휴 연결을 재활용하기 전 최대 수명(초) |
