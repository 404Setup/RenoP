---
title: 인증 API
order: 2
category: API 참조
description: 브라우저 세션, 프로필, 로그인 방법, 복구 코드 및 세션 취소
---

# 인증 API

브라우저 인증은 HttpOnly `renop_session` 쿠키를 사용합니다. 세션 비밀은 프로필 또는 세션 목록
API에 의해 반환되지 않으며 요청 헤더 및 URL에서 거부됩니다. 개인 보안 엔드포인트는 브라우저 세션만 허용하며
비밀번호나 API 토큰은 허용하지 않습니다.

브라우저 로그인 페이지는 `/account/login`입니다. 비밀번호, Passkey 및 타사 로그인은 선택적
`return_to` 쿼리 매개변수의 로컬 경로 이름으로 반환됩니다. 쿼리 및 조각은 유지되지 않습니다. 외부
주소, 인증 엔드포인트 및 1,024자보다 긴 값은 `/`로 대체됩니다. 만료된 세션은 로그인을 엽니다. 인증된
권한 거부는 세션을 종료하지 않고 홈으로 돌아갑니다.

[2단계 인증](../security/two-step-verification.md)에서는 인증자 설정, 보조
비밀번호, 보류 중인 로그인 응답 및 복구를 다룹니다. 보조 Passkey는 기본 로그인 방법으로 간주되지
않습니다. 오프라인 복구는 인증자를 제거하고 보조 패스키를 끕니다. 이메일 비밀번호 복구는 두 설정을 모두
유지합니다.

## 비밀번호 또는 이메일 로그인

- **경로**: `POST /api/auth/login`
- **인증**: 없음.
- **본문**: protobuf `LoginRequest`; JSON 필드 이름은 아래와 같습니다. `name`는 사용자 이름 또는 개인 로그인 이메일을 허용합니다.

### 요청

```json
{
  "name": "admin",
  "secret": "your_password"
}
```

### 세션 결과

HTTPS가 감지되면 성공은 `renop_session`을 `HttpOnly`, `SameSite=Lax` 및
`Secure`로 설정합니다. protobuf `SessionDetails` 본문에는 계정 권한과 경로가 포함되어
있지만 `session_token`는 비어 있습니다.

## Passkey 및 GitHub 로그인

- **Passkey 시작**: `POST /api/auth/fido/login/begin`
- **Passkey 마무리**: `POST /api/auth/fido/login/finish`
- **GitHub 시작**: `GET /api/auth/oauth/github/start` (`GET /api/auth/github/start`)
- **GitHub 콜백**: `GET /api/auth/github/callback`
- **GitHub 가용성**: `GET /api/auth/github/status`

GitHub 로그인은 관리자가 OAuth를 구성한 후에만 나타납니다. RenoP는 사용자 및 조직 읽기 액세스를
요청하고, 변경할 수 없는 공급자 ID와 현재 주요 스냅샷을 저장하고, 로그아웃 및 해지를 위해 암호화된 세션
부여에 공급자 권한을 유지합니다. 부여는 공개 세션 ID 및 현재 공급자 구성에 대해 인증됩니다. OAuth 자격
증명은 공개 프로필이나 세션 목록에서 반환되지 않습니다.

연결 해제된 GitHub ID에는 이제 [계정 등록](../security/registration.md)과
비밀번호가 필요합니다. OAuth이 `read:user read:org user:email`을 요청합니다. 콜백에는
승인을 시작한 브라우저 쿠키가 필요합니다.

Microsoft, Google, GitLab, Cloudflare, Stack Exchange 및 사용자 정의
OAuth 클라이언트는 [타사 로그인 API](../security/oauth-login.md)를 사용합니다. 계정
바인딩, 필수 등록 이메일 확인, 선택적 프로필 가져오기 및 동일한 두 번째 요소 정책을 지원합니다.

## 현재 계정 및 공개 프로필

- **현재 세션**: `GET /api/auth/me`
- **개인 프로필**: `GET /api/auth/profile`
- **사용자 이름 또는 닉네임 업데이트**: `PUT /api/auth/profile`
- **비밀번호 업데이트**: `PUT /api/auth/profile/password`
- **로그아웃**: `POST /api/auth/logout`
- **공개 프로필**: `GET /api/users/:username/profile`
- **패키지 멤버십**: `GET /api/users/:username/memberships?format=cargo|docker|maven|npm`

