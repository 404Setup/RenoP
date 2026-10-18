---
title: 타사 로그인
order: 7
category: 보안
description: Microsoft, Google, GitLab, Cloudflare, Stack Exchange 및 사용자 지정 OAuth 공급자 구성
---

# 타사 로그인

## 공급자 구성

관리자 설정에서 **타사 로그인**을 열어 GitHub 및 기타 공급자를 구성하세요. GitHub는 고정 ID
`github` 를 가진 내장 항목입니다. 거기에서 활성화하거나 비활성화하십시오. 문자로 시작하고 문자, 숫자,
밑줄 또는 하이픈을 사용하여 최대 32자의 고유한 소문자 ID로 최대 12개의 다른 클라이언트를 추가할 수
있습니다. 저장된 ID는 기존 바인딩을 식별하며 편집할 수 없습니다. 각 계정은 하나의 GitHub 바인딩과 최대
12개의 다른 공급자 바인딩을 지원합니다.

GitHub는 호환성을 위해 `server.github_oauth` 과 콜백
`/api/auth/github/callback` 을 유지합니다. 기존 설정 및 바인딩은 통합 인터페이스에 자동으로
표시됩니다. 클라이언트 ID는 128바이트로 제한되고 비밀은 512바이트로 제한됩니다. 빈 비밀은 동일한 클라이언트
ID에 대해서만 유지됩니다. GitHub 사용자 및 조직 인증, 이메일 확인, 수동 아바타 동기화는 계속 사용할 수
있습니다.

아래의 나머지 공급자 구성 및 프로토콜 세부 정보는 추가 OAuth 클라이언트에 대해 설명합니다. GitHub은
기존 인증 흐름 및 호환성 콜백을 유지합니다.

공급자에 웹 애플리케이션을 등록하고 정확한 콜백
`https://renop.example/api/auth/oauth/<provider-id>/callback` 을
허용합니다. OAuth 엔드포인트 및 콜백에는 개발에 사용되는 HTTP 루프백 주소를 제외하고 HTTPS가
필요합니다. 새로운 인증은 저장된 설정을 즉시 사용합니다. 변경 사항으로 인해 이미 진행 중인 승인이 무효화됩니다.

