---
title: 이메일 API 권한
order: 7
category: 구성
description: 공급자 승인, 검증된 API 계약 및 이메일 통합 요구 사항
---

# 이메일 API 권한

이 가이드에서는 [Email Delivery](mail.md) 의 8개 API 공급자와 SMTP OAuth를
다룹니다. 엔드포인트 및 권한 이름은 2026년 9월 8일에 링크된 공식 참조 자료와 비교하여 확인되었습니다.
RenoP는 HTTP 요청을 직접 수행합니다. 공급자 SDK를 설치할 필요가 없습니다.

## 권한 매트릭스

구성된 ID에 전송 권한을 부여합니다. 사용하는 기능에 대한 쿼리 권한을 추가하세요. 성공적인 제출이 전달을
설정하지는 않습니다. 사서함 상태에 대한 읽기 권한은 자격 증명 보유자에게 사서함 콘텐츠를 노출할 수 있습니다.

| 공급자                 | 보내는 중                                    | 상태                                             | 할당량 / 잔액                                                                    |
|------------------------|----------------------------------------------|--------------------------------------------------|----------------------------------------------------------------------------------|
| Cloudflare             | 계정 범위 이메일 전송: 편집                  | 초기 대응                                        | RenoP에서 지원되는 조회가 없습니다                                               |
| Microsoft Graph        | `Mail.Send`                                  | 확장 속성 쿼리의 경우 `Mail.Read`                | 지원되는 조회가 없습니다                                                         |
| Amazon SES v2          | `ses:SendEmail`                              | `ses:GetMessageInsights`                         | `ses:GetAccount`; 잔액 조회 없음                                                 |
| SendGrid               | `mail.send`                                  | `messages.read` 및 이메일 활동 기록 추가 기능    | `user.credits.read`; 현금 잔액 조회 없음                                         |
| Gmail                  | `https://www.googleapis.com/auth/gmail.send` | `https://www.googleapis.com/auth/gmail.metadata` | 송금액 및 잔액조회 없음                                                          |
| 알리바바 다이렉트 메일 | `dm:SingleSendMail`                          | —                                                | `dm:DescAccountSummary`; 선택 사항 `bss:DescribeAcccount`                        |
| 텐센트 SES             | `ses:SendEmail`                              | `ses:GetSendEmailStatus`                         | 선택 사항 `finance:DescribeAccountBalance`; 지원되는 전송 허용량 조회가 없습니다 |
| Feishu / Lark          | `mail:user_mailbox.message:send`             | `mail:user_mailbox.message:readonly`             | 지원되는 조회가 없습니다                                                         |

OAuth 계정에는 초기 사용자 인증이 필요하며 자동 갱신의 경우 새로 고침 토큰이 필요합니다. RenoP 저장된
자격 증명을 새로 고칩니다. 이메일 설정은 대화형 OAuth 콜백을 제공하지 않습니다. 등록된 애플리케이션의 인증
코드 흐름과 정확한 등록된 리디렉션 URI를 사용한 다음 결과 새로 고침 토큰을 비공개로 저장하세요.

## Cloudflare 이메일

계정에 대해 이메일 전송을 활성화하고 필요한 DNS 레코드를 사용하여 발신자 도메인을 온보딩합니다. 해당 계정으로
제한된 **이메일 전송: 편집**을 사용하여 토큰을 생성하세요. `api_key` 으로 입력하고 소유
`account_id` 을 입력합니다. 이메일 라우팅 권한만으로는 아웃바운드 전송을 허용하지 않습니다.
도메인/DNS 설정 권한은 런타임 전송 권한과 별개입니다.

