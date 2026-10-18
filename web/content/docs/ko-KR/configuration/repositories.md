---
title: 저장소와 미러
order: 2
category: 설정
description: 저장소 엔진, 공개 여부, 업스트림 미러, 마이그레이션 및 S3 스토리지
---

# 저장소와 미러

저장소 정의는 데이터베이스에 저장되며 저장소 관리에서 편집합니다. 최초 업그레이드 시
데이터베이스 스냅샷이 없을 때만 `repositories.yaml` 또는 `RENOP_REPOSITORIES`를 가져오고
원본을 `repositories.yaml.migrated.<id>`로 보관합니다. 잘못된 입력은 원본을 바꾸지 않고 시작을 중단합니다.
저장소 집합이 비어 있어도 기존 데이터베이스 스냅샷이 항상 우선합니다. 새 설치는 저장소가 없는 상태로 시작하고
YAML 파일을 만들지 않습니다. 데이터베이스를 백업하고 S3·미러 자격 증명이 들어갈 수 있는 보관 파일을 보호하세요.
저장소 이름은 변경 불가능한 소문자 슬러그이며 URL의 첫 번째 경로 구간입니다.

새 설치에서는 관리자 페이지에서 저장소를 명시적으로 생성하세요.
기존 데이터베이스 스냅샷과 일회성 레거시 가져오기는 설정된 저장소를 유지합니다.

## 레거시 마이그레이션 예시

```yaml
repositories:
  releases:
    name: releases
    format: maven
    visibility: PUBLIC
    allow_redeployment: false
    require_gpg_signature: true
    publication_review: every_version
    download_statistics: true
    mirrors: []
  crates:
    name: crates
    format: cargo
    visibility: PUBLIC
    mirrors: []
  containers:
    name: containers
    format: docker
    visibility: PRIVATE
    allow_redeployment: false
    mirrors: []
```

## 저장소 필드

| 필드                    | 기본값      | 설명                                                                                                                      |
|:------------------------|:------------|:--------------------------------------------------------------------------------------------------------------------------|
| `name`                  | 필수        | 변경 불가능한 저장소 슬러그와 URL 접두사                                                                                  |
| `format`                | `maven`     | `maven`, `maven-classic`, `files`, `npm`, `cargo`, `docker`, `conan`, `conda`, `conda-native`, `apk`, `apt`, `rpm`, `yum` |
| `visibility`            | `PUBLIC`    | `PUBLIC`, `HIDDEN`, `PRIVATE`                                                                                             |
| `allow_redeployment`    | `false`     | 지원되는 경우 Maven 버전 재배포 또는 files/Docker 교체                                                                    |
| `require_gpg_signature` | `false`     | Maven 게시에 분리 OpenPGP 검증 요구                                                                                       |
| `publication_review`    | `off`       | Maven/npm/Cargo/Docker 검토 정책: `off`, `new_packages`, `every_version`                                                  |
| `download_statistics`   | 엔진 기본값 | Maven/npm/Cargo/Docker는 활성화, 비정형 `files`는 선택적으로 활성화                                                       |
| `mirrors`               | `[]`        | 순서가 있는 업스트림 정의                                                                                                 |
| `s3`                    | 생략        | 저장소별 S3 호환 스토리지                                                                                                 |

npm과 Docker의 `new_packages`는 이름 예약 전에 명시적 생성 요청을 검토하며
`every_version`은 이후의 모든 버전 또는 manifest도 검토합니다. Maven과 Cargo는 빈 패키지 생성 단계가 없으므로
`new_packages`가 첫 게시를 검토합니다. 모든 엔진에서 미러 가져오기는 검토를 거치지 않습니다.

`maven-classic`은 프런트엔드 배치만 바꾸고 Maven 게시 규칙을 유지합니다.
`files`는 비정형 저장소이며 체크섬, POM, 서명 검증을 생성하지 않습니다.
객체를 옮기지 않고 Maven과 `files` 사이를 전환할 수 있습니다. Maven으로 돌아가면 카탈로그를 다시 만들고
저장된 Maven 정책을 복원합니다. 전환은 저장소의 유효 다운로드 통계 설정을 유지합니다.

`files`의 업로드와 미러 다운로드는 경로에 `SNAPSHOT`이 있거나 이름이 `.md5`, `.asc`, `-javadoc.jar`로 끝나도
주변 파일을 유지합니다. Maven 버전 정리와 Javadoc 추출은 Maven에만 적용됩니다.

게시 검토는 Maven, npm, Cargo, Docker와 관리형 네이티브 리소스를 지원합니다.
Maven 검토는 `allow_redeployment`를 `false`로 강제합니다. npm은 변경 불가능한 버전과
dist-tag 트랜잭션을 유지합니다. 저장소 검토자나 시스템 관리자가 승인하기 전까지 로컬 파일은 숨겨집니다.
미러 콘텐츠는 검토하지 않습니다. 대기 중인 검토가 있으면 저장소 설정 변경, 삭제, 엔진 전환이 차단됩니다.

