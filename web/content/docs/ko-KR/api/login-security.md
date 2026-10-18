---
title: 로그인 및 토큰 보안
order: 23
category: API 참조
description: 세션 환경 바인딩, 비정상적인 로그인 확인 및 토큰별 IP 정책
---

# 로그인 및 토큰 보안

## 브라우저 세션 환경

브라우저 세션은 표시된 언어, 언어 목록, 사용자 에이전트 및 신뢰할 수 있는 추출 클라이언트 IP를 바인딩합니다.
변경으로 인해 세션이 취소되고 `SESSION_ENVIRONMENT_CHANGED` 과 함께 `401` 이 반환되기
전에 보안 이메일이 대기열에 추가됩니다. 브라우저는 `X-Renop-Display-Language` 및
`X-Renop-Languages` 을 보냅니다. 환경 쿠키는 리디렉션에 대해 동일한 기본 설정을 제공합니다.
헤더나 IP 위치정보는 장치나 사람이 진짜인지 증명하지 못합니다.

## 비정상적인 로그인 확인

자격 증명 및 필수 MFA가 확인되면 새 위치 또는 안전하지 않은 위치에서
`LOGIN_APPROVAL_REQUIRED`와 함께 브라우저 로그인을 차단할 수 있습니다. 영속 큐로 전달되는
이메일 링크의 fragment에는 일회용 256비트 챌린지가 들어 있습니다. 페이지를 여는 것만으로 승인되지 않습니다.
사용자가 허용 또는 거부를 선택해야 합니다. 메일을 큐에 넣지 못하면
`503 LOGIN_APPROVAL_DELIVERY_FAILED`로 요청을 거부하며 세션을 발급하지 않습니다.

| 방법 및 경로                                         | 권위                        | 메시지/결과                                                                                 |
|:-----------------------------------------------------|:----------------------------|:--------------------------------------------------------------------------------------------|
| `POST /api/auth/login-approval`                      | 일회용 이메일 챌린지        | `LoginApprovalRequest`, 최대 4 KiB; `204` 결정 시, `400` 유효하지 않음/만료됨, `429` 제한됨 |
| `GET /api/auth/profile/login-security`               | 브라우저 계정 세션          | `LoginSecurityStatus`; `200`, `401`, `503`                                                  |
| `GET /api/auth/profile/login-security?account=alice` | 시스템 관리자 브라우저 세션 | 같은 메시지입니다. 권한이 없는 다른 계정의 경우 `403`                                       |

```json Decoded protobuf approval request
{"account":"alice","challenge":"<43-character-base64url-secret>","allow":true}
```

허용은 30일 동안 정확한 언어/클라이언트/IP 환경만 신뢰하고 자격 증명이나 MFA를 건너뛰지 않습니다. 거부는
해당 환경을 24시간 동안 차단합니다. 보류 중인 링크는 30분 후에 만료됩니다. 일반 위치에서는 3일 동안
성공적으로 로그인해야 하고, 여러 IP를 지원해야 하며, 사용하지 않은 날이 90일이 지나면 만료됩니다. 근처의
다른 제공업체는 여전히 낯설습니다. 프록시, VPN, 호스팅, 남용, 허니팟, 악성 코드 및 피싱 플래그는 IP를
학습에서 제외합니다. 정확한 좌표와 프록시 관찰은 시스템 관리자에게만 공개됩니다. 위치 추정치는 물리적 위치 증명이
아닙니다.

## API 토큰 IP 허용 목록

`GET` 및 `PUT /api/auth/profile/api-tokens/:id/ip-policy` 에는 토큰
소유자의 브라우저 세션이 필요합니다. 요청 및 응답은 `APITokenIPPolicy` 를 사용합니다. PUT은
32 KiB로 제한되며 최대 128개의 규칙을 검증합니다. `404` 은 소유한 토큰 없음, `400` 잘못된 규칙,
`403` 권한 없음, `503` 조회 또는 지속성을 사용할 수 없음을 의미합니다.

```http Request
PUT /api/auth/profile/api-tokens/<token-id>/ip-policy HTTP/1.1
Content-Type: application/x-protobuf
Accept: application/x-protobuf

<binary APITokenIPPolicy>
```

