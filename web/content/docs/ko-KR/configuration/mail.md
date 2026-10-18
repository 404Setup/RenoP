---
title: 이메일 전달
order: 6
category: 구성
description: 이메일 공급자, 지속 가능한 전달, 할당량, 청구, 템플릿 및 관리자 API
---

# 이메일 전달

**설정 → 서비스**에서 이메일을 구성하세요. 보내는 계정을 추가하고 공급자 사전 설정을 선택한 다음 해당 자격
증명을 입력하고 저장합니다. 공개 HTTPS URL을 설정한 후 이메일을 활성화하세요. 변경 사항은 RenoP을
다시 시작하지 않고도 후속 대기열 작업에 적용됩니다.

## 구성

```yaml
mail:
  enabled: false
  public_url: https://packages.example.com
  site_name: RenoP
  template_style: card
  delay: {value: 5, unit: second}
  manual_rate: {limit: 1, interval: {value: 2, unit: minute}}
  account_rate: {limit: 50, interval: {value: 1, unit: minute}}
  calibration: {value: 5, unit: minute}
  list_mode: blacklist
  use_disposable_blacklist: false
  addresses: []
  accounts:
    - id: primary
      name: Main mailbox
      enabled: true
      provider: smtp
      preset: smtp-custom
      scenes: ["*"]
      from: noreply@example.com
      from_name: RenoP
      smtp_host: smtp.example.com
      smtp_port: 587
      smtp_security: starttls
      username: noreply@example.com
      password: ""
      quota: {limit: 0, period: month}
      force_send: false
      overage: {limit: -1, period: month}
      balance_micros: null
      fetch_balance: false
      pricing:
        currency: USD
        rounding: proportional
        tiers:
          - {up_to: 0, amount_micros: 100000, batch_size: 1000}
```

하나의 활성화된 계정이 모든 장면을 처리합니다. 여러 개의 활성화된 계정을 사용하면 명시적인 장면 할당이 단일
`*` 대체보다 우선합니다. 활성화된 두 계정은 동일한 장면을 요청할 수 없습니다. 할당되지 않은 장면에는 보낸
사람이 없습니다. RenoP는 자동으로 다른 계정을 선택하지 않습니다. 각 계정에는 안정적인 `id` 이 있습니다.
표시 이름을 편집하면 카운터가 유지됩니다. 계정을 제거하면 작업자가 다음에 메시지를 처리할 때 전송되지 않은
메시지가 취소됩니다. 이메일을 비활성화하거나 계정이 전송을 일시 중지합니다. 기존 메시지는 만료 시간을 유지합니다.

`delay` 은 초, 분 또는 시간을 허용합니다. 0은 직렬 전달을 유지하면서 지연을 제거합니다.
`manual_rate` 은 테스트 이메일을 포함하여 IP, IPv6/64, 변경할 수 없는 계정 및 수신자당 장면
전반에 걸쳐 구성된 허용량을 공유합니다. 간격에는 분, 시간 또는 일이 허용됩니다. 수신자 키는 키가 있는
해시입니다. 수당 차변은 대기 중인 메시지와 함께 자동으로 커밋되고 실패 시 롤백됩니다. `account_rate`
에는 전송 계정당 수동 및 자동 시도가 포함됩니다. 해당 간격에는 초도 허용됩니다. 속도 제한과 해당 간격 값은
모두 양수여야 합니다. 기본값은 2분당 1번의 수동 요청과 분당 계정당 50번의 시도입니다.

`list_mode` 은 `blacklist` 또는 `whitelist` 입니다. 정책은 대기열에 넣기 전과 보내기
직전에 확인됩니다. 국제화된 도메인은 유니코드 및 퓨니코드 철자법에 대해 동일한 일치를 사용합니다. 후행 도메인
점이 무시됩니다.

| 규칙                       | 경기                                                |
|----------------------------|-----------------------------------------------------|
| `person@example.com`       | 완전한 사서함                                       |
| `@example.com`             | 하위 도메인 없이 정확한 공급자 도메인               |
| `.com` 또는 `.example.com` | 기본 도메인 및 하위 도메인을 포함한 전체 DNS 접미사 |

