---
title: Cargo(Rust) 레지스트리
order: 2
category: 사용 안내
description: Cargo 저장소 생성, Sparse Index 설정, 게시, 소유권과 Cargodoc
---

# Cargo (Rust) 레지스트리 안내

클라이언트 설정 전에 `cargo` 형식 저장소를 만드세요. 예시는 `crates`를 사용합니다. RenoP는 Cargo Sparse Index를
구현하며 Git 인덱스 복제 없이 crate 아카이브를 스트리밍합니다.

## Cargo 설정 (`.cargo/config.toml`)

```toml
[registries.renop]
index = "sparse+http://localhost:3000/crates/"

# Optional: replace default crates.io upstream
# [source.crates-io]
# replace-with = "renop"
# [source.renop]
# registry = "sparse+http://localhost:3000/crates/"
```

운영 환경에서는 HTTPS를 사용하세요. 저장소 `config.json`은 다운로드와 API 경로를 알립니다. 비공개 저장소는
`auth-required`를 설정하며 인덱스와 crate 읽기에 인증을 요구합니다.

## 인증

만료가 있는 전용 API 토큰을 만드세요. 일반적으로 `repository:read`, `repository:publish`, 첫 게시용
`package:create`를 사용합니다. 보관·yank에는 `package:lifecycle`, 소유자 관리에는 `team:manage`를 추가합니다.

```bash
cargo login --registry renop
# Paste your RenoP token when prompted
```

Cargo는 `~/.cargo/credentials.toml`에 값을 저장합니다.

```toml
[registries.renop]
token = "your_renop_token"
```

토큰 전체를 `Authorization` 값으로 보냅니다. RenoP는 범위와 대상 제한을 현재 계정의 저장소·패키지 팀 권한과
교차 적용합니다.

## 의존성과 게시

### 의존성 추가 (`Cargo.toml`)

```toml
[dependencies]
my-crate = { version = "0.1.0", registry = "renop" }
```

### crate 게시

```bash
cargo publish --registry renop
```

첫 성공 게시가 정규화된 이름을 예약하고 게시자에게 L4를 부여합니다. 로컬이나 적용 가능한 활성 미러에 이름이
있으면 거부합니다. 원격 검사가 불확실하면 `503`으로 안전하게 실패하고 이름을 예약하지 않습니다.
후속 버전은 패키지 팀의 게시 수준이 필요합니다.

리뷰가 활성화되면 `cargo publish`는 아카이브 저장 후 `202 Accepted`를 반환합니다. 저장소 중재자나 시스템
관리자가 승인하기 전에는 sparse 인덱스와 공개 목록에 나타나지 않습니다. `new_packages`에서는 보이는 버전이
생길 때까지 적용합니다. 미러 crate는 게시 리뷰를 거치지 않습니다.

### 검색, yank와 unyank

```bash
# Search crates
cargo search --registry renop my-crate

# Yank a version
cargo yank --registry renop --version 0.1.0 my-crate

# Unyank
cargo yank --registry renop --undo --version 0.1.0 my-crate
```

소유자는 패키지 페이지에서 L0-L4 협업자와 초대를 관리합니다. 미러 crate는 원격 콘텐츠로 표시하며 로컬
소유자가 없습니다. 별도로 사용 가능한 이름을 로컬 게시하기 전까지 읽기 전용입니다.

## Cargodoc

문서 업로드 시 rustdoc을 검증·추출해 격리된 뷰어로 제공합니다. 시스템 설정에서 Cargodoc과 크기 제한을 설정하세요.

접근 URL: `http://localhost:3000/cargodoc/{repo}/{crate}/{version}/index.html`

## 리소스 잠금

관리자와 저장소 중재자는 페이지에서 패키지나 버전을 잠그고 공개 사유를 선택합니다. 쓰기 잠금은 변경을
정지하고 읽기 잠금은 메타데이터를 직원·협업자로 제한하며 모든 다운로드와 Cargodoc을 차단합니다.
구성원은 변경 권한 없이 메타데이터 접근을 유지합니다. 수동 잠금 제거는 시스템 잠금을 해제하지 않습니다.
다른 버전이 잠겨도 잠기지 않은 버전은 게시할 수 있지만 패키지 전체를 변경하는 작업은 차단합니다.

요청, 사유, 상태 코드는 [Cargo API](/api/cargo)를 참고하세요.
