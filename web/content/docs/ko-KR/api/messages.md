---
title: 메시지 센터 API
order: 7
category: API 참조
description: 계정 알림, 읽지 않은 개수, 워크플로 작업 및 관리자 공지
---

# 메시지 센터 API

메시지 경로에는 인증이 필요합니다. 성공적인 응답은 바이너리 protobuf를 사용하며 캐시되지 않습니다. API
토큰에는 `messages:read` 이 필요합니다. 관리자 구성에는 `admin:notifications` 과
계정의 관리자 역할이 추가로 필요합니다.

성공적인 응답은 `application/x-protobuf` 을 사용합니다. 공지 사항을 바이너리
`SendNotificationRequest` 로 보냅니다. 아래 JSON 예는 유선 형식이 아닌 디코딩된 필드를
보여줍니다.

## 메시지 나열 또는 지우기

- **목록**: `GET /api/messages?limit=30&cursor=...`
- **해결된 메시지 지우기**: `DELETE /api/messages`
- `limit`는 1~100입니다. `cursor`은 이전 페이지의 불투명한 `next_cursor`입니다.
- 삭제해도 워크플로 작업이 아직 `pending`인 메시지는 삭제되지 않습니다.

### 디코딩된 응답 예시

```json
{
  "messages": [
    {
      "id": "00000000-0000-4000-8000-000000000001",
      "kind": "announcement",
      "severity": "info",
      "title": "Maintenance",
      "body": "Maintenance starts at 02:00 UTC.",
      "action_status": "",
      "created_at": 1787731200000,
      "read_at": 0
    }
  ],
  "unread_count": 1,
  "next_cursor": ""
}
```

## 읽지 않은 개수 읽기

- **경로**: `GET /api/messages/unread-count`
- **디코딩된 응답**: `{"unread_count":3}`

## 메시지 표시 또는 삭제

### 메시지 하나

- **읽음 표시**: `POST /api/messages/:id/read`
- **삭제**: `DELETE /api/messages/:id`
- 다른 계정의 메시지를 삭제하면 `404`가 반환됩니다. 보류 중인 워크플로 메시지를 삭제하면 `409`이 반환됩니다.

### 모든 메시지

- **모두 읽은 것으로 표시**: `POST /api/messages/read-all`
- 응답에는 업데이트된 행 수가 포함됩니다.

## 관리자 공지사항 보내기

- **수신자 찾기**: `GET /api/messages/admin/users?q=alice`은 최대 8개의 이름을 반환합니다.
- **보내기**: `POST /api/messages/admin`
- 모든 계정에 대해 `all`를 `true`으로 설정하거나 하나 이상의 정확한 `recipients`를 제공하세요. 제목, 본문, 심각도 및 수신자
  개수는 서버에 의해 제한됩니다.

```json
{
  "recipients": ["alice", "bob"],
  "all": false,
  "severity": "warning",
  "title": "Scheduled maintenance",
  "body": "The service will restart at 02:00 UTC."
}
```

워크플로 초대 및 시스템 결과는 해당 소유 서비스에 의해 생성됩니다. 패키지 팀 제거 메시지는 저장소와 패키지 또는
Maven 도메인을 식별하지만 제거를 수행한 구성원을 의도적으로 공개하지 않습니다. 검토 작업은 적격한 검토자에게
중복 제거된 `review_pending` 메시지를 보냅니다. 첫 번째 결정은 남아 있는 모든 검토자 복사본을
제거하고 검토자의 신원 없이 지역화된 `review_result` 하나를 요청자에게 보냅니다.

## 세션 대상 알림

`session_id` 을 공개 브라우저 세션 ID로 설정하고 `all: false` 에 정확히 한 명의 수신자를
제공하세요. 빈 ID는 해당 계정의 모든 자격 증명에 대한 전달을 유지합니다. 서버는 세션이 여전히 활성 상태이고
수신자에게 속하는지 다시 확인합니다. 취소되거나 만료된 대상은 `409` 를 반환합니다.

`GET /api/messages/admin/sessions?username=alice&cursor=...` 은
최대 100개의 페이지에 활성 세션을 나열합니다. 나머지 세션을 얻으려면 `next_cursor` 을 따르세요.
응답에는 공개 ID, 장치 정보 및 타임스탬프가 포함되며 세션 비밀은 포함되지 않습니다. API 토큰 호출자에게는
관리자 권한과 `admin:notifications` 가 필요합니다.

목록, 읽지 않은 개수, 개별 및 대량 읽기/삭제 작업은 모두 인증된 세션 범위를 사용합니다. 다른 세션 및 API
토큰은 해당 ID가 알려져 있거나 API 요청이 대상 쿠키를 전달하는 경우에도 대상 알림을 검색하거나 수정할 수
없습니다. 타겟 알림은 이메일 전달에서 제외됩니다. 브라우저 작성기는 단일 수신자에 대한 애니메이션 사용자 정의
선택기를 표시하며 기본값은 모든 세션입니다.

```json
{"recipients":["alice"],"all":false,"session_id":"00000000-0000-4000-8000-000000000001","severity":"info","title":"Session notice","body":"Only this browser session can read this notification."}
```