RenoP는 `https://api.cloudflare.com/client/v4` 아래에서
`POST /accounts/{account_id}/email/sending/send` 을 호출합니다. 구조화된
주소와 텍스트/HTML을 제출하고 `message_id` , `delivered` ,
`permanent_bounces` , `queued` 및 `suppressed_recipients` 을 읽습니다.
초기 전달 결과 없이 성공적으로 제출된 후 RenoP는 `accepted` 을 기록하고 지원되는 메시지별 조회 없이
커넥터에 대한 상태 폴링을 중지합니다. 여기에는 Cloudflare 및 Alibaba Direct Mail이
포함됩니다. 수락이 전달을 증명하는 것은 아닙니다. 기존 `queued_provider` 레코드는
`accepted` 로 표시되며 재시도되지 않습니다.
[설정 및 토큰 권한](https://developers.cloudflare.com/email-service/get-started/send-emails/)
및
[전송 스키마](https://developers.cloudflare.com/api/resources/email_sending/methods/send/)
를 참조하세요.

## Microsoft Graph

메일함의 클라우드에 Entra 애플리케이션을 등록합니다. 개인 Outlook.com 계정은 위임된 인증을
사용합니다. Microsoft 365 조직은 위임된 권한 또는 응용 프로그램 권한을 사용할 수 있습니다. 위임된
액세스의 경우 `Mail.Send Mail.Read offline_access` 을 승인하고 `client_id`
, 해당 `client_secret` 및 `refresh_token` 을 저장한 후 `mailbox: me` 를
사용합니다. 테넌트 `common` 는 호환되는 글로벌 애플리케이션 등록을 위해 작동합니다. 조직 정책에 따라
관리자 승인이 필요할 수 있습니다.

애플리케이션 액세스를 위해 관리자 동의를 받아 애플리케이션 `Mail.Send` 및 `Mail.Read` 을
부여합니다. 실제 테넌트 ID, 클라이언트 ID, 클라이언트 비밀번호 및 대상 `mailbox` 사용자 ID 또는
주소를 설정합니다. RenoP는 선택한 그래프 리소스의 `/.default` 범위를 사용하여
`client_credentials` 을 요청합니다. 애플리케이션 토큰은 `/me` 를 사용할 수 없습니다.
Exchange에서 지원하는 애플리케이션 액세스 제어를 통해 애플리케이션의 사서함 액세스를 제한합니다.

| 클라우드                                 | API 기반                                       | 토큰 권한                           |
|------------------------------------------|------------------------------------------------|-------------------------------------|
| 글로벌 / Outlook.com / Microsoft 365 GCC | `https://graph.microsoft.com/v1.0`             | `https://login.microsoftonline.com` |
| 미국 정부 L4 / GCC 높음                  | `https://graph.microsoft.us/v1.0`              | `https://login.microsoftonline.us`  |
| 미국 정부 L5/국방부                      | `https://dod-graph.microsoft.us/v1.0`          | `https://login.microsoftonline.us`  |
| 중국 / 21Vianet                          | `https://microsoftgraph.chinacloudapi.cn/v1.0` | `https://login.chinacloudapi.cn`    |

전송에는 구성된 `from` 주소 및 저장된 보낸 편지함 사본과 함께 `POST /me/sendMail` 또는
`POST /users/{mailbox}/sendMail` 을 사용합니다. 상태 쿼리는 RenoP의 확장 추적
속성을 기준으로 보낸 항목을 필터링합니다. `Mail.ReadBasic` 에서는 이러한 속성을 다루지 않습니다.
다른 사서함에서 위임된 보내기의 경우 `Mail.Send.Shared` , 적절한 공유 읽기 권한 및 다른 사람
이름으로 보내기/대신 보내기 권한 교환을 얻습니다. 해당 사서함에 직접 액세스하려면 전체 액세스도 필요합니다.
HTTP 202는 승인됨을 의미합니다. 저장된 메시지를 찾는다는 것은 `sent` 를 의미합니다.
[sendMail](https://learn.microsoft.com/en-us/graph/api/user-sendmail)
,
[확장 속성 권한](https://learn.microsoft.com/en-us/graph/api/singlevaluelegacyextendedproperty-get?view=graph-rest-1.0)
,
[공유 전송](https://learn.microsoft.com/en-us/graph/outlook-send-mail-from-other-user)
및
[클라우드 엔드포인트](https://learn.microsoft.com/en-us/graph/deployments)
를 참조하세요.

## Amazon SES

SES 샌드박스 외부로 보낼 때 선택한 지역에서 보낸 사람 신원을 확인하고 프로덕션 액세스 권한을 얻습니다. IAM
액세스 키와 비밀을 구성합니다. 임시 자격 증명도 만료되기 전에 세션 토큰과 관리자 갱신이 필요합니다. SES
SMTP 자격 증명은 SES API 자격 증명이 아닙니다.

허용된 ID 리소스에 `ses:SendEmail` 을 부여합니다. `ses:GetAccount` 및
`ses:GetMessageInsights` 에 리소스 `*` 을 부여합니다. 이러한 조회는 ID 수준 리소스
제한을 지원하지 않기 때문입니다. 메시지 통찰력을 얻으려면 해당 Virtual Deliverability
Manager 기능이 필요합니다. 요금은 일반 발송과 별개입니다. RenoP는 `ses` 서비스와 구성된 리전이
포함된 AWS SigV4를 사용하여 요청에 서명합니다.

`POST /v2/email/outbound-emails` 은 `MessageId` 을 반환합니다.
`GET /v2/email/account` 는 `SendingEnabled` 및 24시간 연속 전송 할당량을
제공합니다. `GET /v2/email/insights/{message_id}/` 는 수신자 이벤트를 제공합니다.
SES 하드 전송 제한은 강제 전송 모드에서 구속력을 유지합니다.
[IAM 작업](https://docs.aws.amazon.com/service-authorization/latest/reference/list_sesv2.html)
,
[계정 조회](https://docs.aws.amazon.com/ses/latest/APIReference-V2/API_GetAccount.html)
,
[메시지 통찰력](https://docs.aws.amazon.com/ses/latest/APIReference-V2/API_GetMessageInsights.html)
및
[리전 엔드포인트](https://docs.aws.amazon.com/general/latest/gr/ses.html)
를 참조하세요.

## 트윌리오 SendGrid

발신자/도메인을 인증하고 필요에 따라 `mail.send` , `messages.read` 및
`user.credits.read` 를 사용하여 제한된 API 키를 생성합니다. 이메일 활동 API에 액세스하려면
추가 기록 제품이 필요합니다. 송신 전용 키 또는 계획은 폴링에 충분하지 않습니다. EU로 전송하려면 적격 Pro
이상의 요금제, EU 하위 사용자 및 EU IP가 필요합니다. 해당 하위 사용자의 키를 EU 사전 설정과 함께
사용하십시오.

RenoP는 선택한 `/v3` 베이스 아래에서 `POST /mail/send` , `GET /messages` 및
`GET /user/credits` 를 호출합니다. 제출물의 `X-Message-Id` 는 수신자 활동 ID의
접두사입니다. 상태 매칭은 정확한 수신자를 확인하기도 합니다. 쿼리에서는 큰따옴표로 묶인 값을 사용합니다 (예:
`msg_id LIKE "submission-id%"` ). 크레딧은 인출 가능한 계정 잔액이 아닌 메시지
허용량입니다.
[API 키 범위](https://www.twilio.com/docs/sendgrid/api-reference/api-key-permissions)
,
[활동 액세스](https://www.twilio.com/docs/sendgrid/api-reference/email-activity/filter-all-messages)
,
[쿼리 구문](https://www.twilio.com/docs/sendgrid/for-developers/sending-email/getting-started-email-activity-api)
,
[크레딧](https://www.twilio.com/docs/sendgrid/api-reference/users-api/retrieve-your-credit-balance)
및
[지역별 전송](https://www.twilio.com/docs/sendgrid/api-reference/mail-send/mail-send)
.

## 구글 Gmail

OAuth 클라이언트의 Google Cloud 프로젝트에서 Gmail API를 활성화하고 동의 화면을 구성합니다.
`https://www.googleapis.com/auth/gmail.send` 및
`https://www.googleapis.com/auth/gmail.metadata` 을 사용하여 사서함
사용자에게 권한을 부여합니다. 요청 `access_type=offline` ; Google이 초기 새로 고침 토큰을
발급하지 않는 경우 갱신 동의를 얻습니다. 테스트 중인 외부 애플리케이션은 7일 후에 만료되는 새로 고침 토큰을
받을 수 있습니다. 게시 및 제한된 범위의 검증 요구 사항은 애플리케이션에 따라 다릅니다.

클라이언트 ID, 클라이언트 비밀번호 및 새로 고침 토큰을 저장합니다. RenoP는
`https://oauth2.googleapis.com/token` 에서 교환합니다. 구성된 보낸 사람은 인증된
사서함이거나 승인된 다른 이름으로 보내기 별칭이어야 합니다. 서비스 계정 JSON 키 및 도메인 전체 위임 JWT
생성은 이 이메일 커넥터로 구현되지 않습니다.

`https://gmail.googleapis.com/gmail/v1` 아래의
`POST /users/me/messages/send` 은 base64url MIME을 허용하고 메시지 ID를
반환합니다. RenoP는 `format=minimal` 을 사용하여
`GET /users/me/messages/{message_id}` 를 쿼리하고 `SENT` 라벨을 확인합니다.
이는 배송이 아닌 `sent` 를 확인하는 것입니다. Gmail API 요청 할당량은 메일함 전송 한도와 다릅니다.
[전송 범위](https://developers.google.com/workspace/gmail/api/reference/rest/v1/users.messages/send)
,
[메타데이터 액세스](https://developers.google.com/workspace/gmail/api/reference/rest/v1/users.messages/get)
및
[OAuth 설정](https://developers.google.com/identity/protocols/oauth2/web-server)
을 참조하세요.

## 알리바바 클라우드 다이렉트 메일

다이렉트 메일을 활성화하고, 도메인을 확인하고, 선택한 지역에서 보낸 사람 주소를 구성하세요.
`dm:SingleSendMail` , `dm:DescAccountSummary` 과 함께 RAM 액세스 키/비밀을
사용합니다. 이러한 작업은 리소스 `*` 를 사용합니다. 선택적 저울 교정의 경우
**`bss:DescribeAcccount`**을 부여합니다. 세 개의 연속 `c` 문자가 공식 허가 철자입니다.
청구 작업 이름은 `QueryAccountBalance` , 버전 `2017-12-14` 으로 유지됩니다.
`dm:` 권한이 아닙니다.

RenoP는 다이렉트 메일 버전 `2015-11-23` 과 함께 서명된 RPC POST 요청을 사용합니다.
`SingleSendMail` 은 `EnvId` 를 반환합니다. `DescAccountSummary` 은 무료수당
및 계정현황을 노출합니다. 초기 전달 결과 없이 성공적으로 제출된 후 RenoP는 `accepted` 를 기록하고
지원되는 메시지별 조회 없이 커넥터에 대한 상태 폴링을 중지합니다. 여기에는 Cloudflare 및 Alibaba
Direct Mail이 포함됩니다. 수락이 전달을 증명하는 것은 아닙니다. 기존 `queued_provider`
레코드는 `accepted` 으로 표시되며 재시도되지 않습니다. 발신자 별칭은 최대 15자까지 사용하세요. 전송
지역과 관계없이 계정의 상업 지역에 대한 청구 끝점을 선택합니다. 가격 통화를 반환된 통화와 일치시킵니다.

[전송 및 한도](https://www.alibabacloud.com/help/en/direct-mail/api-dm-2015-11-23-singlesendmail)
,
[할당량 권한](https://www.alibabacloud.com/help/en/direct-mail/api-dm-2015-11-23-descaccountsummary)
,
[통계](https://www.alibabacloud.com/help/en/direct-mail/api-dm-2015-11-23-senderstatisticsdetailbyparam)
,
[잔액 승인](https://www.alibabacloud.com/help/en/user-center/developer-reference/api-bssopenapi-2017-12-14-queryaccountbalance)
및
[엔드포인트](https://www.alibabacloud.com/help/en/direct-mail/api-dm-2015-11-23-endpoint)
.

## 텐센트 클라우드 SES

전송 도메인/주소를 확인하고 CAM 작업 `ses:SendEmail` 및
`ses:GetSendEmailStatus` 을 부여합니다. 두 작업 모두 문서화된 CAM 정책의 리소스 `*` 를
사용합니다. 선택적 계정 잔액 액세스는 `finance:DescribeAccountBalance` 을 사용하지만
서명된 API 서비스는 `billing` 입니다. 해당하는 경우 SecretId를 `api_key` 로,
SecretKey를 `api_secret` 로, 임시 토큰을 `session_token` 로 입력하세요.

일반 계정은 승인된 공급자 템플릿을 사용해야 합니다. `tencent_template_id` 을 양수 ID로
설정합니다. 다음 대체 텍스트로 HTML 템플릿을 생성하고 제공업체 승인을 위해 제출한 후 해당 ID를 사용하세요.

```html
<div style="padding:24px;background:#f3f5f8;font-family:Arial,sans-serif">
  <div style="max-width:600px;margin:auto;padding:24px;background:white;border:1px solid #dfe5ef;border-radius:20px">
    <p style="color:#3158c9;font-weight:bold">RenoP</p>
    <h1>{{subject}}</h1>
    <div style="white-space:pre-wrap;overflow-wrap:anywhere">{{text}}</div>
  </div>
</div>
```

RenoP는 대체하기 전에 HTML 문자를 이스케이프하여 제목과 완전한 일반 텍스트 알림을 제공합니다. 변수는
텍스트 콘텐츠에 나타나야 하며 속성이나 스크립트에는 나타나지 않아야 합니다. 전체 `TemplateData`
JSON은 800UTF-8바이트로 제한됩니다. 더 큰 알림은 제출 전에 실패하며 잘리지 않습니다. 공급자 승인이
필요하며 이 예에서는 보장되지 않습니다. 템플릿 모드에서는 승인된 공급자 HTML이 스타일을 제어합니다. 0 ID는
명시적인 사용자 정의 콘텐츠 승인이 있는 과거 계정에 대해 `Simple` 을 유지합니다. 일반 계정에 대해서는
해당 권한을 활성화하지 않습니다.

`SendEmail` 및 `GetSendEmailStatus` 은 버전 `2020-10-02` 및 서비스 `ses`
을 통한 TC3 서명을 사용합니다. 상태는 메시지 ID 및 수신자와 일치합니다. 공급자 수락, 전달, 거부 및 임시
연기는 여전히 뚜렷하게 구분됩니다. `DescribeAccountBalance` 는 버전 `2018-07-09` 을
사용합니다. RenoP는 사용 가능한 잔액을 센트에서 통화 백만분의 1로 변환합니다. 중국 및 국제 엔드포인트는
각자의 계정 시스템과 통화를 사용합니다.
[이메일 보내기](https://intl.cloud.tencent.com/document/product/1084/39408)
,
[템플릿 및 상태 필드](https://intl.cloud.tencent.com/document/product/1084/39418)
,
[SES CAM 작업](https://intl.cloud.tencent.com/document/product/598/57150)
, [결제 권한](https://cloud.tencent.com/document/product/555/61542)
및 [잔액]을 참조하세요.
API](https://cloud.tencent.com/document/api/555/20253).

## Feishu 및 Lark 메일

활성 메일 사서함이 있는 조직을 위한 사용자 정의 응용 프로그램을 만들고 게시합니다.
`mail:user_mailbox.message:send` ,
`mail:user_mailbox.message:readonly` 및 `offline_access` 를 부여합니다.
보내는 사용자가 애플리케이션을 사용할 수 있도록 하고, 애플리케이션의 보안 설정이 해당 스위치를 노출하는 경우 토큰
새로 고침을 활성화하고, 사용자의 동의를 얻습니다. **사용자** 액세스/새로 고침 토큰을 사용하세요. 테넌트
토큰은 여기서 사용되는 전송 및 배달 상태 작업을 승인하지 않습니다.

앱 ID, 앱 비밀, 새로 고침 토큰, 사서함 주소 또는 `me` 을 구성합니다. Feishu 및 Lark에는
별도의 앱 등록, 자격 증명 및 API 기반이 있습니다:
`https://open.feishu.cn/open-apis` 및
`https://open.larksuite.com/open-apis` . RenoP는 현재 호환되는
`POST /authen/v2/oauth/token` 인터페이스를 통해 새로 고치고 전송하기 전에 회전된 각 새로
고침 토큰을 유지합니다.

`POST /mail/v1/user_mailboxes/{mailbox}/messages/send` 은 패딩된
base64url MIME을 허용하고 `data.message_id` 을 반환합니다.
`GET /mail/v1/user_mailboxes/{mailbox}/messages/{message_id}/send_status`
는 수신자 세부 정보를 반환합니다. 4는 배달되었음을 의미합니다. 3과 6은 실패를 의미합니다. 0, 1, 2,
5는 계속해서 폴링합니다. 수신자 배달 결과만 배달 상태를 설정합니다.
[전송 중](https://open.feishu.cn/document/server-docs/mail-v1/user_mailbox-message/send)
,
[배송 상태](https://open.feishu.cn/document/uAjLw4CM/ukTMukTMukTM/reference/mail-v1/user_mailbox-message/send_status)
,
[Lark 배송 상태](https://open.larksuite.com/document/uAjLw4CM/ukTMukTMukTM/reference/mail-v1/user_mailbox-message/send_status)
및 [토큰]을 참조하세요.
갱신](https://open.feishu.cn/document/authentication-management/access-token/refresh-user-access-token).

## SMTP OAuth

Gmail SMTP의 경우 `https://mail.google.com/` 에 동의합니다. Gmail API의 전송
전용 범위가 SMTP에 충분하지 않습니다. Outlook.com/Microsoft 365 SMTP의 경우
`https://outlook.office.com/SMTP.Send` 및 `offline_access` 에
동의합니다. SMTP Microsoft 365 조직/사서함 정책에서 요구하는 경우에도 AUTH를 활성화해야 합니다.
SMTP 사용자 이름을 사서함 주소로 설정하고 해당 클라이언트 및 새로 고침 자격 증명을 구성합니다.

RenoP의 자동 SMTP 새로 고침은 위임된 자격 증명을 사용합니다. `SMTP.SendAsApp` 을 사용하여
SMTP 응용 프로그램 토큰을 획득하지 않습니다. 외부 관리형 액세스 토큰을 구성할 수 있지만 갱신 책임은 여전히
​​관리자에게 있습니다.
[Google SASL OAuth](https://developers.google.com/workspace/gmail/imap/xoauth2-protocol)
및
[Microsoft SMTP OAuth](https://learn.microsoft.com/en-us/exchange/client-developer/legacy-protocols/how-to-authenticate-an-imap-pop-smtp-application-by-using-oauth)
을 참조하세요.

## 검증 및 운영

계정을 저장하고, 관리자 인터페이스에서 테스트 메시지를 보내고, 최종 작업 상태와 보정 결과를 검사합니다. 귀하가
관리하는 사서함에서 영수증을 확인하십시오. 202 대기열 추가 응답은 대기열 수락만 테스트합니다. 누락된 상태
권한은 전송이 승인된 후 `unknown` 을 생성할 수 있습니다. 단순히 상태 쿼리가 실패했다는 이유만으로 다시
보내지 마십시오. 글로벌 로그에서 제공자 코드를 확인하고 누락된 기능만 부여하십시오.

공식 문서 검토 및 로컬 HTTP 계약 테스트는 자격 증명, 구독, 보낸 사람 도메인 또는 지역 계정이 작동하는지
입증하지 않습니다. 이 검토에서는 실시간 공급자 자격 증명을 사용하지 않았습니다. 실제 공급자 전송, 할당량, 잔액
및 배달 확인은 배포 자체 계정으로 완료되어야 합니다. 알 수 없는 제한은 [이메일 전달](mail.md) 에
설명된 동작을 사용합니다. 교정이 실패해도 알려진 한계는 유지됩니다.