두 번째 요소가 활성화된 경우 비밀번호를 변경하려면 새로 구성된 TOTP 코드 또는 보조 Passkey 어설션이
필요합니다. 현재 기본 이메일로 전송된 코드는 메일이 활성화된 경우에도 사용할 수 있습니다. `PUT /api/auth/profile/password`은 `UpdatePasswordRequest`과
`factor`(`totp`, `passkey`, `email`)와 그 증명을 사용합니다. (`totp_code`,
`challenge_id` + `passkey_credential` 또는 `email_code`). `POST /api/auth/profile/password/passkey/begin`을 사용하여 Passkey
증명을
시작합니다. 증명은 현재 브라우저 세션 및 자격 증명 상태에 바인딩되고 한 번 사용되며 성공 후 다른 세션이
취소됩니다.

표시되는 프로필 경로는 사용자 이름을 사용합니다. 변경할 수 없는 사용자 ID는 내부적으로 유지됩니다.
`HIDDEN` 저장소 멤버십이 생략되었습니다. 비공개 멤버십은 승인된 뷰어에게만 반환됩니다.

## 계정 보안

계정 보안 경로에는 현재 브라우저 세션이 필요하며 `Cache-Control: no-store`을 반환합니다.

### 이메일 및 비밀번호 로그인 정책

- **읽기 상태**: `GET /api/auth/profile/security`
- **이메일 설정**: `PUT /api/auth/profile/email`; 자세한 내용은 [보안 이메일 확인](../security/email-verification.md)을 참조하세요.
  대기 중인 확인 및 GitHub 확인.
- **비밀번호 로그인 활성화 또는 비활성화**: `PUT /api/auth/profile/password-login`
- 비밀번호 로그인은 기본 Passkey 또는 타사 계정이 연결된 상태에서만 비활성화될 수 있습니다. 활성화
  구성된 것이 필요합니다
  비밀번호.

### 이메일 비밀번호 복구

독립 페이지 `/account/forgot-password`에서는 계정에 기록된 개인 이메일을 확인합니다. 메일이
비활성화되면 이 페이지와 요청/확인 API는 `404`을 반환합니다. 로그인 및 복구 페이지에서는 이메일 복구
링크를 숨깁니다. `/account/recovery`의 오프라인 복구는 계속 사용 가능합니다.

- **가용성**: `GET /api/auth/password-reset/status`은 `{"enabled":true}` 또는 `{"enabled":false}`를 반환합니다.
- **코드 전송**: `POST /api/auth/password-reset/request`은 `{"email":"admin@example.com"}`를 허용합니다. 다음과 같이 `202`를 반환합니다.
  `{id,status,ticket}` 지속형 대기열 삽입 후 전송 전.
- **배달**: `GET /api/auth/mail/:id`이 `X-Renop-Mail-Ticket`의 개인 티켓을 수락합니다. 페이지는 3마다 폴링합니다.
  최대 10분 동안 초 동안 지속되고, 떠나면 중지되며 실패 또는 불확실한 전달을 표시합니다. 공급자 승인은
  수신자 배달을 증명하지 않습니다. URL과 브라우저 저장 공간에 티켓을 보관하세요.
- **재설정**: `POST /api/auth/password-reset/confirm`는 아래 JSON을 허용합니다. 두 POST 본문 모두 필요
  `Content-Type: application/json`이며 4,096바이트로 제한됩니다. 비밀번호는 6~72 UTF-8 바이트를 포함해야 합니다.

```json
{"email":"admin@example.com","code":"01234567","new_password":"new_secure_password"}
```

8자리 코드는 10분 후에 만료되며 5번의 잘못된 시도를 허용합니다. 각 주소에는 구성된 IP 전송 제한 외에도
60초의 발급 휴지 시간이 있습니다. 성공적으로 대기열에 추가된 교체는 이전 코드를 무효화합니다. 삽입이 실패하면
보존됩니다. 대기열 삽입, 코드 저장 및 요금 계산이 함께 커밋됩니다. 최대 2,048개의 이메일 증명이
유지됩니다. 만료된 교정본은 삽입 전과 주기적인 정리를 통해 정리됩니다.

