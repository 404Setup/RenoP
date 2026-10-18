---
title: npm 레지스트리 API
order: 7
category: API 참조
description: npm 패키지 메타데이터, 게시, tarball, dist-tag, 팀 및 관리 엔드포인트
---

# npm 레지스트리 API

`npm` 형식의 각 저장소는 `/{repo}/` 아래에 npm 호환 JSON 레지스트리를 노출합니다. 패키지
이름은 처음 게시하기 전에 관리 API 또는 웹 인터페이스를 통해 예약되어야 합니다.

## 레지스트리 검색 및 ID

- **가용성**: `GET /{repo}/-/ping`
- **현재 계정**: `GET /{repo}/-/whoami`
- **검색**: `GET /{repo}/-/v1/search?text={query}&size={limit}&from={offset}`

레지스트리 오류는 안정적인 `error` 및 `reason` 필드와 함께 JSON을 사용합니다.

```json
{
  "error": "not_found",
  "reason": "npm package was not found"
}
```

## 패키지 메타데이터 및 타르볼

- **전체 또는 단축 패키지**: `GET /{repo}/{package}`
- **타르볼**: `GET /{repo}/{package}/-/{name}-{version}.tgz`
- **메타데이터 게시 또는 편집**: `PUT /{repo}/{package}`

범위가 지정된 패키지 이름은 `%40example%2Flibrary` 과 같은 하나의 경로 매개변수로 인코딩될 수
있습니다. 패키지 응답은 ETag 및 Last-Modified 유효성 검사기를 지원합니다.
`application/vnd.npm.install-v1+json` 을 요청하는 클라이언트는 제한된 축약된
메타데이터를 수신합니다. 비공개 응답은 공유 캐싱을 비활성화합니다.

게시 문서에는 하나의 의미 버전과 하나의 base64 tarball 첨부 파일이 포함될 수 있습니다. JSON
본문은 96 MiB, 압축된 tarball은 64 MiB, 압축이 풀린 콘텐츠는 512 MiB, 파일 항목은
100,000, `package.json` 은 2 MiB로 제한됩니다. 패키지는 최대 5,000개의 버전 레코드와
4 MiB의 총 저장 버전 메타데이터를 유지합니다. 서버는 디코딩된 아카이브 바이트를 스테이징으로 스트리밍하고
부분적으로 검증된 타르볼을 게시하지 않습니다.

## Dist-tag 및 수명 주기

- **목록 태그**: `GET /{repo}/-/package/{package}/dist-tags`
- **태그 설정**: `PUT /{repo}/-/package/{package}/dist-tags/{tag}`
- **태그 삭제**: `DELETE /{repo}/-/package/{package}/dist-tags/{tag}`
- **개정 인식 메타데이터 업데이트 또는 게시 취소**: `PUT /{repo}/{package}/-rev/{revision}`
- **개정 인식 패키지 삭제**: `DELETE /{repo}/{package}/-rev/{revision}`

버전은 변경할 수 없습니다. 게시 취소 및 삭제는 삭제 표시를 생성하므로 게시된 의미 버전을 재사용할 수 없습니다.
개정 충돌로 인해 `409 Conflict` 이 반환되고 클라이언트가 현재 패키지를 가져와야 합니다.

## 브라우저 관리 API

동일 출처 관리 엔드포인트는 JSON을 사용하고 실패 시 안정적인 `X-Renop-Error-Code` 헤더를
반환합니다.

- `GET /api/npm/repositories/{repo}/packages`
- `POST /api/npm/repositories/{repo}/packages`
- `PUT /api/npm/repositories/{repo}/packages?package={package}`
- `DELETE /api/npm/repositories/{repo}/packages?package={package}`
- `DELETE /api/npm/repositories/{repo}/versions?package={package}&version={version}`
- `GET /api/npm/repositories/{repo}/owners?package={package}`
- `POST /api/npm/repositories/{repo}/owners?package={package}`
- `PUT /api/npm/repositories/{repo}/owners/{user}?package={package}`
- `DELETE /api/npm/repositories/{repo}/owners/{user}?package={package}`
- `GET /api/npm/repositories/{repo}/users/search?package={package}&q={query}`
- `POST /api/npm/repositories/{repo}/invitations/{id}/{accept|reject}`

