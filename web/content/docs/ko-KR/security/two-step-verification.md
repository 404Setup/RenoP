---
title: 2단계 인증
order: 4
category: 보안
description: Passkey 두 번째 요소, 인증자 설정, 복구 및 개인 확인 API
---

# 2단계 인증

## 로그인 동작

계정 보안 패널에서 2단계 인증을 구성하세요. 비밀번호 또는 타사 로그인에 성공한 후 RenoP에서는 브라우저
세션을 실행하기 전에 구성된 두 번째 요소가 필요합니다. 인증자와 보조 Passkey가 모두 활성화되어 있으면 둘
중 하나가 이 단계를 완료할 수 있습니다. 2단계 사용에 할당된 Passkey는 자체적으로 로그인할 수 없습니다.
기본 Passkey 뒤에는 여전히 인증자 코드가 올 수 있습니다.

두 번째 요소가 필요할 때 비밀번호 및 기본 Passkey 로그인은
`X-Renop-Error-Code: MFA_REQUIRED` 과 함께 `409` 을 반환합니다. GitHub 및
기타 구성된 OAuth 공급자는 로컬 `return_to` 대상을 사용하여 `/account/login?mfa=1`
로 돌아갑니다. 개인 HttpOnly `renop_mfa` 쿠키는 보류 중인 확인 끝점만 승인합니다. 브라우저
세션이 아닙니다. 챌린지는 2분 후에 만료되고 일회용이며 다시 시작할 때 삭제됩니다. 이 프로세스에는 최대
4,096개의 챌린지가 유지되며 계정당 8개가 포함됩니다.

Passkey 로그인, 2단계 인증 및 등록은 시작 버튼에 카운트다운을 표시합니다. 각 기본 프롬프트는 최대 60초
또는 서버에서 요청한 더 짧은 시간 제한 동안 지속됩니다. 시간 초과는 프롬프트를 취소하고 보류 중인 2단계 인증
확인을 포함하여 해당 로그인 시도를 종료합니다. 늦은 자격 증명은 삭제됩니다. 다시 시도하려면 로그인을 다시
시작하세요. 다른 곳으로 이동하면 완료되지 않은 프롬프트도 취소됩니다. 취소, 사용할 수 없거나 거부된 자격 증명,
지원되지 않거나 안전하지 않은 환경, 중복 등록 및 충족되지 않은 확인 요구 사항은 브라우저 예외를 노출하지 않고
현지화된 메시지를 표시합니다.

## 인증기 설정

**Authenticator 앱** 옆에 있는 **설정**을 선택하세요. 표시된 QR 코드를 스캔하거나 시간 기반
코드, SHA-1, 6자리 및 30초 기간을 사용하여 표시된 키를 수동으로 입력하세요. QR 이미지는 RenoP에
의해 생성됩니다. 설정 자료는 외부 QR 서비스로 전송되지 않습니다. 2분 이내에 앱의 코드로 확인하세요. 확인되지
않은 설정은 로그인 정책을 변경하지 않습니다.

