---
title: 법률 문서와 쿠키 선택
order: 15
category: 설정
description: 정책 페이지, 계정 진입 동의 및 브라우저 환경설정
---

# 법률 문서와 쿠키 선택

## 정책 페이지

관리자는 법률 문서 설정 페이지에서 개인정보 처리방침, 이용약관, 법적 고지를 편집합니다.
세 문서는 같은 Markdown 편집기와 안전한 미리보기를 사용하며 각 문서는 UTF-8 텍스트 512 KiB로 제한됩니다.
내용이 비어 있으면 기본 안내문을 복원합니다. 안내문을 인스턴스의 실제 문서로 바꾸세요.

문서는 시스템 설정의 `legal` 아래 저장되고 저장 즉시 적용됩니다. 이전 개인정보 파일은 더 이상 읽지 않으므로
업그레이드 전에 설정으로 내용을 복사하세요. 이전 외부 법적 고지 URL도 사용하지 않습니다. 기존 파일은 보존합니다.

공개 페이지는 `/privacy-policy`, `/terms-of-service`, `/legal-notice`이며 자격 증명이 만료돼도 읽을 수 있습니다.
`GET /api/legal`은 현재 개인정보·약관 revision과 `cookie_banner`를 반환합니다.
`GET /api/legal/:document`는 크기가 제한된 일반 텍스트를 반환하며 `GET /api/privacy-policy`는 별칭으로 유지됩니다.

`GET /api/settings/legal`과 `PUT /api/settings/legal`은 설정 관리자 권한과
바이너리 protobuf `LegalSettings`(`application/x-protobuf`)를 요구합니다.
필드는 `privacy_policy`, `terms_of_service`, `legal_notice`, `cookie_banner`이며 각 문서의 512 KiB 제한은 유지됩니다.

`GET /api/legal`은 문서 캐시 무효화용 `content_revision`을 포함한 바이너리 protobuf `LegalMetadata`를 제공합니다.
메타데이터와 문서는 ETag와 필수 재검증이 있는 `304`를 지원합니다. 설정이 바뀔 때까지
해시와 인코딩된 메타데이터를 재사용합니다. 브라우저는 필요 시 또는 링크에 포인터를 올렸을 때 문서를 가져오며
방문할 때마다 모든 정책을 미리 로드하지 않습니다.

## 계정 진입

로그인과 가입에는 현재 개인정보 처리방침과 약관을 명시적으로 수락해야 합니다.
비밀번호, Passkey, 제공자 로그인, 2차 인증 완료 모두 해당합니다.
패키지 클라이언트의 비밀번호 인증은 기존 프로토콜 규칙을 유지합니다.

클라이언트는 `GET /api/legal`에서 revision을 가져오고 `X-Renop-Legal-Revision` 또는
브라우저 동의 쿠키로 수락합니다. 동의가 없거나 오래되면
`X-Renop-Error-Code: legal_consent_required`와 HTTP 428을 반환합니다.
성공한 계정 진입은 기존 감사 이벤트에 수락 revision을 기록합니다.

## 쿠키 선택

떠 있는 안내는 필수만 허용, 모두 수락, 범주별 선택을 제공합니다. 필수 쿠키는 세션과 보안을 지원합니다.
선택적 타사 검증에는 명시적 선택이 필요합니다. 안내를 꺼도 푸터의 환경설정에서 대화상자를 다시 열 수 있습니다.

범주별 선택은 브라우저 저장소에 1년간 유지하며 개인정보 처리방침이나 약관이 바뀌면 무효화됩니다.
선택적 서비스 거부도 유효한 선택입니다. 동의 전에는 해당 연동을 로드하면 안 됩니다.