수신자 정책에서 허용하는 모든 유효한 주소는 등록되지 않은 주소를 포함하여 동일한 소유권 확인 이메일을 수신하므로
상태 조회에서는 계정이 존재하는지 여부가 밝혀지지 않습니다. 재설정하려면 발행 시 캡처된 계정 ID, 이메일,
비밀번호 및 보안 개정이 유효한 상태로 유지되어야 합니다. 이후 등록에는 이전에 발급된 코드를 사용할 수 없습니다.
은퇴하면 기존 코드가 무효화됩니다.

성공하면 코드가 소비되고, 비밀번호가 재설정되고, 비밀번호 로그인이 활성화되고, 브라우저 세션이 원자적으로
취소됩니다. `{status:"success",username}`을 반환하고, 브라우저 쿠키를 지우고, 로그인
페이지를 반환합니다. 다른 자격 증명은 연결된 상태로 유지되며 금지는 계속 유효합니다.
`ACCOUNT_EMAIL_CODE_INVALID`은 무효, 만료, 소진, 소비 또는 오래된 증명을 다룹니다. 속도
제한은 `429`를 반환합니다. 대기열 또는 서비스 오류는 `503`을 반환합니다. 모든 응답은
`Cache-Control: no-store`를 사용합니다.

### 복구 코드

독립 실행형 복구 페이지는 로그인 페이지의 **계정 복구**에서 사용할 수 있는
`/account/recovery`입니다. 이메일 전달 없이도 작동합니다. 복구 후 브라우저는 이전 세션을 지우고
입력된 사용자 이름으로 로그인으로 돌아가며 유효한 로컬 `return_to` 대상을 유지합니다. 복구 코드와
비밀번호는 페이지를 떠날 때 삭제되며 브라우저 기록에 저장되지 않습니다.

- **생성**: `POST /api/auth/profile/recovery-codes`
- **비밀번호 재설정**: `POST /api/auth/recovery/password`
- 세대에서는 12개의 일회용 코드를 한 번 반환합니다. RenoP는 일반 텍스트가 아닌 Argon2id 검증자를 저장합니다. 복구에는 4개가 필요합니다.
  사용하지 않는 코드를 구분하고, 이를 원자적으로 소비하고, 기존 세션을 취소하고, 비밀번호 로그인을 다시 활성화합니다.

```json
{
  "identifier": "admin@example.com",
  "codes": ["CODE-ONE", "CODE-TWO", "CODE-THREE", "CODE-FOUR"],
  "new_password": "new_secure_password"
}
```

오프라인 코드 복구에서는 현재 기본 이메일 또는 교체 후 14일 이내의 이전 기본 이메일과 사용하지 않은 코드
4개를 허용합니다. 이전 기본을 통한 복구는 이를 복원하고 교체된 기본을 제거하며 복구 창을 지웁니다. 사용자
이름과 일반 별칭은 복구 요청을 식별할 수 없습니다. 일반적인 기본 이메일 변경은 14일 동안 복구 코드 교체,
암호 키 추가/제거, 두 번째 요소 변경을 차단합니다 (`ACCOUNT_SECURITY_HOLD`). 기존 요소는
여전히 작동합니다. 초기 복구 코드 세트가 생성될 수 있습니다. 이 기간 동안에는 이전 예비 선거를 제거할 수
없습니다. 개인 보안 응답에는 `security_hold_until` 및
`previous_primary_emails`(`email`, `expires_at`)가 포함됩니다.

## 로그인 방법 관리

- **패스키 나열**: `GET /api/auth/profile/fido`
- **Passkey 등록**: `POST /api/auth/profile/fido/register/begin` 그런 다음
  `POST /api/auth/profile/fido/register/finish`
- **Passkey 삭제**: `DELETE /api/auth/profile/fido/:device_id`
- **링크된 GitHub ID 읽기**: `GET /api/auth/profile/github`
- **GitHub 연결 끊기**: `DELETE /api/auth/profile/oauth/github` (`DELETE /api/auth/profile/github`)

