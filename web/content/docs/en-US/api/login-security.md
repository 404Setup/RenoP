---
title: Login and Token Security
order: 23
category: API Reference
description: Session environment binding, unusual login confirmation and per-token IP policies
---

# Login and Token Security

## Browser session environment

Browser sessions bind the displayed language, language list, User-Agent and trusted extracted client IP. A change
revokes the session and queues a security email before returning `401` with `SESSION_ENVIRONMENT_CHANGED`.
The browser sends `X-Renop-Display-Language` and `X-Renop-Languages`; the environment cookie supplies the same
preferences for redirects. Neither headers nor IP geolocation prove that a device or person is genuine.

## Unusual login confirmation

After credentials and required MFA are verified, a new or unsafe location can block browser login with
`LOGIN_APPROVAL_REQUIRED`. A durable email contains a link whose fragment carries a single-use 256-bit challenge;
opening the page does not approve it. The user must choose Allow or Deny. Failure to queue mail fails closed with
`503 LOGIN_APPROVAL_DELIVERY_FAILED`, never grants a session.

| Method and path                                      | Authority                            | Message / result                                                                                 |
|:-----------------------------------------------------|:-------------------------------------|:-------------------------------------------------------------------------------------------------|
| `POST /api/auth/login-approval`                      | Single-use emailed challenge         | `LoginApprovalRequest`, maximum 4 KiB; `204` on decision, `400` invalid/expired, `429` throttled |
| `GET /api/auth/profile/login-security`               | Browser account session              | `LoginSecurityStatus`; `200`, `401`, `503`                                                       |
| `GET /api/auth/profile/login-security?account=alice` | System administrator browser session | Same message; `403` for other accounts without authority                                         |

```json Decoded protobuf approval request
{"account":"alice","challenge":"<43-character-base64url-secret>","allow":true}
```

Allow trusts only the exact language/client/IP environment for 30 days and does not skip credentials or MFA. Deny
blocks that environment for 24 hours. Pending links expire after 30 minutes. Common locations need three successful
login days, support multiple IPs, and expire after 90 unused days. Nearby different providers remain unfamiliar.
Proxy, VPN, hosting, abuse, honeypot, malware and phishing flags exclude an IP from learning. Precise coordinates and
proxy observations are only exposed to system administrators; location estimates are not physical-location proof.

## API token IP allowlist

`GET` and `PUT /api/auth/profile/api-tokens/:id/ip-policy` require the token owner's browser session. Requests and
responses use `APITokenIPPolicy`; PUT is bounded to 32 KiB and validates at most 128 rules. `404` means no owned
token, `400` invalid rules, `403` no authority, and `503` unavailable lookup or persistence.

```http Request
PUT /api/auth/profile/api-tokens/<token-id>/ip-policy HTTP/1.1
Content-Type: application/x-protobuf
Accept: application/x-protobuf

<binary APITokenIPPolicy>
```

```json Decoded protobuf policy
{"enabled":true,"common_nearby":false,"rules":[{"kind":"range","value":"127.0.0.1-127.1.1.1"},{"kind":"cidr","value":"127.0.0.1/16"},{"kind":"country","value":"DE"},{"kind":"asn","value":"AS15169"},{"kind":"geo","latitude":48.14,"longitude":11.58,"radius_km":50}]}
```

Rules use OR semantics. Supported kinds: `ip`, `cidr`, `range`, `country` (ISO code), `region`, `city`, `district`,
`asn`, `geo`. Geographic names must match the configured provider's fields; absent fields never grant access.
`common_nearby` allows safe IPs within 100 km of learned common locations, or matching city/region when coordinates
are absent. An enabled empty policy denies all IPs. Exact IP rules work without a location provider.

Bearer, package Basic and Docker-derived credentials enforce the same token policy. Docker grants recheck live token
scope, disabled/expiry state, IP policy and rotation binding. Policy denial is `403 API_TOKEN_IP_DENIED`; an unavailable
required location lookup is `503`. Only configured trusted proxies supply forwarded client addresses.

## Retirement and log cleanup

`GET /api/auth/profile/retirement` returns `AccountRetirementPlan`; DELETE accepts `AccountRetirementRequest`, bounded
to 1 KiB. Both require the owner's browser session. Confirmation must equal the username. A blocked DELETE returns
`409` and the protobuf plan; success is `204`. European IP classification triggers immediate removal of retained
email ownership, private security state and related audit records. The ordinary public tombstone/artifact history is
not removed. Classification is not residence verification or a substitute for operator review of deletion rights.

Administrator database cleanup includes audit/activity/system and traffic deduction logs older than 30 days, retains
recent logs and account-retirement preservation windows, and reports partial cleanup errors rather than silently
claiming success. Backups and third-party provider retention remain deployment responsibilities.

## Provider extensions

OAuth settings accept a bounded provider-specific JSON `perms` object, an optional server-to-server `logout_url`, and
`reuse_authorization`. Only explicitly compatible providers can use `perms` or POST/Bearer logout; browser end-session
URLs are not interchangeable. OpenID Connect login tries `prompt=none` then retries interactively at most once, with
fresh state/PKCE and the original short-lived consent gate. It cannot suppress consent required by the provider.

`POST /api/auth/oauth/:provider/logout` accepts only the current matching provider cookie session and returns the same
protobuf `LogoutResponse` as ordinary logout (or `204` without provider proof). Local revocation happens first.
`POST /api/auth/oauth/:provider/disconnect` and DELETE of the profile binding preserve last-login-method protection;
unlinking is not provider-wide token revocation. Signed revocation/backchannel endpoints retain their separate checks.