`npm` 저장소는 게시 전 패키지 예약을 요구하고 변경 불가능한 의미론적 버전과 dist-tag를 저장합니다.
범위별 비공개 패키지와 L0–L4 팀을 지원하며 정확한 패키지 이름이나 `@scope/*` 패턴을 미러링할 수 있습니다.

### 공개 여부

- **PUBLIC**: 익명 읽기와 검색을 허용합니다.
- **HIDDEN**: 익명 또는 권한 없는 카탈로그에서 저장소를 제외하고 프로필 소속도 표시하지 않습니다.
  관리자와 명시적 저장소 탐색 권한이 있는 사용자는 찾을 수 있습니다.
  정확히 알고 있는 파일 경로는 읽을 수 있습니다.
- **PRIVATE**: 읽기, 목록, 쓰기에 명시적 권한이 필요합니다.
  비공개 Docker 이미지는 이미지별 L0–L4 소속도 확인합니다.

## 업스트림 미러

로컬 객체가 없으면 활성화된 미러를 순서대로 확인하고 스트리밍할 수 있습니다.
성공한 응답은 본문 전체를 버퍼링하지 않고 저장할 수 있습니다. Cargo와 Docker는 해당 업스트림 이름이 있으면 로컬 생성을 막습니다.

```yaml
mirrors:
  - name: "central"
    url: "https://repo1.maven.org/maven2"
    persist: true
    cache_ttl_secs: 86400
    negative_cache: true
    timeout_secs: 30
    proxy: ""
    allow_artifacts: []
    deny_artifacts: []
```

| 필드              | 기본값  | 설명                                    |
|:------------------|:--------|:----------------------------------------|
| `name`            | 필수    | 저장소 내 고유 미러 이름                |
| `url`             | 필수    | 업스트림 기본 URL                       |
| `persist`         | `true`  | 성공한 응답을 저장소 백엔드에 저장      |
| `cache_ttl_secs`  | `86400` | 정상 응답 캐시 수명                     |
| `negative_cache`  | `true`  | 지원되는 업스트림 조회 실패 캐시        |
| `timeout_secs`    | `30`    | 요청별 업스트림 시간 제한               |
| `proxy`           | `""`    | 전역 경로, `direct`, 정확한 프록시 이름 |
| `allow_artifacts` | `[]`    | 형식별 허용 규칙                        |
| `deny_artifacts`  | `[]`    | 형식별 거부 규칙, 거부 우선             |

필요한 미러 자격 증명은 구조화된 인증 필드에 넣으세요. `url`에 비밀 값을 포함하지 마세요.

## S3 호환 스토리지

저장소마다 Disk 또는 독립적인 S3 호환 백엔드를 사용할 수 있습니다.
저장소 게이트는 스토리지·엔진 변경을 활성 업로드, 삭제, GPG 커밋, 미러 쓰기와 직렬화합니다.

```yaml
s3:
  enabled: true
  endpoint: "https://s3.us-east-1.amazonaws.com"
  bucket: "my-renop-bucket"
  key_prefix: "releases/"
  region: "us-east-1"
  access_key_id: "YOUR_ACCESS_KEY"
  secret_access_key: "YOUR_SECRET_KEY"
  force_path_style: false
  redirect_downloads: false
```

MinIO는 보통 `force_path_style`이 필요합니다. `redirect_downloads: true`이면 RenoP가 권한을 확인한 뒤
수명이 짧은 사전 서명 리디렉션을 반환합니다. 그렇지 않으면 서버를 통해 객체를 스트리밍합니다.

`capacity_limit_bytes`는 저장소별 설치 바이트 제한이며 `0`은 무제한입니다. UI는 MiB로 편집합니다.
Disk와 S3 커밋은 아티팩트, 생성된 체크섬, 검토 대기 객체, 캐시된 미러 콘텐츠를 세고 임시 사본은 제외합니다.
커밋 전에 용량을 예약하므로 동시 업로드에도 같은 제한이 적용됩니다. 초과 쓰기는
`repository_capacity_exceeded`와 `507`을 반환합니다. 유효한 미러 응답은 캐시 없이도 스트리밍할 수 있습니다.
제한을 사용량 아래로 낮춰도 기존 파일은 읽을 수 있습니다. RenoP 외부에서 스토리지를 바꿨다면
인덱스를 재구성하거나 재시작해 사용량을 다시 측정하세요. 이전 클라이언트가 선택 필드를 생략하면 기존 제한을 유지합니다.

## 네이티브 패키지 저장소

Conan은 네이티브 클라이언트로 recipe와 binary revision을 지원합니다. Conda와 Conda native는
`noarch/` 같은 플랫폼 디렉터리의 `.conda`, `.tar.bz2`를 받고 `repodata.json`을 생성합니다.
APK는 `x86_64/` 같은 아키텍처 디렉터리에 `APKINDEX.tar.gz`를 생성합니다. apt는 `.deb`를 받고
`Packages`, `Packages.gz`, `dists/<suite>/Release`를 생성하며 `pool/<component>/`를 해당 component에 연결합니다.
rpm/yum은 `repodata/repomd.xml`과 참조 메타데이터를 생성합니다.