내장된 임시 이메일 목록으로 블랙리스트 규칙을 보완하려면 `use_disposable_blacklist: true`
을 설정하세요. 기본적으로 비활성화되어 있으며 화이트리스트 모드에서는 무시됩니다. 번들 스냅샷은 국가 또는 소유자
제한 없이
[일회용/일회용 이메일 도메인](https://github.com/disposable/disposable-email-domains)
및
[일회용 이메일 도메인/일회용 이메일 도메인](https://github.com/disposable-email-domains/disposable-email-domains)
의 75,627개 도메인을 결합합니다. 나열된 도메인과 해당 하위 도메인은 차단됩니다. 조회는 외부 서비스에
접속하지 않습니다.

목록은 새로 생성된 모든 공급자의 전체 디렉터리가 아닌 릴리스 스냅샷입니다. 사용자 정의 규칙이 이를 보완할 수
있습니다. 빌드는 `scripts/update-disposable-domains.ps1` 에 고정된 개정 및
체크섬에서 무시된 `internal/mail/data/` 을 자동으로 생성합니다. 검증된 로컬 데이터는 오프라인에서
재사용됩니다. 소스 라이선스는 생성된 `licenses/` 디렉터리에 있습니다.

## 공급자 및 엔드포인트

| 공급자                      | 사전 설정 및 자격 증명                                                                | 원격 기능                                   |
|-----------------------------|---------------------------------------------------------------------------------------|---------------------------------------------|
| SMTP                        | 일반 SMTP, 암시적 SSL/TLS 또는 필수 STARTTLS; 사용자 이름/비밀번호 또는 지원됨 OAuth  | 현지 견적 SMTP 수락 응답                    |
| Cloudflare 이메일           | 계정 ID 및 API 토큰 글로벌 REST 엔드포인트                                            | 초기 전달, 거부 또는 대기 결과              |
| Microsoft Graph             | Outlook.com 및 Microsoft 365/Entra; 글로벌, 미국 정부 L4/L5 및 중국 엔드포인트        | 보낸 폴더 상태                              |
| Amazon SES                  | 지역 IPv4, 듀얼 스택 및 사용 가능한 FIPS 엔드포인트 액세스 키, 비밀, 선택적 세션 토큰 | 할당량 및 메시지 통찰력 보내기              |
| 트윌리오 SendGrid           | 글로벌 및 EU 엔드포인트 API 키                                                        | 크레딧 및 이메일 활동 상태                  |
| 구글 Gmail                  | Gmail 및 작업 공간; 위임된 OAuth 자격 증명                                            | 전송된 라벨 상태                            |
| Alibaba Cloud 다이렉트 메일 | 항저우, 싱가포르, 버지니아, 프랑크푸르트; 퍼블릭 및 VPC 엔드포인트 액세스 키와 비밀   | 무료 할당량, 계정 잔액, 상관 없는 배달 통계 |
| 텐센트 클라우드 SES         | 중국 및 국제 API/청구 엔드포인트 액세스 키와 비밀                                     | 계좌잔고 및 수취인 배송현황                 |
| Feishu / Lark 메일          | Feishu 및 Lark 끝점; 위임된 사용자 OAuth 자격 증명                                    | 수신자 배송상태                             |

[SES 엔드포인트 카탈로그](https://docs.aws.amazon.com/general/latest/gr/ses.html)
및
[다이렉트 메일 엔드포인트 카탈로그](https://www.alibabacloud.com/help/en/direct-mail/api-dm-2015-11-23-endpoint)
는 지역별 가용성을 정의합니다. Direct Mail VPC 엔드포인트는 해당 지역 내 연결이 필요합니다. 폐기된
시드니 엔드포인트는 제외됩니다. SMTP 사전 설정에는 Gmail, Outlook.com, Microsoft
365, QQ, NetEase 163/126, Cloudflare, SendGrid, SES, Direct
Mail, Tencent 및 Feishu. 엔드포인트 및 가격 필드는 편집 가능한 상태로 유지됩니다. 사전 설정을
변경하면 엔드포인트와 가격 기본값이 로드됩니다. 공급자를 변경해도 다른 공급자의 저장된 자격 증명은 재사용되지
않습니다.

수동 할당량 및 초과분 한도는 구성된 상태로 유지됩니다. 사전 설정된 통화 변경은 단위를 재해석하는 대신 수동
잔액을 지웁니다.

## 자격 증명 및 권한

정확한 범위, IAM/CAM/RAM 작업, 토큰 설정, 공급자 전제 조건 및 확인된 요청 계약은
[이메일 API 권한](mail-api-permissions.md) 을 참조하세요. Tencent API 계정에는
일반적으로 `tencent_template_id` 으로 구성된 승인된 템플릿이 필요합니다. 사용자 정의
`Simple` 콘텐츠는 기존의 제한된 기능입니다.

SMTP `smtp_security` 은 `plain` , `tls` 또는 `starttls` 입니다.
`smtp_port` 의 기본값은 암시적 TLS의 경우 465이고 그렇지 않은 경우 587입니다. TLS는 인증서와
서버 이름의 유효성을 검사합니다. 선택 시 STARTTLS이 필요합니다. 일반 SMTP을 명시적으로 선택해야
합니다. 사서함 공급자가 요구하는 경우 응용 프로그램 암호를 사용하십시오. OAuth SMTP는 Gmail 및
Microsoft 새로 고침 자격 증명을 지원합니다. 액세스 토큰 전용 구성에는 관리자의 토큰 갱신이 필요합니다.

그래프 위임 계정은 `client_id` , 선택 사항인 `client_secret` 및
`refresh_token` 를 사용합니다. 개인 계정은 테넌트 `common` 를 사용할 수 있습니다.
애플리케이션 액세스는 Entra 테넌트 ID와 클라이언트 자격 증명을 사용합니다. 애플리케이션 액세스를 위한 사용자
ID 또는 이메일 주소로 `mailbox` 를 설정합니다. 위임된 액세스는 `me` 를 사용할 수 있습니다. 전송을
위한 `Mail.Send` 및 전송된 폴더 쿼리에 필요한 `Mail.Read` 권한을 부여합니다. 애플리케이션
권한에는 관리자 동의가 필요합니다.
[그래프 sendMail](https://learn.microsoft.com/en-us/graph/api/user-sendmail)
및
[국가적 클라우드 배포](https://learn.microsoft.com/en-us/graph/deployments)
를 참조하세요.

Gmail에는 위임된 전송 및 메시지 메타데이터 액세스가 필요합니다. Feishu/Lark에는 메시지 전송 및 읽기
권한이 있는 사용자 액세스 토큰이 필요합니다. RenoP는 지원되는 OAuth 토큰을 순차적으로 새로 고치고 보내기
전에 교체된 새로 고침 토큰을 유지합니다. API 관련 필드에는 `api_key` , `api_secret` ,
선택 사항 `session_token` , `account_id` , `region` , `endpoint` 및
선택 사항이 포함됩니다. `billing_endpoint` . 구성된 발신자는 공급자의 승인을 받아야 합니다. 계정
ID와 메일함 ID는 API 키와 교환할 수 없습니다.

## 할당량 및 청구

`quota.limit` 은 로컬 전송 허용량입니다. 음수는 무제한을 의미하고, 0 또는 생략은 자동 검색을
의미하며, 양수 값은 수동 허용량을 선택합니다. 사용 가능한 원격 할당량이 없으면 할당량 제한 없이 자동 모드가
시작됩니다. 실패한 교정은 새로운 크레딧을 부여하는 대신 이전에 알려진 제한을 유지합니다. 수동 할당량 기간은
UTC 달력 시간, 일, 월요일부터 시작하는 주 또는 월입니다. 사용량은 4개 기간 모두 독립적으로 유지됩니다.

일반 할당량이 소진된 후 초과 할당량을 사용하려면 `force_send` 을 활성화합니다.
`overage.limit` 은 무제한 초과분의 경우 음수이고 이를 금지하려면 0입니다. 해당 기간에는 `hour`
, `day` , `week` 또는 `month` 도 허용됩니다. 공급자의 엄격한 제한은 계속 적용됩니다. SES
전송 한도는 기술적인 한도이며 초과분에 대한 비용을 지불하여 우회할 수 없습니다. 할당량 API를 사용할 수 없는
경우 구매한 요금제에 포함된 할당량을 수동으로 입력하세요.

`pricing.tiers` 에는 오름차순 누적 `up_to` 경계가 포함되어 있습니다. 최종 경계만 0이 될 수
있으며 이는 볼륨이 무제한임을 의미합니다. 각 계층은 `batch_size` 메시지에 대해
`amount_micros` 요금을 청구합니다. 개별 메시지 가격에는 배치 크기 1을 사용합니다.
`rounding: proportional` 는 배치 가격을 할당합니다. `batch` 는 첫 번째 메시지가 사용될
때 전체 배치에 요금을 청구합니다. 가격과 잔액은 세 글자 `currency` 의 백만분의 1을 사용합니다.
1000000은 1통화 단위를 의미합니다. 인터페이스에는 일반 통화 금액이 표시됩니다.

사전 설정 날짜는 2026-09-08입니다.
[Cloudflare](https://developers.cloudflare.com/email-service/platform/pricing/)
는 초과 메시지 1000개당 USD 0.35를 사용합니다.
[SES](https://aws.amazon.com/ses/pricing/) 는 발신 메시지 1000개당 USD
0.10를 사용합니다.
[SendGrid의 게시된 계획](https://sendgrid.com/content/dam/sendgrid/global/en/other/sendgrid-pricing/twi121--sendgrid-pricing-pdf-st1.pdf)
은 편집 가능한 Essentials 50K 및 Pro 100K 초과 기본값을 제공합니다. EU로 발송하려면 적격
요금제가 필요합니다.
[다이렉트 메일](https://www.alibabacloud.com/help/en/direct-mail/billing-methods)
은 1000당 USD 0.29를 사용합니다.
[Tencent China](https://cloud.tencent.com/document/product/1288/47930)
는 메시지당 CNY 0.0019를 사용하고
[Tencent International](https://www-sg.tencentcloud.com/document/product/1084/39335)
은 메시지당 USD 0.00028을 사용합니다. 그래프, Gmail 및 Feishu/Lark 사전 설정에는 한계
초과 추정치가 0입니다. 해당 플랜 한도는 계속 적용됩니다. 이러한 추정에는 구독, 세금, 첨부 데이터 및 선택적
공급자 서비스가 제외됩니다. 편집 가능한 모델을 실제 계약과 일치시킵니다.

비어 있는 `balance_micros` 은 알 수 없음을 의미합니다. 0 이하의 알려진 잔액은 전송을 일시
중지하며 다음 예상 초과 요금에 대한 잔액이 부족합니다. 선택 사항 `fetch_balance` 은 지원되는 공급자
잔액을 구성된 통화로 보정합니다. 사용할 수 없는 잔액은 0 잔액을 생성하지 않습니다. 할당량 및 초과분 비용은
보내기 전에 예약됩니다. 잘못된 자격 증명, 잘못된 발신자 구성 및 제출 전에 실패한 연결은 할당량을 소비하지
않습니다. 수신자 거부 및 불확실한 제출을 포함하여 기타 전송 시도는 할당량을 소비합니다. 청구할 수 없는 것으로
알려진 오류는 1회 환불됩니다. 시도율 제한은 여전히 ​​​​계산됩니다. 최신 교정에 공급자의 조정이 이미 포함된
후에는 나중에 배송 확인 시 원격 크레딧이 다시 추가되지 않습니다.

`calibration` 의 기본값은 5분이며 분, 시간 또는 일을 허용합니다. 비어 있거나 0이거나 음수이면 원격
할당량/잔액 요청이 비활성화됩니다. RenoP는 교정 사이에 국부적으로 공제됩니다. 원격 보정을 활성화하면 계정이
처음 보내기 전에 초기 조회가 수행됩니다. 지원되는 공공 잔액이나 할당량 API는 둘 다 노출하지 않는 공급자에
대해 개발되지 않았습니다.

## 큐 및 전달 상태

전송, OAuth 새로 고침, 원격 교정 및 배송 조회는 하나의 직렬 작업자를 공유합니다. 전송 시도 완료 사이의
기본 지연 시간은 5초입니다. 대기열과 해당 계정 카운터는 다시 시작해도 유지됩니다. 데이터베이스 임대는 경쟁
작업자가 동시에 제출하는 것을 방지합니다. 최종 결과가 지속되기 전에 중단된 제출은 `unknown` 이 됩니다.
자동으로 재전송되지 않습니다.

`accepted` 은 공급자가 요청을 수락했음을 의미합니다. `sent` 은 보낸 폴더 또는 메시지 상태 확인이
성공했음을 의미합니다. `delivered` 에는 명시적인 전달 결과가 필요합니다. 대기 중, 일시 중지됨, 확인
중, 실패, 만료, 취소 및 알 수 없는 결과는 별개로 유지됩니다. SES 및 SendGrid 상태 조회에는 해당
공급자 기능 및 권한이 필요합니다. 그래프 및 Gmail 전송 상태가 수신자 배달을 증명하지 않습니다.
Feishu/Lark은 수신자별 `send_status` API를 사용하여 배달, 거부 및 보류 중인 처리를
구분합니다. 다이렉트 메일의 공개 통계 응답에는 메시지 ID가 없습니다. RenoP는 개별 메시지에 대해 폴링하지
않으며 다른 메시지의 결과를 귀속시키는 대신 승인된 제출을 `accepted` 로 유지합니다. Cloudflare은
초기 결과를 직접 반환합니다. 지원되지 않는 메시지별 폴링 엔드포인트는 가정되지 않습니다.

제한된 백오프를 사용하여 제출 후 조회가 실행됩니다. 조회 실패 또는 만료가 반복되면 알 수 없는 결과와 글로벌
로그 항목이 생성됩니다. 공급자 오류 코드는 관리자 로그에 보관됩니다. 공개 작업 상태에는 수신자, 메시지 내용,
자격 증명 및 원시 진단이 생략됩니다.

## 템플릿 및 알림

`template_style` 은 `card` , `compact` 또는 `notice` 을 선택합니다. 템플릿은
서비스의 중립 표면, 둥근 카드, 알약 버튼 및 밝은/어두운 팔레트를 사용합니다. 메일은 수신자의 저장된 계정
언어를 따릅니다. 기본 설정이 없는 신규 등록 및 수신자는 시작 페이지의 `Accept-Language` 를
사용하고 `en-US` 로 돌아갑니다. 프런트엔드의 10개 언어가 지원됩니다. 메시지가 대기열에 추가되면 언어가
캡처됩니다. 이전 전역 `locale` 설정은 무시되고 더 이상 설정에 표시되지 않습니다. 모든 스타일에는 일치하는
일반 텍스트, 이스케이프된 대체 항목, 구성된 인스턴스로 제한된 HTTPS 작업 링크가 포함됩니다.

```text
registration_verify, registration_success, password_reset, password_changed,
email_verify, email_changed, account_banned, account_unbanned,
collaboration_invitation, super_team_invitation, unusual_login,
security_changed, account_retired, test
```

비밀번호 및 Passkey 변경, 권한 업데이트, 금지/금지 해제, 사용자 할당량 재정의, 검토 이벤트, 초대 및
받은 편지함 알림은 지속형 이벤트를 사용합니다. 알림은 중복 제거되며 이메일이 처음 활성화되면 이전 감사 기록을
재생하지 않습니다. 새 네트워크 로그인 알림은 이전 로그인의 IPv4/24 또는 IPv6/56 네트워크를
비교합니다. 이는 지리적 위치가 아닌 네트워크 변경 신호입니다. 계정 종속 메시지는 보내기 전에 실제 계정과 현재
보안 이메일을 다시 확인하세요. 만료되면 해당 계정의 대기 중인 메시지가 제거됩니다.

## 관리 API

```http
GET /api/settings/mail
PUT /api/settings/mail
GET /api/settings/mail/presets
POST /api/settings/mail/test
GET /api/settings/mail/accounts/:id
GET /api/settings/mail/jobs?limit=20&offset=0&status=failed
GET /api/settings/mail/templates/:scene?style=card
GET /api/auth/mail/:id
```

설정 엔드포인트에는 관리자 권한이 필요합니다. JSON은 메일 구성을 대체합니다. 요청 본문은 1 MiB로
제한됩니다. GET 및 성공적인 PUT은 자격 증명 값을 생략하고 `secrets_configured` 을 반환하여
계정 ID를 구성된 자격 증명 필드 이름에 매핑합니다. 동일한 공급자의 경우 빈 자격 증명 문자열은 저장된 값을
유지합니다. 저장된 자격 증명을 명시적으로 지우려면
`clear_secrets: {"primary":["password"]}` 을 사용하세요. 7개의 쓰기 전용 필드는
`password` , `api_key` , `api_secret` , `session_token` ,
`client_secret` , `access_token` 및 `refresh_token` . 내구성 있는 암호화
키는 이 API를 통해 승인되거나 반환되지 않습니다.

테스트 엔드포인트는 저장된 설정을 사용하고 다음 JSON을 허용합니다.

```json
{"account_id": "primary", "to": "receiver@example.com"}
```

대기열에 성공적으로 추가되면 전달을 설정하지 않는 HTTP 202가 반환됩니다.

```json
{"id": "opaque-job-id", "status": "queued", "ticket": "private-status-capability"}
```

반환된 `X-Renop-Mail-Ticket` 헤더로 인증 상태 엔드포인트를 폴링하거나 소유 계정의 인증된 세션을
사용하세요. 티켓을 비공개로 유지하고 URL을 차단하세요. 소유권이 잘못되었거나 티켓이 404를 반환합니다. 사용할
수 없는 저장소는 503을 반환합니다. 계정 상태에는 기간 사용량, 시도 횟수, 예상 할당량, 잔액, 예상 초과
비용 및 최신 보정 결과가 포함됩니다. 작업은 선택적 정확한 `status` 필터를 사용하여 `limit` 1–50
및 `offset` 0–10000을 지원합니다. 템플릿 미리보기는 제목, HTML 및 텍스트를 반환합니다.

SMTP의 경우 저장된 자격 증명은 호스트와 사용자 이름이 변경되지 않은 동안에만 보존됩니다.

## 저장용량 및 한도

계정당 최대 64개의 계정, 1000개의 수신자 목록 항목 및 20개의 가격 책정 계층이 허용됩니다. 간격은
1년으로 제한됩니다. 할당량 및 계층 볼륨은 10억 개의 메시지로 제한됩니다. 렌더링된 텍스트와 HTML 및 각
공급자 응답은 128 KiB로 제한됩니다. 각 작업에는 수신자가 한 명 있으며 수명은 최대 24시간입니다.
대기열에서는 2048개의 활성 작업과 최대 12048개의 레코드를 허용합니다. 유지 관리는 완료된 기록을 8000개
행으로 자르고 7일보다 오래된 기록을 제거합니다. 사용되지 않은 IP 카운터는 만료되고, 제거된 전송 계정 상태는
24시간 후에 정리됩니다.

대기열 페이로드 및 순환 자격 증명은 개인 `renop-settings.db` 설정 데이터베이스에 저장된 영구
`mail.encryption_key` 을 사용하여 암호화됩니다. 이 키를 데이터베이스와 함께 백업하세요. 이를
분실하거나 교체하면 보류 중인 메시지 및 계정 상태의 암호가 해독되지 않습니다. 작업자가 완료한 작업은
HTML/텍스트 콘텐츠를 삭제합니다. 중단된 제출은 기록이 정리될 때까지 암호화된 페이로드를 유지합니다. 로그 및
상태 API는 메시지 본문이나 수신자 주소를 노출하지 않습니다.

초기 전달 결과 없이 성공적으로 제출된 후 RenoP는 `accepted` 을 기록하고 지원되는 메시지별 조회 없이
커넥터에 대한 상태 폴링을 중지합니다. 여기에는 Cloudflare 및 Alibaba Direct Mail이
포함됩니다. 수락이 전달을 증명하는 것은 아닙니다. 기존 `queued_provider` 레코드는
`accepted` 로 표시되며 재시도되지 않습니다.
