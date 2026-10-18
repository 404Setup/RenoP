---
title: OAuth authorization server
description: Client registration, approval, browser consent, PKCE and scoped identity revocation.
category: API
order: 90
---

# OAuth authorization server

## Setup and approval

This is separate from third-party sign-in. Administrators enable it in **OAuth applications** and configure the public
issuer origin. HTTPS is required except for local loopback development. The default is disabled.
Users register a name, description, HTTPS website and privacy policy, exact redirect URLs and requested scopes.
Public clients have no secret; confidential clients receive a secret once and keep it only on their server.
Registration and metadata changes require administrator approval. Proposals do not activate new redirects or scopes.
Editing, reviewing, disabling, deleting or rotating a client invalidates its existing codes and access tokens.

| Browser operation          | Endpoint                                                           |
|----------------------------|--------------------------------------------------------------------|
| Availability               | `GET /api/oauth/status`                                            |
| Own applications           | `GET /api/oauth/applications`                                      |
| Register                   | `POST /api/oauth/applications`                                     |
| Submit metadata            | `PUT /api/oauth/applications/{id}`                                 |
| Review or lifecycle action | `POST /api/oauth/applications/{id}/actions`                        |
| Prepare consent            | `GET /api/oauth/authorization`                                     |
| Answer consent             | `POST /api/oauth/consent`                                          |
| Own authorizations         | `GET /api/oauth/grants`                                            |
| Revoke authorization       | `DELETE /api/oauth/grants/{id}`                                    |
| Administrator settings     | `GET /api/settings/oauth-server`, `PUT /api/settings/oauth-server` |

Browser operations use binary `application/x-protobuf` and the session cookie, not API tokens or passwords.
Application mutations and settings changes use the existing single-use security-verification flow when MFA is enabled.
Reviews bind the current application revision and recheck the reviewer's live authority.

## Protocol and consent

Discovery is `GET /.well-known/oauth-authorization-server`. Start at `GET /oauth/authorize` with `response_type=code`,
the registered `client_id`, exact `redirect_uri`, `scope`, a nonempty unpredictable `state`, `code_challenge` and
`code_challenge_method=S256`. Redirect fragments, wildcard matching and duplicate parameters are rejected.
The browser signs in locally and sees the approved application, privacy link, exact destination and requested data.
Consent expires after five minutes, is bound to that browser session and can be answered once. Denial returns
`error=access_denied`. Verify both `state` and `iss` on the callback before accepting the code.

Exchange the two-minute code at `POST /oauth/token` using form encoding and the original PKCE verifier:

```sh
curl --request POST "$RENOP_URL/oauth/token" \
  --data-urlencode "grant_type=authorization_code" \
  --data-urlencode "client_id=$CLIENT_ID" \
  --data-urlencode "code=$CODE" \
  --data-urlencode "redirect_uri=$REDIRECT_URI" \
  --data-urlencode "code_verifier=$CODE_VERIFIER"
```

Confidential clients additionally authenticate with `client_secret_basic` or `client_secret_post`; never send both.
Access tokens last 15 minutes. `GET /oauth/userinfo` accepts only their Bearer authorization header.
The pairwise `sub` is specific to the client. `profile` shares only username and display name; `email` shares the
verified primary email when available. Roles, repository permissions, provider grants and credentials are never shared.
This is an OAuth authorization-code service, not OpenID Connect: no ID tokens, implicit/password grants or refresh
tokens.

## Revocation and bounds

`POST /oauth/revoke` uses form encoding, the token and the same client authentication. Unknown or already revoked
tokens return success without revealing ownership. Valid code replay revokes the access token issued for that code.
Account security changes, active bans, retirement, expiration and application-owner suspension invalidate access.
Disabling or changing the issuer also invalidates old grants; enabling it again does not restore them.
Public protocol endpoints allow credential-free CORS; browser management retains the instance origin policy.
Each account can register 32 applications; the instance admits 2,048. Consent, code and token records have separate
per-account and global limits, expiration cleanup and a bounded network admission gate. No credentials are logged.
