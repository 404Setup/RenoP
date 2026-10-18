---
title: npm 레지스트리
order: 4
category: 사용 안내
description: 패키지 예약과 npm, pnpm, Yarn, Bun으로 RenoP 사용
---

# npm 레지스트리 안내

`npm` 형식 저장소를 만들고 게시 전에 페이지에서 패키지를 예약하세요. 클라이언트가 암묵적으로 이름을 만들 수
없습니다. 예시는 저장소 `javascript`, 패키지 `@example/library`를 사용합니다.

## 클라이언트 설정

저장소 읽기·게시 범위와 만료를 가진 토큰을 만드세요. 자동화가 필요할 때만 수명 주기·팀 관리를 추가합니다.
전용 레지스트리라면 프로젝트나 사용자 `.npmrc`에 다음을 넣습니다.

```ini
registry=https://packages.example.com/javascript/
//packages.example.com/javascript/:_authToken=${RENOP_NPM_TOKEN}
always-auth=true
```

한 범위만 RenoP로 보내려면 기본 레지스트리는 유지하고 범위를 별도 지정하세요.

```ini
@example:registry=https://packages.example.com/javascript/
//packages.example.com/javascript/:_authToken=${RENOP_NPM_TOKEN}
always-auth=true
```

신뢰 로컬 개발망 밖에서는 HTTPS를 사용하세요. npm 자동화와 Basic 비밀번호에는 API 토큰을 사용하며 계정
비밀번호는 Basic에서 허용하지 않습니다.

## 패키지 준비와 게시

예약 이름과 `package.json`의 `name`은 정확히 같아야 합니다. 버전은 의미적 버전이며 게시 성공 후 불변입니다.

```json
{
  "name": "@example/library",
  "version": "1.0.0",
  "description": "Example library",
  "publishConfig": {
    "registry": "https://packages.example.com/javascript/"
  }
}
```

호환 클라이언트로 게시하고 사용하세요.

```bash
npm publish
npm install @example/library
pnpm add @example/library
yarn add @example/library
bun add @example/library
```

RenoP는 제한된 gzip tarball을 검증하고 `package/package.json`과 요청의 일치를 요구하며 npm 호환 SHA-1,
SHA-512 무결성 값을 계산합니다. 검증 성공 뒤에만 아카이브를 커밋합니다.

리뷰 정책이 켜지면 생성은 `202 Accepted`이며 승인 전 예약하지 않습니다. `new_packages`에서는 후속 `npm publish`가
정상 진행합니다. `every_version`에서는 성공 게시도 리뷰 대기이며 packument와 tarball에서 버전을 숨깁니다.
중재자나 관리자가 불변 매니페스트, dist-tag, tarball을 함께 검토합니다.

## 공개 범위와 패키지 팀

공개 패키지는 저장소 공개 범위를 따릅니다. 비공개는 범위 이름과 명시적 구성원 또는 관리자 권한이 필요합니다.
L0은 읽기, L1은 게시, L2는 버전·메타데이터, L3은 팀 관리, L4는 소유권입니다. 구성원 제거·강등 후에도
L4 소유자가 남아야 합니다.

페이지에서 기존 계정을 초대하세요. 초대는 영속 메시지 작업입니다. 미러 패키지는 로컬 팀이 없으며 원격
출처를 표시하고 pull만 가능합니다.

## dist-tag, 사용 중단과 게시 취소

표준 npm 명령으로 배포 태그와 사용 중단 메타데이터를 관리합니다.

```bash
npm dist-tag add @example/library@1.0.0 stable
npm deprecate @example/library@1.0.0 "Use version 2"
npm unpublish @example/library@1.0.0
```

게시 취소는 버전에 영구 표식을 남기고 tarball을 제거하므로 버전 번호를 재사용할 수 없습니다.
패키지 삭제는 모든 버전에 표식을 남기고 이름을 예약 상태로 유지합니다.

## 원격 미러

npm 저장소는 순서가 있는 원격 레지스트리를 프록시할 수 있습니다. 정확한 이름과 `@scope/*`로 접근을 제한합니다.
packument 갱신은 크기를 제한하고 동시 요청을 합칩니다. tarball URL은 로컬로 바꾸며 원격에서 사라진 버전은
로컬 목록에서도 제거합니다. 미러 패키지에는 로컬 push를 할 수 없습니다.

## 리소스 잠금

패키지·버전 페이지는 번역된 공개 사유를 표시하고 관리자·중재자가 수동 잠금을 관리합니다. 쓰기는 변경을
정지하고 읽기는 메타데이터를 직원·현재 협업자로 제한하며 모든 다운로드를 차단합니다. 수동 해제는 시스템
제한을 유지합니다.

잠긴 버전은 태그를 유지하고 패키지 전체 수명 주기 변경을 막습니다. 기존 태그가 잠긴 버전을 가리키면 다른
태그로 새 버전을 게시하세요. 미러 갱신은 잠긴 저장 콘텐츠를 보존합니다. 경로·코드는 [npm API](/api/npm)를 참고하세요.

탐색 시 오래된 패키지 응답과 잠금 갱신을 버려 다른 페이지를 덮어쓰지 않도록 합니다.
