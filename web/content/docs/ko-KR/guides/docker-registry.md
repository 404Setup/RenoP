---
title: Docker 및 OCI 레지스트리
order: 3
category: 사용 안내
description: 이미지 생성과 RenoP에서 Docker, Podman, containerd, nerdctl 사용
---

# Docker 및 OCI 레지스트리 안내

`docker` 형식 저장소를 만든 뒤 push 전에 대상 이미지를 생성하세요. 예시는 저장소 `containers`와 이미지
`team/service`를 사용하며 레지스트리 이름은 `containers/team/service`입니다.

## 로그인과 전송

```bash
docker login localhost:3000
# Username: admin
# Password: <your_password_or_API_token>
```

전용 API 토큰을 사용하세요. pull은 `repository:read`, push는 `repository:publish`, 원격 삭제는
`repository:delete`, 관리 API 이미지 예약은 `package:create`, 협업자는 `team:manage`가 필요합니다.
단기 Docker 토큰에는 범위·대상과 현재 이미지 L0-L4 정책 모두가 허용하는 동작만 부여합니다.

운영 레지스트리는 HTTPS를 사용하세요. 로컬 HTTP 시험에만 다음 Docker 설정을 사용합니다.

```json
{
  "insecure-registries": ["localhost:3000"]
}
```

`daemon.json` 변경 뒤 Docker 데몬을 재시작하세요. Podman과 containerd에도 대응하는 신뢰 설정이 있습니다.

## 생성, 태그와 push

`containers`에서 `team/service`를 만들고 공개·비공개를 선택하세요. 비공개에는 암묵적 L0 권한이 없으므로
이미지 팀에서 독자·협업자를 추가합니다. 경로 구성 요소는 소문자입니다.

로컬 또는 적용 가능한 활성 원격에 이름이 있으면 충돌합니다. 원격 확인이 불확실하면 예약하지 않습니다.
미러에서 발견한 이미지는 pull만 가능합니다.

```bash
# Tag local image
docker tag service:latest localhost:3000/containers/team/service:1.0.0

# Push image to RenoP
docker push localhost:3000/containers/team/service:1.0.0
```

이미지를 생성하기 전에는 push 권한 부여, blob 업로드 시작, 매니페스트 게시를 거부합니다. 관리 요청 실패 뒤에도
조각 재시도는 유효하며 로그인이나 브라우저 대화상자를 다시 만들 필요가 없습니다.

두 리뷰 정책 모두 이미지 생성은 `202 Accepted`이며 승인 전에 예약하지 않습니다. `new_packages`는 이후
push를 정상 허용합니다. `every_version`은 매니페스트 push마다 리뷰 ID를 반환하고 pull·태그·목록에서 숨깁니다.
승인은 게시자와 참조 blob을 재검사한 뒤 태그를 원자적으로 게시합니다. 거절은 가상 매니페스트만 버리고 공유
blob과 기존 태그는 유지합니다. 미러 가져오기는 리뷰를 거치지 않습니다.

## pull과 실행

```bash
# Pull image
docker pull localhost:3000/containers/team/service:1.0.0

# Run container
docker run -d -p 8080:8080 localhost:3000/containers/team/service:1.0.0
```

공개 이미지는 익명 읽기가 가능합니다. 비공개는 명시적 L0-L4 구성원이나 관리자가 필요합니다.
blob 권한은 이미지 단위이며 다른 이미지의 다이제스트를 안다고 접근할 수 없습니다.

## OCI 동작

- **다중 아키텍처**: 매니페스트 목록과 OCI 인덱스는 amd64, arm64 등 플랫폼을 참조합니다.
- **분할 업로드**: 큰 blob은 재개 가능한 POST/PATCH/PUT과 제한된 임시 저장소를 지원합니다.
- **저장소 간 마운트**: 원본 읽기와 미리 만든 대상 쓰기 권한이 필요합니다.
- **삭제**: 태그·매니페스트·이미지 삭제는 토큰 기능과 이미지·저장소 권한 모두 필요합니다.
- **미러**: 원격 응답을 스트리밍하고 출처와 함께 목록화하며 미러 이미지는 push할 수 없습니다.

페이지는 번역된 공개 잠금 사유를 표시합니다. 직원은 이미지 전체나 불변 다이제스트를 잠급니다.
다이제스트 잠금은 태그 별칭과 다중 아키텍처 참조를 포함합니다. 쓰기 잠금은 변경을 정지하고 읽기 잠금은
직원·협업자의 메타데이터를 유지하지만 모두의 다운로드·마운트를 차단합니다. 시스템·상속 잠금은 원본에서
해제해야 합니다. 다른 페이지로 이동했다면 잠금 변경 뒤 늦게 도착한 새로고침은 무시합니다.
