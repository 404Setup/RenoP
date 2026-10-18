---
title: 스토리지 구조
order: 3
category: 배포
description: 로컬 파일 시스템과 저장소별 S3 호환 객체 백엔드
---

# 스토리지 구조

RenoP는 로컬 Disk와 S3 호환 객체 서비스를 지원합니다. 각 저장소가 백엔드를 선택하고 저장소 게이트가
활성 작업과 백엔드 변경을 직렬화합니다.

## 로컬 파일 시스템

루트는 시스템 설정의 `storage_path`이며 기본값은 `storage`입니다.

### 구성

- **Maven/files**: `{storage_path}/{repo}/{path}`
- **Cargo**: 인덱스와 아카이브를 저장소 디렉터리 아래 격리합니다.
- **Docker**: 이미지별로 blob, 매니페스트, 참조를 격리하고 검증합니다.

물리적 이름은 구현 세부 사항입니다. 디렉터리를 직접 수정하지 말고 프로토콜 API를 사용하세요.

### 쓰기 안정성

- 제한된 임시 파일에 업로드하고 커밋 전에 크기, 해시, 정책을 검증합니다.
- 파일 시스템이 지원하면 최종 게시는 원자적입니다.
- 미러 커밋, 삭제, 마이그레이션, GPG 게시는 백엔드 변경과 동기화합니다.

---

## S3 호환 객체 스토리지

S3는 관리형 객체 저장에 적합합니다. 다중 노드 운영에는 외부 데이터베이스와 RenoP 보장에 맞는 조율도 필요하며,
S3만 연결한다고 단일 프로세스가 클러스터가 되지는 않습니다.

### 제공자

- **AWS S3**
- **MinIO**
- **Cloudflare R2**
- 필요한 S3 API를 구현한 서비스

### 기존 설정 마이그레이션 예시

저장소 정의는 데이터베이스 백업에 포함됩니다. 기존 YAML은 데이터베이스에 저장소 설정이 없을 때만 가져오며
기존 스냅샷을 덮어쓰지 않습니다. 이전 RenoP로 롤백해야 한다면 마이그레이션 보관 파일을 따로 유지하세요.

```yaml
repositories:
  releases:
    name: releases
    s3:
      enabled: true
      endpoint: "https://minio.internal:9000"
      bucket: "renop-storage"
      key_prefix: "releases/"
      region: "us-east-1"
      access_key_id: "ACCESS_KEY"
      secret_access_key: "SECRET_KEY"
      force_path_style: true
      redirect_downloads: false
```

버킷을 먼저 만드세요. 자격 증명에는 `key_prefix` 아래 읽기, 쓰기, 목록, 삭제 권한이 필요합니다.
TLS와 비밀 관리자를 사용하고 접근 키를 Git에 커밋하지 마세요.

### 다운로드 모드

- **프록시 스트리밍 (`redirect_downloads: false`)**: RenoP가 권한을 확인하고 S3 데이터를 전달합니다. 버킷은
  비공개로 유지할 수 있고 URL을 노출하지 않습니다.
- **직접 리디렉션 (`redirect_downloads: true`)**: 권한 확인 후 짧게 유효한 사전 서명 URL로 `302 Found`를
  반환해 RenoP 대역폭을 줄입니다.

S3 콘텐츠 공유는 비공개 `.renop-content-v1`에 페이로드를 보관합니다. 저장소 객체와 함께 백업하고 재시작 후
메타데이터 읽기를 줄이도록 비공개 인덱스를 보관하세요. 인덱스는 버전이 있는 JSON 레코드 스트림이며 이전
스냅샷도 읽습니다. 중복 제거와 복구는 [저장소 설정](/docs/configuration/repositories)을 참고하세요.