카탈로그 응답은 1부터 100까지의 `limit` 과 제한된 `offset` 로 페이지가 매겨져 있습니다.
호출자에게 패키지 멤버십이나 관리자 액세스 권한이 없으면 비공개 패키지는 생략됩니다. 팀 세부정보는 L3/L4
구성원 및 관리자에게만 반환됩니다.

패키지 세부 정보 응답에는 선택한 게시 버전의 제한된 README, 작성자, 기여자, 유지 관리자, 라이센스,
런타임, 키워드 및 프로젝트 링크 메타데이터가 포함됩니다. 브라우저는 요소 및 URL 허용 목록을 통해 README
Markdown을 렌더링합니다. 패키지 제어 HTML 및 안전하지 않은 링크는 활성화되지 않습니다.

## 인증 및 승인

npm 클라이언트는 API 토큰을 비밀번호로 사용하거나 API 토큰을 `_authToken` 으로 사용하여
Basic 인증을 사용할 수 있습니다. Basic에서는 계정 비밀번호를 허용하지 않습니다. Bearer API 토큰
범위는 계정의 현재 권한 및 선택적 정확한 저장소, 패키지 또는 팀 대상과 교차됩니다. 게시하려면 기존 패키지와
L1 이상이 필요합니다. 패키지 메타데이터 및 게시 취소에는 L2가 필요하고, 팀 변경에는 L3이 필요하며, 소유권
또는 패키지 삭제에는 L4가 필요합니다.

## 리소스 잠금

저장소의 관리자와 중재자는 현재 브라우저 세션 쿠키를 사용하여 잠금을 관리합니다.

- `PUT /api/npm/repositories/{repo}/locks?package={package}`
- `DELETE /api/npm/repositories/{repo}/locks?package={package}`

```json
{"version":"1.2.3","mode":"read","reason":"trojan"}
```

`version` 을 생략하거나 `""` 을 사용하여 패키지를 대상으로 지정합니다. 모드는 `write` 와
`read` 입니다. 공개된 지역화된 이유는 `hold` , `prohibited` , `expired` ,
`trojan` , `abuse` , `dmca` 입니다. `reup` , `squatting` ,
`quality` . DELETE는 `{"version":"1.2.3"}` 을 승인하고 해당 수동 잠금만
제거합니다. 시스템 잠금은 독립적으로 유지됩니다. API 토큰은 잠금을 관리할 수 없습니다. 패키지 및 버전 세부
정보는 공개 `locks` 레코드를 노출합니다.

두 모드 모두 변경 사항을 동결합니다. 읽기 잠금은 추가적으로 메타데이터를 관리자, 저장소 조정자, 소유자, L0
및 바인딩된 글로벌 팀 구성원을 포함한 공동 작업자로 제한합니다. 모든 사람에게 파일 다운로드가 거부됩니다. 다른
뷰어는 전체 또는 축약된 패키지, 검색 결과, 프로필 또는 팀 리소스에서 제한된 버전이나 해당 태그를 볼 수
없습니다. 필터링된 메타데이터는 캐싱을 비활성화하고 오래된 `304` 을 반환하지 않습니다.

또한 버전 잠금은 관련 dist-tag 변경 사항을 동결하고 전체 패키지 아카이브, 영구 사용 중단 및 삭제를
방지합니다. 완전한 패키지는 잠긴 메타데이터를 변경하지 않고 반복할 수 있습니다. 잠긴 버전의 태그를 이동하지 않는
태그를 사용하여 다른 버전을 게시할 수 있습니다. 모든 잠금으로 인해 업스트림 패키지 교체가 중단됩니다. 영향을
받은 캐시된 타르볼은 만료되거나 다시 채워지지 않습니다. 잠긴 저장소는 재구성하거나 삭제할 수 없습니다.

거부된 돌연변이는 `X-Renop-Error-Code: resource_locked` 과 함께 `423` 을
반환합니다. 거부된 읽기는 `404` 를 반환합니다.