| 프리셋          | 애플리케이션 설정 및 옵션                                                                                                                                                                                                                                                                                                                                                                  | 이메일 처리                                                                                                                                |
|-----------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|--------------------------------------------------------------------------------------------------------------------------------------------|
| `microsoft`     | [Microsoft ID 플랫폼](https://learn.microsoft.com/en-us/entra/identity-platform/v2-protocols-oidc); `tenant`은 `common`, `organizations`, `consumers` 또는 Entra 테넌트 UUID입니다. 애플리케이션이 지원하는 계정 유형을 일치시키세요. 기본 범위: `openid profile email`.                                                                                                                   | [UserInfo](https://learn.microsoft.com/en-us/entra/identity-platform/userinfo)는 이메일 확인을 주장하지 않습니다. RenoP 코드가 필요합니다. |
| `google`        | [구글 오픈ID 커넥트](https://developers.google.com/identity/openid-connect/openid-connect); 기본 범위: `openid profile email`.                                                                                                                                                                                                                                                             | `email_verified`이 부울 `true`인 경우 확인된 주소만 허용합니다.                                                                            |
| `gitlab`        | [GitLab OpenID 연결](https://docs.gitlab.com/integration/openid_connect_provider/); `base_url`의 기본값은 `https://gitlab.com`이며 자체 호스팅 인스턴스를 선택할 수 있습니다. 기본 범위: `openid profile email`.                                                                                                                                                                           | 확인된 연락처 이메일이 반환되지 않으면 코드가 필요합니다.                                                                                  |
| `cloudflare`    | [OAuth 클라이언트 생성](https://developers.cloudflare.com/fundamentals/oauth/create-an-oauth-client/) 및 [통합](https://developers.cloudflare.com/fundamentals/oauth/integrate-with-cloudflare/). `/oauth2/userinfo` 엔드포인트는 안정적인 주제(`sub`)를 제공합니다. 개인 클라이언트는 Cloudflare 계정의 구성원으로 제한됩니다. 공개 클라이언트에는 Cloudflare의 도메인 확인이 필요합니다. | `user-details.read`이 승인된 경우 확인된 이메일을 자동으로 검색합니다. 그렇지 않으면 RenoP 코드가 필요합니다.                              |
| `stackexchange` | [Stack Apps 애플리케이션](https://stackapps.com/help/api-authentication)을 등록하고 클라이언트 자격 증명 및 API 키를 설정한 다음 `site`(기본값 `stackoverflow`)을 선택합니다. RenoP는 PKCE을 사용하여 [인증 코드 흐름](https://api.stackexchange.com/docs/authentication)을 따르고 `account_id` 네트워크를 사용합니다.                                                                     | 연락처 이메일이 제공되지 않습니다. RenoP 코드가 필요합니다.                                                                                |
| `custom`        | 인증, 토큰, 사용자 정보 URL과 JSON 필드 경로를 구성합니다. OpenID Connect에 대한 발급자 및 JWKS 설정을 추가합니다.                                                                                                                                                                                                                                                                         | 매핑된 이메일은 매핑된 부울 `true` 확인 필드로만 신뢰됩니다. 그렇지 않으면 코드가 필요합니다.                                              |

Microsoft는 테넌트 및 애플리케이션 등록에 따라 개인 계정과 Entra ID 계정을 지원합니다.
Cloudflare 및 Stack Exchange에는 조작된 이메일 매핑이 필요하지 않습니다. 사용자가 등록해야
하는 경우 먼저 [이메일 전달](../configuration/mail.md) 을 활성화하세요.

## 공급자 설정 가이드

### GitHub

GitHub **설정** -> **개발자 설정** -> **OAuth 앱**으로 이동하여 **새 OAuth 앱**을
선택합니다 (또는 조직에서 개발자 설정을 엽니다).

애플리케이션 매개변수를 설정합니다.

- **애플리케이션 이름**: 앱의 표시 이름입니다 (예: `RenoP`).
- **홈페이지 URL**: RenoP 인스턴스의 루트 URL (예: `https://renop.example`)입니다.
- **인증 콜백 URL**: 전용 GitHub 콜백 URL `https://renop.example/api/auth/github/callback`입니다.
  GitHub는 동적 공급자 하위 경로가 아닌 이 고정 경로를 사용합니다.

애플리케이션을 등록하고 **클라이언트 비밀번호**를 생성한 다음 **클라이언트 ID**와 **클라이언트
비밀번호**를 모두 기록합니다. **타사 로그인** 아래의 RenoP 관리자 설정에서 기본 제공 **GitHub**
항목을 열고 자격 증명을 제공하고 공급자를 활성화합니다.

### 마이크로소프트 엔트라 아이디

Microsoft Entra 관리 센터 또는 Azure Portal에 로그인합니다. **ID** ->
**애플리케이션** -> **앱 등록**으로 이동하여 **새 등록**을 클릭합니다.

등록을 구성합니다.

- **이름**: 애플리케이션 이름 (예: `RenoP`).
- **지원되는 계정 유형**:
    - 개인 Microsoft 계정 및 조직 디렉터리의 경우: "모든 조직 디렉터리의 계정"을 선택하세요.
      및 개인 Microsoft 계정"을 선택하고 RenoP에 `tenant: common`을 설정합니다.
    - 조직 전체의 직장 및 학교 계정: "모든 조직 디렉터리의 계정"을 선택하고 설정합니다.
      RenoP의 `tenant: organizations`.
    - 개인 계정만 해당: "개인 Microsoft 계정만"을 선택하고 RenoP에서 `tenant: consumers`을 설정합니다.
    - 단일 테넌트의 경우: "이 조직 디렉터리에만 있는 계정"을 선택하고 `tenant`를
      디렉터리 (테넌트) ID GUID입니다.
- **리디렉션 URI**: 플랫폼 "웹"을 선택하고 `https://renop.example/api/auth/oauth/microsoft/callback`를 입력합니다.

**인증서 및 비밀**에서 새 클라이언트 비밀번호를 추가하고 해당 **값**을 즉시 복사하세요. **API
권한**에서 위임된 `User.Read` 권한이 `openid` , `profile` 및 `email` 범위에
존재하는지 확인하세요. RenoP에서 `microsoft` 유형의 공급자를 추가하고 클라이언트 ID, 클라이언트
암호 및 테넌트를 입력합니다.

### 구글 클라우드

Google Cloud Console을 열고 **API 및 서비스** -> **사용자 인증 정보**로 이동합니다.

**OAuth 동의 화면**을 아직 구성하지 않은 경우:

- 사용자 유형 **외부**(또는 Google Workspace 사용자의 경우 내부)를 선택하고 애플리케이션 세부정보를 제공한 후
  범위 `openid`, `.../auth/userinfo.email` 및 `.../auth/userinfo.profile`.

**자격 증명**에서 **자격 증명 생성** -> **OAuth 클라이언트 ID**를 클릭합니다.

- **애플리케이션 유형**: 웹 애플리케이션.
- **승인된 리디렉션 URI**: `https://renop.example/api/auth/oauth/google/callback`을 추가합니다.

**클라이언트 ID** 및 **클라이언트 비밀번호**를 저장하고 복사합니다. RenoP에서 `google` 유형의
공급자를 추가하고 클라이언트 ID 및 클라이언트 비밀번호 (기본 범위: `openid profile email` )를
입력합니다.

### GitLab

GitLab.com 또는 자체 호스팅 GitLab 인스턴스에서 OAuth 애플리케이션을 생성합니다.

- 인스턴스 전체 액세스의 경우: **관리 영역** -> **애플리케이션**.
- 사용자 프로필의 경우: **사용자 설정** -> **응용 프로그램**.
- 그룹의 경우: 그룹 **설정** -> **애플리케이션**.

매개변수를 설정합니다.

- **이름**: 애플리케이션 이름입니다.
- **리디렉션 URI**: `https://renop.example/api/auth/oauth/gitlab/callback`.
- **기밀**: 활성화된 상태를 유지합니다.
- **범위**: `openid`, `profile`, `email` 및 `read_user`를 확인합니다.

**애플리케이션 ID**(클라이언트 ID) 및 **비밀**을 저장하고 기록합니다. RenoP에서 `gitlab`
유형의 공급자를 추가합니다. 자체 호스팅 인스턴스에 연결하는 경우 `base_url` 을 인스턴스 도메인 (예:
`https://gitlab.example.com` )으로 설정합니다.

### Cloudflare

Cloudflare 대시보드에서 **계정 관리** -> **OAuth 클라이언트**로 이동합니다.

**클라이언트 생성**을 클릭하고 애플리케이션 및 프로토콜 설정을 구성합니다.

- **클라이언트 이름**: 클라이언트의 이름을 입력합니다 (예: `RenoP`).
- **응답 유형**: 토큰, ID 토큰, 코드 (다중 선택)를 지원합니다. **`Code`을 선택해야 합니다**(RenoP에서는
  인증 코드 흐름).
- **부여 유형**: 인증 코드 및 새로 고침 토큰을 지원합니다 (다중 선택). **선택해야 합니다.
  `Authorization Code`**.
- **리디렉션 URL**: 전체 RenoP 콜백 URL을 입력합니다 (예:
  `https://renop.example/api/auth/oauth/cloudflare/callback` (`cloudflare`를 사용자 정의 공급자 ID로 바꾸십시오.
  해당).
- **클라이언트 URL**(선택 사항): RenoP 인스턴스 홈페이지 (예: `https://renop.example`). 홍보할 계획이라면 필수
  클라이언트를 나중에 공용 클라이언트로 전환 (DNS TXT 레코드를 통한 도메인 확인 필요) 사용되는 개인 클라이언트의 경우 선택 사항
  귀하의 Cloudflare 계정 내에서만 가능합니다.
- **토큰 인증 방법**(RenoP 구성과 일치하는 세 가지 중 하나 선택):
    - **클라이언트 비밀 POST**(기본값 및 권장): 클라이언트는 토큰 교환 요청 본문에 비밀을 보냅니다. 에서
      RenoP, 토큰 인증 방법의 기본값은 `client_secret_post`입니다.
    - **클라이언트 비밀 Basic**: 클라이언트는 HTTP Basic 인증 헤더를 통해 비밀을 보냅니다. 에서 선택한 경우
      Cloudflare, RenoP의 토큰 인증 방법을 `client_secret_basic`로 설정하세요. RenoP에는 자동도 포함됩니다.
      HTTP 401이 반환되면 협상합니다.
    - **PKCE**: 클라이언트 암호가 없는 공개 클라이언트 모드입니다. RenoP의 토큰 인증 방법을 `none`로 설정합니다 (클라이언트 없음).
      비밀 필수).
- **로그아웃 후 리디렉션 URL**(선택 사항): `https://renop.example`와 같은 로그아웃 후 대상입니다.
- **허용된 CORS 원본**(선택 사항): 교차 원본 원본을 허용합니다. 토큰 교환이 수행되므로 공백으로 남겨둘 수 있습니다.
  RenoP에 의한 서버 간.

**계속**을 클릭하고 권한 범위를 구성합니다.

- 클라이언트에 필요한 API 권한 (`User Details: Read` 등 최소 하나의 권한)을 선택하세요.
- **범위 구성**: RenoP의 공급자 설정에서 범위 필드를 비워 두거나 (기본값) 범위를 입력합니다.
  Cloudflare에 부여됨 (공백 또는 쉼표로 구분된 목록 지원, 예:
  `memberships.read, user-details.read, offline_access, openid`).
- **이메일 및 프로필 동기화**: `user-details.read`가 허용되면 RenoP이 Cloudflare의 API를 자동으로 호출합니다. (`/client/v4/user`) 로그인 및 등록 중 확인된 계정
  이메일 및 사용자 이름을 검색하기 위해 건너뛰기
  수동 이메일 확인. 부여되지 않은 경우 신규 사용자는 `/oauth2/userinfo`에서 제공한 제목 (`sub`)으로 로그인합니다.
  RenoP 이메일 코드를 통해 이메일을 확인하세요.

클라이언트를 저장하고 **클라이언트 ID**와 팝업에 표시된 **클라이언트 비밀번호**를 복사합니다 (한 번만
표시됩니다. 이는 Cloudflare API 토큰 또는 글로벌 API 키가 아니라 OAuth 클라이언트 비밀번호여야
합니다). RenoP에서 클라이언트 ID, 클라이언트 비밀번호 (해당하는 경우) 및 일치하는 토큰 인증 방법 (기본값은
`client_secret_post` )을 입력하여 `cloudflare` 유형의 공급자를 추가합니다. 선행 및
후행 공백은 자동으로 잘립니다.

### 스택 교환

`https://stackapps.com/apps/oauth/register` 의 Stack Apps에
애플리케이션을 등록합니다.

세부정보를 입력하세요.

- **애플리케이션 이름**: 애플리케이션의 이름입니다.
- **OAuth 도메인**: 구성표나 포트가 없는 RenoP의 호스트 도메인 (예: `renop.example`).
- **클라이언트 측 흐름 활성화**: 비활성화된 상태로 둡니다.

양식을 제출하고 **클라이언트 ID**, **클라이언트 비밀번호** 및 **키**(API 요청 및 할당량을 인증하는
데 필요한 API 키)를 기록합니다. RenoP에서 클라이언트 ID, 클라이언트 비밀번호 및 API 키를 제공하는
`stackexchange` 유형의 공급자를 추가합니다. `site` 옵션의 기본값은 `stackoverflow`
입니다.

### 맞춤 공급자

Keycloak, Authentik, Authelia, Casdoor 또는 Dex와 같은 OpenID Connect
또는 OAuth 2.0 서버의 경우 공급자 유형 `custom` 을 선택합니다.

엔드포인트를 구성합니다.

- **승인 URL**: 승인 리디렉션 엔드포인트.
- **토큰 URL**: 토큰 교환 엔드포인트.
- **UserInfo URL**: 사용자 프로필 정보 엔드포인트.
- **발급자** 및 **JWKS URL**: OIDC 서명 확인에 필요합니다.
- **범위**: OIDC의 `openid profile email`을 포함하여 공백으로 구분된 범위입니다.
- **토큰 인증**: 공급자의 요구에 따라 `client_secret_post` 또는 `client_secret_basic`를 선택합니다.

필드 매핑을 구성합니다.

- `subject`: 안정적인 고유 식별자에 대한 경로입니다 (예: `sub` 또는 `id`).
- `username` 및 `name`: 사용자 핸들 및 표시 이름의 경로입니다.
- `email` 및 `email_verified`: 이메일 주소 및 부울 확인 플래그의 경로입니다.

## 구성 및 자격 증명

추가 공급자는 `server.oauth_providers` 에 저장됩니다. 다음 예에서는 자격 증명이 교체될 때까지
클라이언트를 비활성화된 상태로 유지합니다.

```yaml
server:
  oauth_providers:
    - id: microsoft
      type: microsoft
      name: Microsoft
      enabled: false
      client_id: ""
      client_secret: ""
      callback_url: https://renop.example/api/auth/oauth/microsoft/callback
      tenant: common
    - id: example
      type: custom
      name: Example Identity
      enabled: false
      client_id: ""
      client_secret: ""
      callback_url: https://renop.example/api/auth/oauth/example/callback
      authorize_url: https://identity.example/authorize
      token_url: https://identity.example/token
      userinfo_url: https://identity.example/userinfo
      scopes: ""
      token_auth: client_secret_post
      disable_pkce: false
      claims:
        subject: user.id
        username: user.username
        name: user.name
        email: user.email
        email_verified: user.email_verified
        avatar: user.picture
```

`name` 은 80 UTF-8 바이트를 허용합니다. `client_id` 은 512바이트를 허용합니다. 비밀 및
API 키는 4,096바이트를 허용합니다. `scopes` 는 공백으로 구분된 최대 1,024바이트의 문자열입니다.
엔드포인트 URL은 2,048바이트를 허용합니다. 내장된 사전 설정은 공식 엔드포인트와 클레임 매핑을 제공합니다.
다른 레이아웃에는 `custom` 을 사용하세요.

사용자 지정 `claims` 점으로 구분된 JSON 경로와 숫자 배열 인덱스를 사용하여 스칼라 값을 선택합니다 (예:
`user.id` 또는 `items.0.id` ). 경로에는 128자가 허용됩니다. `subject` 은 안정적인
공급자 식별자여야 합니다. 이름과 이메일은 계정 신원으로 사용되어서는 안 됩니다. 숫자 식별자는 정밀도를
유지합니다. 선택적 프로필 필드는 생략될 수 있습니다. `"true"` 와 같은 문자열은 이메일을 확인하지
않습니다.

사용자 정의 `token_auth` 은 `client_secret_post` ,
`client_secret_basic` 또는 `none` 을 허용합니다. PKCE S256은 기본적으로 활성화되어
있습니다. `disable_pkce: true` 는 클라이언트 암호가 있는 사용자 지정 공급자에만 허용됩니다.
OpenID Connect의 경우 `issuer` 및 `jwks_url` 을 모두 설정하고 `scopes` 에
`openid` 을 포함합니다. 그런 다음 RenoP는 ID 토큰을 요구하고 확인합니다. OAuth 전용 사용자
정의 클라이언트는 인증된 사용자 정보 응답을 사용합니다.

OAuth 전용 사용자 정의 클라이언트에는 ID 권한에 제목 필드 경로가 포함됩니다. 해당 필드를 변경하려면 계정
바인딩을 다시 연결해야 합니다. 커밋 `26a1c1a` 에서 사용자 지정 OAuth 전용 클라이언트를 활성화한 경우
이 격리 규칙을 업데이트한 후 다시 연결하세요. OIDC 클라이언트는 확인된 ID 토큰 주체를 계속 사용합니다.
Cloudflare은 `sub` 을 ID로 사용합니다. 해당 사전 설정은 사진 가져오기 또는 프로필 이메일 가져오기
작업을 노출하지 않습니다. `user-details.read` 가 성공적인 이메일 확인 조회를 활성화하면 등록 시
RenoP 코드 없이 해당 주소를 사용할 수 있습니다. 그렇지 않은 경우 등록하려면 수동 계정 세부정보와 RenoP
이메일 코드가 필요합니다.

설정 읽기는 `client_secret_configured` 및 `api_key_configured` 을 노출하며
비밀 값은 비어 있습니다. 빈 쓰기는 동일한 ID, 공급자 유형, 클라이언트 ID 및 토큰 엔드포인트에 대해서만
저장된 자격 증명을 유지합니다. `clear_client_secret` 및 `clear_api_key` 은 이를
명시적으로 제거합니다. 클라이언트 또는 끝점을 변경하려면 자격 증명을 다시 입력해야 합니다. 공급자를 제거하면 향후
인증이 비활성화되지만 사용자가 연결을 끊을 수 있도록 계정 바인딩은 유지됩니다.

## 등록 및 계정 제어

바인딩되지 않은 공급자 로그인은 [계정 등록](./registration.md) 을 시작합니다. 사용자가 비밀번호를
확인하고 설정하기 전까지는 계정이나 로그인 세션이 존재하지 않습니다. 10분의 확인 기간, 공급자 쿨다운, IP
허용, 수신자 정책, 로컬 사용자 이름/닉네임 제한 및 아바타 할당량은 모든 공급자에게 적용됩니다. 기존 계정은
일치하는 이메일 주소로 선택되거나 병합되지 않습니다.

보류 중인 응답은 `provider` , `provider_name` , `email_required` ,
`mail_enabled` 및 `avatar_available` 를 제공합니다. `email_required` 가
true인 경우 공급자가 확인되지 않은 제안을 반환하더라도 사용자는 주소를 입력하고 확인해야 합니다.
`provider` 을 `email` 과 함께 등록 코드 엔드포인트로 보냅니다. 최종 확인 시 동일한 공급자 ID를
유지하고 수신된 `code` 을 포함하세요. 코드 교체는 원래 확인 기한을 연장하거나 실패한 시도를 재설정하지
않습니다. 메일을 사용할 수 없는 경우 이메일 확인이 필요한 공급자는 등록을 완료할 수 없습니다.

공급자가 확인된 주소를 반환하면 확인 중에 주소가 수정되며 코드가 필요하지 않습니다. 사용자 이름, 닉네임, 아바타
가져오기는 선택 사항입니다. 사용할 수 없거나 크기가 너무 큰 사진은 등록을 취소하지 않습니다. 이름은 여전히
​​인스턴스 제한을 충족해야 하며, 중복된 사용자 이름은 수동으로 바꿔야 합니다.

프로필 편집기에서 공급자를 연결하거나 새로 고치고, 해당 사진을 가져오고, 최근 확인된 이메일을 사용하거나 연결을
끊습니다. 이메일 확인을 위해서는 새로운 공급자 인증이 필요하며 로그인 바인딩은 변경되지 않습니다. 이메일 확인
요청이 없는 제공업체는 해당 작업을 표시하지 않습니다. 사진을 가져오려면 선택한 제공업체 ID를 현재 계정에
연결해야 합니다. 서버는 연결을 끊기 전에 다른 기본 로그인 방법을 유지합니다.
[2단계 인증](./two-step-verification.md) , 차단 및 영구 계정 폐쇄가 공급자 로그인에
적용됩니다.

## API

| 방법 | 경로                                 | 계약                                                                               |
|------|--------------------------------------|------------------------------------------------------------------------------------|
| 받기 | `/api/auth/oauth/providers`          | 구성된 공급자 ID 및 이름의 공개 목록                                               |
| 받기 | `/api/auth/oauth/:provider/start`    | `intent=login`, `register`, `link`, `email` 또는 `avatar`; 선택적 로컬 `return_to` |
| 받기 | `/api/auth/oauth/:provider/callback` | 일회용 인증 코드 및 브라우저 바인딩 상태                                           |
| 받기 | `/api/auth/profile/oauth`            | 비공개 연결 상태, 로그인 표시, 승인 타임스탬프 및 허용된 작업                      |
| 삭제 | `/api/auth/profile/oauth/:provider`  | 연결을 끊습니다. `204` 또는 `409`(`oauth_last_login_method` 포함)                  |
| 받기 | `/api/settings/oauth-providers`      | 관리자 보기: `providers` 및 `presets`, 비밀 없음                                   |
| 넣어 | `/api/settings/oauth-providers`      | 바이너리 protobuf `OAuthSettings`: `providers`, `replace_providers: true`; 128 KiB |

프로필 작업에는 현재 브라우저 세션이 필요합니다. 공급자 콜백은 `oauth` 의 안정적인 결과 마커와
`provider` 의 해당 ID를 반환합니다. SPA는 마커를 번역하고 제거합니다. 실패는 원시 공급자 응답을
표시하지 않습니다. 세션은 메서드를 `oauth:<provider-id>` 로 식별하고 선택적으로 `+totp`
또는 `+passkey` 가 뒤에옵니다.

## GitLab Maven 인증

지난 시간의 GitLab.com 인증을 통해 새로 생성된 `io.gitlab.<namespace>` 도메인을
자동으로 확인할 수 있습니다. RenoP는 계정의 자체 네임스페이스와 GitLab의 그룹 소유자 클레임에 나열된
최상위 그룹을 허용합니다. 공개 그룹 멤버십, 하위 그룹 소유권 및 자체 호스팅 GitLab ID는 상위 또는
GitLab.com 네임스페이스를 인증하지 않습니다. 소유권 증명을 업데이트하려면 연결을 새로 고치세요. 각 ID는
최대 1,001개의 네임스페이스를 유지합니다. 기존 공개 약력/설명 확인은 계속 사용할 수 있습니다.

## 보안 및 운영

OAuth 콜백은 10분짜리 HttpOnly 쿠키, 일회용 서버 상태 및 PKCE을 사용합니다. 최대 2,048개의
외부 인증 상태가 유지됩니다. 구성 변경으로 인해 보류 중인 콜백 및 등록이 무효화됩니다. OIDC는 제공된 경우
서명, 발급자, 대상, 제목, nonce, 시간 제한 및 토큰 해시를 확인합니다. 지원되는 서명 알고리즘은
RS256 및 ES256입니다. 공급자 응답은 1 MiB로 제한되며 요청에는 제한된 시간 초과가 있습니다. 구성된
아웃바운드 프록시가 적용됩니다.

RenoP는 안정적인 주체를 공급자 유형, 클라이언트, 끝점 및 확인된 발급자에 바인딩합니다. 이 권한을 변경해도
기존 바인딩은 이전되지 않습니다. 브라우저 로그인에 사용되는 액세스 및 새로 고침 토큰은 개인
`mfa_encryption_key` 을 사용하여 해당 특정 세션에 대해 암호화되며 세션과 함께 삭제됩니다. 공개
세션, API 응답 또는 로그에는 표시되지 않습니다. 다시 시작해도 해당 키를 유지하세요. 보호된 등록 아바타는
확인 또는 만료될 때까지 기존의 임시 암호화 토큰을 유지합니다.

계정 폐기는 모든 제3자 바인딩을 원자적으로 해제합니다. 또 다른 라이브 계정은 해제된 신원을 바인딩할 수 있으며,
폐기된 사용자 이름은 영구적으로 예약되어 있고, 이메일은 14일 동안 보관되며, 활동 보존은 30일 동안
유지됩니다. 사용 중지된 계정은 지연된 콜백이나 새로 고침을 통해 바인딩을 다시 생성할 수 없습니다.

새 바인딩이 커밋되기 전에 공급자 ID와 캡처된 모든 연락처 이메일을 함께 사용할 수 있어야 합니다. 해제된 ID는
다른 계정에 보유된 이메일 소유권을 우회할 수 없습니다. 확인, 제거 및 보관 규칙은
[로그인 이메일 별칭](./email-verification.md) 을 참조하세요.

## 공급자 로그아웃 및 철회

로그아웃 취소는 GitHub 앱 토큰, Google, GitLab (구성된 인스턴스 포함), Cloudflare 및
Stack Exchange에 대해 기본 제공됩니다. 사용자 정의 클라이언트 또는 Microsoft의 경우 해당 인증
서비스가 RFC 7009 엔드포인트를 게시하는 경우에만 `revocation_url` 을 설정하십시오. 엔드포인트는
추측되지 않으며 공급자 전체 관리 로그아웃은 사용되지 않습니다. 일부 공급자는 하나의 토큰이 제공되는 경우에도 전체
부여를 취소합니다. 토큰 보존이 가능해지기 전에 생성된 세션은 취소 가능한 부여를 받으려면 다시 로그인해야 합니다.

선택적 `logout_url` 은 명시적으로 호환되는 서버 간 POST/Bearer 로그아웃 엔드포인트를
지원합니다. 이는 브라우저 종료 세션 URL이 아닙니다. 로컬 세션은 공급자가 요청하기 전에 취소되며, 로그아웃
실패는 토큰 취소 시도를 건너뛰지 않습니다. `perms` 은 제한된 공급자별 JSON 개체이며, `scopes`
를 대체하거나 모든 공급자가 이를 수락한다는 보장이 아닙니다. `reuse_authorization` 은
OpenID Connect 자동 로그인을 요청하고 새로운 대화형 대체를 한 번 허용합니다. 여전히 동의가 필요한지
여부는 제공자가 결정합니다.

공용 공급자 검색 및 개인 연결 상태는 바이너리 protobuf를 사용합니다. 통합 설정 API는
`OAuthSettings` 을 사용합니다. 쓰기에는 `replace_providers: true` 이 필요합니다.
서명된 콜백 형식은 [인증 API](../api/authentication.md) 를 참조하세요.
