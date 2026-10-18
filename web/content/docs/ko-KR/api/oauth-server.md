---
title: OAuth 인가 서버
description: 클라이언트 등록과 승인, 브라우저 동의, PKCE 및 인가 취소.
category: API
order: 90
---

# OAuth 인가 서버

## 설정 및 승인

이 기능은 외부 서비스 로그인과 별개입니다. 관리자는 **OAuth 애플리케이션**에서 활성화하고 공개 발급자 출처를 설정합니다.
로컬 루프백 개발 주소를 제외하면 HTTPS가 필요하며, 기본값은 비활성화입니다.
사용자는 이름, 설명, HTTPS 웹사이트와 개인정보 처리방침, 정확한 콜백 주소 및 권한 범위를 등록합니다.
공개 클라이언트에는 비밀키가 없습니다. 기밀 클라이언트는 비밀키를 한 번만 받아 서버에 보관합니다.
등록과 메타데이터 변경은 관리자 승인이 필요합니다. 신청 중인 새 콜백과 범위는 활성화되지 않습니다.
편집, 심사, 비활성화, 삭제 또는 비밀키 교체 시 기존 인가 코드와 접근 토큰이 무효화됩니다.

| 브라우저 작업            | 엔드포인트                                                         |
|--------------------------|--------------------------------------------------------------------|
| 서비스 상태              | `GET /api/oauth/status`                                            |
| 내 애플리케이션          | `GET /api/oauth/applications`                                      |
| 등록                     | `POST /api/oauth/applications`                                     |
| 메타데이터 제출          | `PUT /api/oauth/applications/{id}`                                 |
| 심사 또는 수명 주기 작업 | `POST /api/oauth/applications/{id}/actions`                        |
| 동의 요청 준비           | `GET /api/oauth/authorization`                                     |
| 동의 요청 응답           | `POST /api/oauth/consent`                                          |
| 내 인가                  | `GET /api/oauth/grants`                                            |
| 인가 취소                | `DELETE /api/oauth/grants/{id}`                                    |
| 관리자 설정              | `GET /api/settings/oauth-server`, `PUT /api/settings/oauth-server` |

브라우저 작업은 바이너리 `application/x-protobuf`와 세션 쿠키를 사용하며 API 토큰이나 비밀번호를 받지 않습니다.
MFA를 활성화하면 애플리케이션과 설정 변경에 기존 일회용 보안 검증 절차를 사용합니다.
심사는 현재 애플리케이션 개정 번호에 결합되며 심사자의 실시간 권한을 다시 확인합니다.

## 프로토콜 및 동의

검색 엔드포인트는 `GET /.well-known/oauth-authorization-server`입니다. `GET /oauth/authorize`에 `response_type=code`,
등록된 `client_id`, 정확한 `redirect_uri`, `scope`, 비어 있지 않고 예측 불가능한 `state`, `code_challenge`,
`code_challenge_method=S256`을 보냅니다. 콜백 조각, 와일드카드 및 중복 매개변수는 거부됩니다.
브라우저에서 로컬 로그인 후 승인된 애플리케이션, 개인정보 링크, 정확한 목적지와 요청 정보가 표시됩니다.
동의 요청은 5분 후 만료되고 해당 브라우저 세션에 결합되며 한 번만 응답할 수 있습니다. 거부하면
`error=access_denied`를 반환합니다. 콜백에서 `state`와 `iss`를 모두 검증한 뒤 코드를 수락하세요.

2분 동안 유효한 코드는 `POST /oauth/token`에 폼 인코딩과 원래 PKCE 검증값을 보내 교환합니다.

```sh
curl --request POST "$RENOP_URL/oauth/token" \
  --data-urlencode "grant_type=authorization_code" \
  --data-urlencode "client_id=$CLIENT_ID" \
  --data-urlencode "code=$CODE" \
  --data-urlencode "redirect_uri=$REDIRECT_URI" \
  --data-urlencode "code_verifier=$CODE_VERIFIER"
```

기밀 클라이언트는 `client_secret_basic` 또는 `client_secret_post`로 추가 인증하며 두 방식을 동시에 보내지 않습니다.
접근 토큰의 유효 기간은 15분입니다. `GET /oauth/userinfo`는 해당 토큰의 Bearer 인증 헤더만 받습니다.
쌍별 `sub`는 클라이언트마다 다릅니다. `profile`은 사용자 이름과 표시 이름만 공유하고 `email`은 제공 가능한
인증된 기본 이메일만 공유합니다. 역할, 저장소 권한, 외부 서비스 인가 및 인증 정보는 공유하지 않습니다.
OAuth 인가 코드 서비스이며 OpenID Connect가 아닙니다. ID 토큰, 암시적·비밀번호 인가 및 갱신 토큰은 없습니다.

## 취소 및 제한

`POST /oauth/revoke`는 폼 인코딩, 토큰 및 동일한 클라이언트 인증을 사용합니다. 알 수 없거나 이미 취소된
토큰에도 성공을 반환해 소유자를 노출하지 않습니다. 유효한 코드 재사용 시 그 코드로 발급된 접근 토큰도 취소됩니다.
계정 보안 변경, 유효한 차단, 탈퇴, 만료 및 애플리케이션 소유자 차단도 접근을 무효화합니다.
서비스 비활성화 또는 발급자 변경은 이전 인가를 무효화하며 다시 활성화해도 복구되지 않습니다.
공개 프로토콜 엔드포인트는 브라우저 인증 정보를 보내지 않는 CORS를 허용합니다. 브라우저 관리는 기존 출처 정책을 따릅니다.
계정당 32개, 인스턴스 전체 2,048개 애플리케이션을 등록할 수 있습니다. 동의, 코드 및 토큰 기록은 각각
계정별·전체 상한, 만료 정리 및 제한된 네트워크 승인 절차를 갖습니다. 인증 정보는 로그에 기록하지 않습니다.