업로드 전에 저장소 탐색기에서 각 네이티브 리소스를 예약하세요. 리소스 식별자는 패키지 메타데이터나
Conan recipe 참조에서 가져오며 전역 팀 접두사가 필요하지 않습니다. L0는 읽기, L1은 게시, L2는 버전 교체·삭제,
L3는 설정·구성원 관리, L4는 소유자입니다. L4 소유자는 적어도 한 명 유지해야 합니다.
저장소 쓰기 권한만으로 다른 리소스에 접근할 수 없습니다. 네이티브 미러 저장소는 가져오기 전용입니다.

`new_packages`는 예약 후 첫 게시를, `every_version`은 각 네이티브 버전 또는 Conan revision을 검토합니다.
서명이 불완전하거나 검토 대기 중이면 재시작 후에도 다운로드와 생성 인덱스에서 제외됩니다.
APK는 RSA PEM 게시자 키와 control·payload를 포함한 유효한 네이티브 서명을 요구합니다.
RPM은 payload 직접 서명 또는 서명된 payload 다이제스트를 통한 신뢰 OpenPGP 서명을 요구합니다.
공개 키는 리소스 설정에 등록하세요. APT는 개별 `.deb` 분리 서명이 아니라 서명된 저장소 인덱스를 사용합니다.
Conda는 네이티브 패키지 해시를 사용하며 추가 `.asc` 업로드를 요구하지 않습니다.

새 업로드는 생성된 저장소 인덱스를 교체할 수 없습니다. 기존 레거시 메타데이터는 관리자가 삭제할 때까지 유지됩니다.
자동 인덱스는 최대 10,000개 패키지입니다. 더 큰 모음은 저장소나 네이티브 하위 디렉터리로 나누세요.
패키지 업로드는 8 GiB, 미게시 파일은 리소스당 256개와 인스턴스 전체 16,384개로 제한됩니다.
기존 미등록 아티팩트는 읽을 수 있으며 충돌하는 관리형 업로드로 교체하기 전에 관리자가 처리해야 합니다.

APK, apt, rpm 메타데이터는 비공개 설정 데이터베이스의 독립적인 영속 키로 서명합니다.
공개 키는 각각 `renop.rsa.pub`, `renop.asc`, `repodata/repomd.xml.key`에서 제공합니다.
apt는 `InRelease`, `Release.gpg`도 제공하고 rpm은 `repomd.xml.asc`를 제공합니다.
저장소 탐색기의 클라이언트 명령을 실행하기 전에 키를 가져오세요. rpm 패키지 서명은 여전히 게시자의 것이며
해당 게시자 키가 필요합니다.

Conan은 공식 서명 확장 manifest와 OpenPGP 서명을 요구합니다. `scripts/conan/sign.py`를
`<CONAN_HOME>/extensions/plugins/sign/sign.py`에 설치하고 리소스에 공개 키를 등록하세요.
`RENOP_CONAN_GPG_KEY`에 개인 키 지문을, `RENOP_CONAN_GPG_KEYRING`에 `gpgv`용 신뢰 dearmored 공개 키링을 지정하세요.
manifest의 모든 파일과 서명이 도착하기 전에는 업로드가 숨겨집니다. 게시된 Conan 파일의 바이트가 같은 재시도는 멱등적입니다.

```sh
conan cache sign "PACKAGE/*"
conan upload "PACKAGE/*" --remote "REPOSITORY" --confirm
```

## 공유 파일 콘텐츠

동일한 Disk 파일은 논리 경로를 유지하면서 하드 링크로 변경 불가능한 콘텐츠를 공유합니다.
쓰기는 파일을 원자적으로 교체하고 경로 하나를 삭제해도 다른 참조는 유지됩니다.
백그라운드 작업 하나가 기존 파일을 일괄 검색하며 사용 중인 저장소를 건너뛰고 배치 사이에 대기합니다.
변경 가능한 인덱스, 임시 파일, 만료되는 Disk 미러 캐시는 독립 파일을 유지합니다.

64 KiB 이상의 S3 payload는 공유 콘텐츠의 논리 참조를 사용하고 더 작은 객체는 직접 객체로 유지합니다.
해시와 참조는 비공개 파일 인덱스에 저장하며 알려진 레코드는 반복 메타데이터 조회를 피합니다.
신뢰할 수 있는 해시가 없는 레거시 객체는 일반 업로드나 RenoP를 통한 전체 다운로드가 해시를 제공할 때까지 그대로 둡니다.
백그라운드 중복 제거는 비교만을 위해 객체를 다운로드하지 않습니다. 인덱스 재구성은 LIST 페이지를 사용하고
빠진 참조 메타데이터를 한 번 검증할 수 있습니다. 일반 수집은 버킷 전체 반복 검색 대신 인덱스의 회수 큐를 처리합니다.

전체 S3 백업에는 저장소 객체와 비공개 인덱스뿐 아니라 비공개 `.renop-content-v1` 네임스페이스도 포함하세요.
독립적인 RenoP 배포는 별도 키 접두사를 사용해야 합니다. 참조가 없는 콘텐츠는 유예 기간 후 회수합니다.
물리 공유 여부와 관계없이 저장소 용량과 다운로드 계산은 논리 파일 크기를 사용합니다.
