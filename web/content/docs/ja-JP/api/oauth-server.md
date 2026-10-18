---
title: OAuth 認可サーバー
description: アプリの登録と承認、ブラウザーの同意、PKCE、認可の取り消し。
category: API
order: 90
---

# OAuth 認可サーバー

## 設定と承認

外部サービスでのログインとは別の機能です。管理者は **OAuth アプリ** で有効化し、公開発行元を設定します。
本機のループバックによる開発以外は HTTPS が必要です。初期状態では無効です。
利用者は名称、説明、HTTPS の公式サイトと個人情報保護方針、完全一致する戻り先、権限範囲を申請します。
公開クライアントに秘密鍵はありません。機密クライアントの秘密鍵は一度のみ表示され、サーバー内で保持します。
登録と設定の変更には管理者の承認が必要です。申請中の新しい戻り先や権限範囲は有効になりません。
編集、審査、無効化、削除、秘密鍵の更新は、そのアプリの既存認可コードとアクセストークンを失効させます。

| ブラウザーの操作 | 接続先                                                             |
|------------------|--------------------------------------------------------------------|
| 利用状況         | `GET /api/oauth/status`                                            |
| 自分のアプリ     | `GET /api/oauth/applications`                                      |
| 登録             | `POST /api/oauth/applications`                                     |
| 設定を申請       | `PUT /api/oauth/applications/{id}`                                 |
| 審査や管理操作   | `POST /api/oauth/applications/{id}/actions`                        |
| 同意要求を準備   | `GET /api/oauth/authorization`                                     |
| 同意要求に回答   | `POST /api/oauth/consent`                                          |
| 自分の認可       | `GET /api/oauth/grants`                                            |
| 認可を取り消す   | `DELETE /api/oauth/grants/{id}`                                    |
| 管理者設定       | `GET /api/settings/oauth-server`, `PUT /api/settings/oauth-server` |

ブラウザー操作にはバイナリの `application/x-protobuf` とセッション Cookie を使います。API トークンやパスワードは使えません。
MFA が有効な場合、アプリや設定の変更には既存の一度限りの安全確認を使います。
審査では現在のアプリの改訂番号を確認し、審査者の最新の権限も再確認します。

## 通信と同意

設定の取得先は `GET /.well-known/oauth-authorization-server` です。`GET /oauth/authorize` に `response_type=code`、
登録済みの `client_id`、完全一致する `redirect_uri`、`scope`、空でない予測不能な `state`、`code_challenge`、
`code_challenge_method=S256` を指定します。戻り先のフラグメント、ワイルドカード、重複引数は拒否されます。
ブラウザーで本サービスにログインすると、承認済みアプリ、保護方針、正確な戻り先、要求される情報が表示されます。
同意要求は五分で期限切れになり、そのブラウザーのセッションに結び付けられ、一度のみ回答できます。拒否時は
`error=access_denied` を返します。戻り先では `state` と `iss` の両方を検証してからコードを受け入れてください。

二分間有効なコードを `POST /oauth/token` でフォーム形式と元の PKCE 検証値を使って交換します。

```sh
curl --request POST "$RENOP_URL/oauth/token" \
  --data-urlencode "grant_type=authorization_code" \
  --data-urlencode "client_id=$CLIENT_ID" \
  --data-urlencode "code=$CODE" \
  --data-urlencode "redirect_uri=$REDIRECT_URI" \
  --data-urlencode "code_verifier=$CODE_VERIFIER"
```

機密クライアントは `client_secret_basic` または `client_secret_post` で認証します。両方を同時に送らないでください。
アクセストークンは十五分間有効です。`GET /oauth/userinfo` はその Bearer 認証ヘッダーのみを受け付けます。
対となる `sub` はクライアントごとに異なります。`profile` は利用者名と表示名だけを共有し、`email` は利用可能なら
確認済みの主要メールアドレスを共有します。役割、リポジトリ権限、外部認可、認証情報は共有しません。
これは OAuth の認可コードサービスであり、OpenID Connect ではありません。ID トークン、暗黙・パスワード認可、更新トークンはありません。

## 失効と制限

`POST /oauth/revoke` にはフォーム形式でトークンと同じクライアント認証を送ります。未知または失効済みの
トークンにも成功を返し、所有者を明かしません。有効なコードの再使用は、そのコードから発行済みのトークンも失効させます。
アカウントの安全設定変更、有効な停止、退会、期限切れ、アプリ所有者の停止もアクセスを無効にします。
サービスの無効化や発行元の変更でも旧認可は失効し、再び有効にしても復元されません。
公開通信の接続先はブラウザー資格情報を伴わない CORS を許可します。ブラウザー管理は従来の送信元規則に従います。
アカウントごとに登録できるアプリは 32 件、全体では 2,048 件です。同意、コード、トークンの記録にはそれぞれ
アカウント別と全体の上限、期限切れ清掃、上限付きネットワーク受付があります。認証情報はログに記録しません。