마지막으로 작동하는 로그인 방법은 제거하거나 비활성화할 수 없습니다.

## 브라우저 세션

- **목록**: `GET /api/auth/profile/sessions`
- **하나 취소**: `DELETE /api/auth/profile/sessions/:session_id`
- **다른 모든 세션 취소**: `POST /api/auth/profile/sessions/revoke-others`

세션 목록은 공개 ID, 로그인 방법, 타임스탬프, IP 및 사용자 에이전트를 노출합니다. 그들은 쿠키 비밀을 결코
노출하지 않습니다.

## 영구계정 폐쇄

`GET /api/auth/profile/retirement`은 현재 계정의 폐쇄 계획을 반환합니다. 이 경로와
`DELETE /api/auth/profile/retirement` 모두 브라우저 세션이 필요합니다. GET 및
차단된 DELETE 응답은 protobuf `AccountRetirementPlan`를 사용합니다. DELETE는
protobuf `AccountRetirementRequest`(최대 1 KiB)을 허용합니다. 디코딩된 필드:

```json
{"confirmation":"alice"}
```

확인은 현재 사용자 이름과 일치해야 합니다. 성공적으로 종료되면 `204 No Content`이 반환됩니다. 잘못된
확인은 `ACCOUNT_RETIREMENT_CONFIRMATION`와 함께 `400`을 반환합니다. 해결되지 않은
요구 사항은 `ACCOUNT_RETIREMENT_BLOCKED`와 함께 `409` 및 현재 계획을 반환합니다.
계획에는 `eligible`, `protected_role`, `super_team_owner_count`,
`maven_domain_owner_count`, `package_owner_count` 및
`pending_review_count`이 포함됩니다.

시스템 관리자와 저장소 중재자는 계정을 폐쇄할 수 없습니다. 계정은 더 이상 글로벌 팀 T4 역할을 보유하거나,
활성 Maven 도메인을 소유하거나, L4에서 더 이상 사용되지 않는 패키지를 소유하거나, 보류 중인 검토 요청이
있어서는 안 됩니다. 다시 시도하기 전에 소유권을 이전하거나, 게시 도메인을 닫거나, 패키지를 영구적으로 사용
중단하세요.

폐쇄는 계정과 사용자 이름을 영구적으로 잠그고, 모든 팀 멤버십을 제거하고, 모든 타사 로그인 바인딩을 해제하고,
패스키, 세션, API 토큰, 프로필 사진, 복구 코드 및 메시지를 제거합니다. 로그인하면
`ACCOUNT_DELETED`이 반환됩니다. 개인 이메일은 14일 동안 예약되어 있습니다. 활동은 30일 동안
유지됩니다. 제한된 예약 정리 릴리스가 만료된 보류입니다. 게시된 패키지는 다운로드 가능한 상태로 유지됩니다.

공개된 제3자 ID는 즉시 다른 활성 계정에 연결될 수 있습니다. 폐기된 사용자 이름이 해제되거나, 이메일 보유
기간이 단축되거나, 폐기된 리소스의 소유권이 복원되지는 않습니다.

시스템 관리자는 `GET /api/tokens/:name/retention`을 사용하여 마감일을 읽고,
`DELETE /api/tokens/:name/retention/email`을 사용하여 이메일을 조기에 릴리스하고,
`DELETE /api/tokens/:name/retention/audit`를 사용하여 활동을 조기에 삭제할 수
있습니다. 마감일 및 완료 필드는 Unix 밀리초 (`deleted_at`, `email_release_at`,
`email_released_at`, `audit_purge_at` 및 `audit_purged_at`)를
사용합니다. 관리자 `DELETE /api/tokens/:name`는 동일한 영구 폐쇄 요구 사항을 따릅니다.

[법률 문서 및 쿠키 선택](../configuration/legal.md)

[보안인증](../security/captcha.md)

## 공개 프로필 링크