```json Decoded protobuf policy
{"enabled":true,"common_nearby":false,"rules":[{"kind":"range","value":"127.0.0.1-127.1.1.1"},{"kind":"cidr","value":"127.0.0.1/16"},{"kind":"country","value":"DE"},{"kind":"asn","value":"AS15169"},{"kind":"geo","latitude":48.14,"longitude":11.58,"radius_km":50}]}
```

규칙은 OR 의미 체계를 사용합니다. 지원되는 종류: `ip` , `cidr` , `range` ,
`country` (ISO 코드), `region` , `city` , `district` , `asn` ,
`geo` . 지리적 이름은 구성된 공급자의 필드와 일치해야 합니다. 필드가 없으면 액세스 권한이 부여되지
않습니다. `common_nearby` 는 학습된 공통 위치로부터 100km 이내의 안전한 IP를 허용하거나 좌표가
없는 경우 도시/지역을 일치시키는 것을 허용합니다. 활성화된 빈 정책은 모든 IP를 거부합니다. 정확한 IP 규칙은
위치 공급자 없이도 작동합니다.

Bearer, 패키지 Basic 및 Docker 파생 자격 증명은 동일한 토큰 정책을 시행합니다. Docker는
라이브 토큰 범위, 비활성화/만료 상태, IP 정책 및 순환 바인딩을 다시 확인하도록 허용합니다. 정책 거부는
`403 API_TOKEN_IP_DENIED` 입니다. 사용할 수 없는 필수 위치 조회는 `503` 입니다. 구성된
신뢰할 수 있는 프록시만 전달된 클라이언트 주소를 제공합니다.

## 폐기 및 로그 정리

`GET /api/auth/profile/retirement` 은 `AccountRetirementPlan` 을
반환합니다. DELETE는 1 KiB로 제한되는 `AccountRetirementRequest` 를 허용합니다. 둘
다 소유자의 브라우저 세션이 필요합니다. 확인은 사용자 이름과 동일해야 합니다. 차단된 DELETE는 `409` 및
protobuf 계획을 반환합니다. 성공은 `204` 입니다. 유럽 ​​IP 분류는 보유된 이메일 소유권, 개인
보안 상태 및 관련 감사 기록을 즉시 제거합니다. 일반 공개 묘비/유물 기록은 삭제되지 않습니다. 분류는 거주지
확인이나 삭제 권한에 대한 운영자 검토를 대체하지 않습니다.

관리자 데이터베이스 정리에는 30일보다 오래된 감사/활동/시스템 및 트래픽 공제 로그가 포함되며, 최근 로그 및
계정 만료 보존 기간을 유지하고, 자동으로 성공을 주장하는 대신 부분 정리 오류를 보고합니다. 백업 및 타사 공급자
보존은 배포 책임으로 유지됩니다.

## 공급자 확장

OAuth 설정은 제한된 공급자별 JSON `perms` 개체, 선택적 서버 간 `logout_url` 및
`reuse_authorization` 를 허용합니다. 명시적으로 호환되는 공급자만 `perms` 또는
POST/Bearer 로그아웃을 사용할 수 있습니다. 브라우저 종료 세션 URL은 서로 바꿔 사용할 수 없습니다.
OpenID Connect 로그인은 `prompt=none` 를 시도한 다음 새로운 상태/PKCE 및 원래의 단기
동의 게이트를 사용하여 최대 한 번 대화형으로 재시도합니다. 공급자가 요구하는 동의를 억제할 수 없습니다.

`POST /api/auth/oauth/:provider/logout` 은 현재 일치하는 공급자 쿠키 세션만
허용하고 일반 로그아웃 (또는 공급자 증명 없이 `204` )과 동일한 protobuf `LogoutResponse`
을 반환합니다. 로컬 해지가 먼저 발생합니다.
`POST /api/auth/oauth/:provider/disconnect` 및 프로필 바인딩의 DELETE는
마지막 로그인 방법 보호를 유지합니다. 연결 해제는 공급자 전체의 토큰 취소가 아닙니다. 서명된 해지/백채널
엔드포인트는 별도의 검사를 유지합니다.
