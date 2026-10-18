---
title: 보안 검증
order: 16
category: 보안
description: CAPTCHA 공급자 및 보호된 브라우저 작업 구성
---

# 보안인증

## 공급자 및 범위

보안 확인 설정 페이지에서 CAPTCHA를 구성하세요. 사용 가능한 모드가 비활성화되었습니다. reCAPTCHA
v2 확인란, reCAPTCHA v2 보이지 않음, reCAPTCHA v3, Cloudflare Turnstile,
hCaptcha 및 친숙한 보안 문자 v2. 공급자가 제공하는 일치하는 사이트 키와 비밀/API 키를 사용하세요.

비밀번호 로그인, 등록, 수동 이메일, 글로벌 팀 생성, 퍼블리싱 도메인 생성, 패키지 생성을 독립적으로
선택하세요. 보안 확인이 활성화된 경우 타사 로그인 또는 Passkey 로그인을 시작하려면 확인을 완료하고 유효한
증명을 제공해야 합니다. 등록 이메일 요청은 활성화된 경우 수동 메일 확인을 사용하고 그렇지 않은 경우 등록 확인을
사용합니다. 등록을 완료하는 것은 별도의 보호되는 작업입니다.

대화형 브라우저/익명 작업에만 챌린지가 필요합니다. 유효한 API 토큰 및 프로토콜 비밀번호 자격 증명은
제외됩니다. 이는 사용자 에이전트가 아닌 확인된 서버 측 자격 증명에 의해 결정됩니다. Maven 브라우저 업로드
및 청크 업로드 초기화는 새 카탈로그 패키지를 확인합니다. 기존 패키지 및 승인된 자동 게시는 일반 권한을
유지합니다.

비밀은 쓰기 전용입니다. 변경되지 않은 공급자와 사이트 키는 빈 비밀을 유지합니다. 공급자 비활성화를 포함하여 둘
중 하나를 변경하면 이전 암호가 지워집니다. reCAPTCHA v3의 기본값은 최소 점수 0.5입니다. 서버
도메인과 공급자 콘솔에서 허용되는 호스트 이름을 구성합니다. 친숙한 보안 문자는 글로벌 및 EU 엔드포인트를
지원합니다.

호스트 이름 확인은 reCAPTCHA 및 Turnstile에 적용됩니다. hCaptcha는 호스트 이름 필드가
통계적이므로 예상 사이트 키를 확인합니다. 친숙한 보안 문자는 사이트 키를 확인하고 공급자가 사이트 키를 제공하면
출처를 확인합니다.

```yaml
captcha:
  provider: turnstile
  site_key: YOUR_SITE_KEY
  secret_key: YOUR_SECRET_KEY
  min_score: 0.5
  friendly_region: global
  scopes:
    password_login: true
    registration: true
    manual_mail: true
    super_team_create: false
    domain_create: false
    package_create: false
```

## 브라우저 확인

브라우저가 쿠키 기본 설정에서 선택적 확인 서비스를 허용한 후에만 타사 코드가 격리된 위젯 프레임에 로드됩니다.
취소, 탐색, 동의 철회를 수행하면 프레임이 제거됩니다. 공급자는 결과를 성공적으로 검증해야 합니다. 오류, 낮은
점수, 잘못된 작업 및 잘못된 호스트 이름은 거부됩니다.

브라우저는 작업이 시작되기 전에 명시적인 CAPTCHA 필수 응답이 표시된 후에 한 번만 재시도합니다. 네트워크
오류, 이메일 제출 불확실성 및 기타 오류는 자동 재생을 트리거하지 않습니다.

## API 계약

`GET /api/captcha` 은 공개 공급자 설정을 반환하고 필요한 HttpOnly nonce 쿠키를
설정합니다. `POST /api/captcha/verify` 은 JSON 필드 `scope` , `provider`
, `site_key` 및 `response` 를 허용합니다. 응답은 16 KiB로 제한되고 JSON 요청은
32 KiB로 제한됩니다. 성공적인 확인은 120초 동안 유효한 일회용 `proof` 을 반환합니다.

보호된 작업을 다시 시도할 때 동일한 브라우저 쿠키를 사용하여 `X-Renop-Captcha` 또는 쿼리
매개변수 (`captcha` 또는 `proof` )를 통해 증명을 보냅니다. 이는 범위, 브라우저 세션 및 현재
공급자 구성에 바인딩됩니다. 누락된 확인은 `X-Renop-Error-Code: captcha_required` 및
`X-Renop-Captcha-Scope` 와 함께 `428` 을 반환합니다. 유효하지 않거나 재생된 증명은
`400` 을 반환합니다. 공급자 오류는 `503` 을 반환합니다.

`GET /api/settings/captcha` 및 `PUT /api/settings/captcha` 에는 설정
관리 권한이 필요하며 JSON을 사용합니다. 응답은 비밀을 반환하지 않습니다. 설정은 즉시 적용됩니다. 개인 구성을
변경하면 미해결 승인이 무효화됩니다.

[reCAPTCHA](https://developers.google.com/recaptcha/docs/verify)
·
[reCAPTCHA v3](https://developers.google.com/recaptcha/docs/v3)
·
[Turnstile](https://developers.cloudflare.com/turnstile/get-started/server-side-validation/)
· [hCaptcha](https://docs.hcaptcha.com/) ·
[친절한 보안 문자](https://developer.friendlycaptcha.com/docs/v2/getting-started/verify)