`PUT /api/auth/profile/links`은 바이너리 protobuf
`UserProfileLinks`(최대 10 KiB)을 허용하고 동일한 스키마를 반환합니다. 아래의 디코딩된 JSON
예는 웹사이트, Discord 및 사용자 정의 링크와 `visibility.github` 및
`visibility.gitlab`을 보여줍니다. 두 플래그 모두 기본값은 false입니다. GitHub URL 및
`providers`는 읽기 전용입니다. 링크는 현재 바인딩된 ID에서 제공되며 GitLab 바인딩은 구성된 서비스
기관과 일치해야 합니다. 공개 상태 기본 설정은 소유자 전용입니다. 글로벌 팀 GitHub URL은 편집 가능한
상태로 유지됩니다.

```json
{"website":"https://example.com","visibility":{"github":true,"gitlab":false}}
```

## 공급자 로그아웃 및 해지

`POST /api/auth/logout`은 로그인 공급자에 접속하기 전에 로컬 브라우저 세션을 제거합니다. 공급자
승인이 없는 세션에 대해서는 `204`을 반환합니다. 그렇지 않으면 `local_revoked`,
`provider` 및 `provider_status`(`revoked`과 함께 이진수 protobuf
`LogoutResponse`를 반환합니다. `failed`, `unavailable` 또는
`unsupported`). 공급자 오류는 로컬 세션을 복원하지 않습니다. `POST /api/auth/oauth/:provider/revoke`은 현재 쿠키 인증 세션이 해당 공급자에 속하는지 확인한
후 동일한 작업을 수행합니다. API 토큰은 이를 호출할 수 없습니다.

`POST /api/auth/oauth/:provider/backchannel-logout`은 표준 양식 필드
`logout_token`를 허용합니다. 서명된 OIDC JWT에는 구성된 발급자 및 대상, `iat`,
`exp`, `jti` 및 백 채널 로그아웃 이벤트가 있어야 합니다. `sub`, `sid` 또는 둘 다를 식별해야
하며 `nonce`을 포함해서는 안 됩니다. 10분보다 오래된 이벤트는 거부됩니다.

`POST /api/auth/oauth/:provider/revoked`은 바이너리 protobuf
`ProviderRevocationRequest`을 허용합니다. 최소 32바이트의 쓰기 전용
`revocation_secret`를 구성한 다음 `X-Renop-Signature-256: sha256=<hex HMAC-SHA256 of the exact request bytes>`을 보냅니다. 메시지에는
`event_id`, `subject`, `session_id`, Unix-millisecond
`issued_at` 및 확인된 `issuer`이 포함되어 있습니다. OIDC 클라이언트. OAuth-클라이언트만
`issuer`를 비워 둡니다. 다른 웹훅 형식을 사용하는 공급자에는 신뢰할 수 있는 어댑터가 필요합니다. 그들의
기본 신체는 여기에서 허용되지 않습니다.

콜백은 유효하고 반복되는 이벤트에 대해 `200`, 유효하지 않거나 오래된 청구에 대해 `400`, 유효하지 않은
HMAC에 대해 `401`, 승인 또는 지속 시 `429`/`503`를 반환합니다. 사용할 수 없습니다. 구성된
권한 내에서 일치하는 이전 세션만 취소됩니다. ID 바인딩 및 API 토큰은 유지됩니다. 재생 또는 지연된 MFA
증명은 취소된 세션을 다시 생성할 수 없습니다.

## 계정 정지

관리자는 공개 사용자 페이지에서 직접 계정을 일시 중지하거나 복원할 수 있습니다. `GET /api/tokens/:name/ban` 실시간 보호/상태를 읽습니다. `PUT /api/tokens/:name/ban`은
JSON `reason_code`, 사용자 정의 `reason`, 선택적
Unix-millisecond `expires_at` 및 `ban_ip`를 허용합니다. `DELETE /api/tokens/:name/ban`은 액세스를 복원합니다. 관리자와 중재자는 정지되기 전에 보호된 역할을
상실해야 합니다. 사전 설정된 이유는 아래 코드를 사용하고 UI에서 번역됩니다. 빈 `reason_code`은
번역되지 않는 사용자 정의 텍스트를 사용합니다.

`harassment_abuse`, `spam_misleading`, `automation`,
`alternate_accounts`, `security_rules`, `harmful_content`,
`terms_violation`, `impersonation`, `copyright`.