코드는 [RFC 6238](https://www.rfc-editor.org/info/rfc6238/) 을 따르며
서버 시간 전후의 한 시간 단계를 허용합니다. 서버와 장치 시계를 동기화된 상태로 유지하세요. 설정 확인 코드를
포함하여 성공적으로 사용된 카운터는 재사용할 수 없습니다. 필요한 경우 다음 코드를 기다리십시오. 5분 동안의 계정
창에서 5개의 거부된 코드는 해당 창이 끝날 때까지 추가 코드 시도를 차단합니다. 새로운 로그인 질문은 제한을
재설정하지 않습니다.

## Passkey을 두 번째 요소로

**Passkey을 두 번째 요소**로 활성화하기 전에 계정에 Passkey을 등록하세요. 비밀번호 로그인 또는
연결된 타사 계정을 기본 방법으로 계속 사용할 수 있어야 합니다. RenoP는 이 옵션이 활성화된 동안 마지막 기본
메서드를 비활성화하거나 마지막 보조 메서드 Passkey를 삭제하는 것을 방지합니다. 마지막 Passkey를
제거하기 전에 옵션을 비활성화하십시오. 보조 어설션에는 WebAuthn 사용자 확인이 필요합니다.

## 인증 API

아래의 로그인 및 인증자 설정 JSON 본문에는 `Content-Type: application/json` 이
필요하며 4,096바이트로 제한됩니다. 보안 설정 변형에는 현재 브라우저 쿠키가 필요합니다. MFA가 없으면 마지막
2분 이내에 로그인하세요. 이전 세션은 `MFA_REAUTH_REQUIRED` 을 수신합니다. MFA를 사용하여 각
돌연변이에 대한 새로운 두 번째 요소를 확인합니다. 설정을 성공적으로 변경하면 다른 브라우저 세션이 취소됩니다.
응답에는 `totp_enabled` 및 `passkey_second_factor` 이 포함되며 인증자 키는 포함되지
않습니다.

MFA가 활성화된 경우 API 토큰 변경 및 인증자, 패스키, 공급자 계정 또는 서명 키 제거에는 일회용 증명이
필요합니다. 바이너리 `SecurityVerificationRequest` 을
`POST /api/auth/profile/security/verify` 로 전송하여 메서드, 경로 및 정확한 요청
바이트를 바인딩합니다. `POST /api/auth/profile/security/passkey/begin` 를
사용하여 보조 Passkey 어설션을 시작하거나 현재 사용되지 않는 TOTP 코드를 사용하세요.
`X-Renop-Security-Verification` 에 반환된 `verification_id` 을 사용하여
재시도하세요. 증명은 브라우저 세션 및 보안 스냅샷에 바인딩되며 1분 후에 만료되며 재사용할 수 없습니다. 누락된
증명은 `SECURITY_VERIFICATION_REQUIRED` 와 함께 HTTP 428을 반환합니다.

| 방법   | 경로                                 | JSON 본문 또는 결과                                                   |
|--------|--------------------------------------|-----------------------------------------------------------------------|
| 받기   | `/api/auth/mfa`                      | `{totp,passkey,expires_at}`                                           |
| 삭제   | `/api/auth/mfa`                      | `204`                                                                 |
| 포스트 | `/api/auth/mfa/totp`                 | `{"code":"012345"}`                                                   |
| 포스트 | `/api/auth/mfa/passkey/begin`        | `{}` → `{options}`                                                    |
| 포스트 | `/api/auth/mfa/passkey/finish`       | `{credential}` → 세션                                                 |
| 포스트 | `/api/auth/profile/mfa/totp/begin`   | `{}` → `{id,secret,uri,qr,expires_at}`                                |
| 포스트 | `/api/auth/profile/mfa/totp/confirm` | `{"id":"setup-id","code":"012345"}` → 보안                            |
| 넣어   | `/api/auth/profile/mfa`              | `{"passkey_second_factor":true}` 또는 `{"totp_enabled":false}` → 보안 |

```json
{"totp_enabled":true,"passkey_second_factor":true}
```

코드, QR 이미지, 설정 키, 챌린지 쿠키를 URL, 로그 또는 브라우저 저장소에 배치하면 안 됩니다. 확인
오류는 `MFA_INVALID` 을 사용하고, 서비스 실패는 `MFA_UNAVAILABLE` 을 사용하며, 독립형
보조 Passkey는 `MFA_PRIMARY_REQUIRED` 를 반환합니다. 성공적인 확인은 바이너리
protobuf `SessionDetails` (`application/x-protobuf`)을 반환하고 일반
HttpOnly 브라우저 세션 쿠키를 설정합니다. JSON 요청 본문은 성공적인 세션 응답 형식을 변경하지
않습니다.

## 복구 및 운영

사용되지 않은 4개의 오프라인 복구 코드는 비밀번호를 재설정하고, 인증자를 제거하고, Passkey 2단계 모드를
끄고, 한 번의 트랜잭션으로 모든 브라우저 세션을 취소합니다. 등록된 패스키는 연결된 상태로 유지되며 기본 로그인에
사용할 수 있게 됩니다. 이메일 비밀번호 복구는 2단계 설정을 유지합니다. 오프라인 복구 코드를 안전한 곳에
보관하고 계정 복구 후 2단계 인증을 다시 구성하세요.

두 번째 요소가 있는 계정은 패키지 클라이언트 및 자동화를 위해 API 토큰을 사용해야 합니다. 프로토콜 인증
경로에서는 계정 비밀번호가 거부됩니다. 범위가 지정되고 마이그레이션된 기존 업로드 토큰은 계속해서 해당 권한을
따릅니다. 2단계 인증을 비활성화하면 비밀번호 로그인이 활성화된 경우 비밀번호 프로토콜 액세스가 복원됩니다.

RenoP는 시작 시 해당 구성에 개인 최상위 수준 `mfa_encryption_key` 을 생성합니다. 인증자
키는 AES-GCM으로 암호화되며 변경할 수 없는 계정 ID에 바인딩됩니다. 해당 키는 설정 응답에서 제외됩니다.
데이터베이스와 함께 구성을 백업하고 인스턴스를 이동할 때 이 키를 보존하세요. 키를 분실하면 인증자 확인이
불가능합니다. 오프라인 복구 코드를 사용하여 액세스를 복원하세요.

두 번째 요소가 활성화된 경우 비밀번호를 변경하려면 새로 구성된 TOTP 코드 또는 보조 Passkey 어설션이
필요합니다. 현재 기본 이메일로 전송된 코드는 메일이 활성화된 경우에도 사용할 수 있습니다.
`PUT /api/auth/profile/password` 은 `factor` (`totp`, `passkey` ,
`email` )와 함께 이진수 `UpdatePasswordRequest` 과 그 증명을 사용합니다. (`totp_code`, `challenge_id` + `passkey_credential` 또는
`email_code` ). `POST /api/auth/profile/password/passkey/begin`
을 사용하여 Passkey 증명을 시작합니다. 증명은 현재 브라우저 세션 및 자격 증명 상태에 바인딩되고 한 번
사용되며 성공 후 다른 세션이 취소됩니다.
