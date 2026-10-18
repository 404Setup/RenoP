---
title: API の概要
order: 1
category: API リファレンス
description: パス、認証情報、バイナリ protobuf、応答の扱い
---

# RenoP HTTP API

RenoP は管理 API、パッケージ用の通信規約、OAuth 認可 API を提供します。既定のローカルアドレスは `http://localhost:3000` です。

[クライアント連携](./client-integration.md)で認証情報と符号化形式を確認し、[API 参照](/api)から必要な API
を探してください。[OpenAPI 定義](/assets/openapi.yaml)も取得できます。

## ルート構成

| プレフィックス                      | 用途                                                   |
|:------------------------------------|:-------------------------------------------------------|
| `/api/*`                            | 認証、アカウント、設定、状態、メッセージなどの管理 API |
| `/{repo}/*`                         | リポジトリ形式に応じたアップロード、ダウンロード、削除 |
| `/{npm-repo}/*`                     | npm packument、tarball、publication、dist-tag、search  |
| `/index/*` または `/{repo}/index/*` | Cargo Sparse Index                                     |
| `/v2/*`                             | Docker / OCI Distribution v2                           |
| `/javadoc/*`                        | サンドボックス化された Javadoc ビューア                |
| `/cargodoc/*`                       | サンドボックス化された Cargodoc ビューア               |

## ワイヤ形式と Protobuf

### 文書とデモの規約

各APIにはメソッド/パス、認証、権限/スコープ、サイズ制限、要求/応答メッセージ、ステータスと永続化の影響を記載します。
コードブロックには`http Request`、`http Response`、`protobuf`、`json Decoded protobuf`、`bash`などの言語を指定します。
デコード済みJSONは転送形式をJSONに変更しません。実際の秘密情報やセッションCookieを例に含めないでください。
パッケージプロトコルの例外は形式を明示します。[ログインとトークンの安全性](./login-security.md)も参照してください。

スキーマに基づく管理 API はバイナリ protobuf を使用します。`Content-Type: application/x-protobuf` を指定してください。
要求は `application/protobuf` と `application/octet-stream` も受け付け、Content-Type が未指定の場合は protobuf です。
JSON 本文は拒否され、エンドポイントに応じて `400` または `415` となります。応答は常に `application/x-protobuf` で、`Accept`
で JSON に
切り替えることはできません。稼働バージョンの `proto/api/v1/api.proto` を使用してください。

制御要求の上限は 1 MiB で、各エンドポイントのより小さい上限も維持します。protobuf メッセージの JSON 例は
デコード後のフィールドを示し、JSON 転送形式ではありません。JSON 専用のエンドポイント、パッケージのネイティブ
プロトコル、アップロード部分、ヘルステキスト、個別エラーは宣言された形式を維持します。

管理要求は処理部が本文をメモリへ読み込む前にサイズを検査し、`Content-Length` がない場合も上限超過は `413` を返します。
法的文書の設定には専用の大きな上限を適用します。アバター、更新ファイル、MMDB、分割アップロードは各処理の制限を使います。
Docker の blob は一時ファイルへ逐次書き込み、読み取りや書き込みに失敗した未完了の送信は破棄します。失敗を成功として返しません。

## 認証方式

- **ブラウザ Cookie**: `renop_session=<session_id>`。HttpOnly セッション秘密値はヘッダーや URL では
  受け付けません。
- **Bearer API Token**: `Authorization: Bearer <token>`。Token の能力は常にアカウントの現在の権限と
  組み合わせて評価されます。
- **パッケージプロトコル用 Basic Auth**: `Authorization: Basic <base64(user:api_token)>`。

Basic Auth で管理 API を呼び出すことはできません。URL クエリの資格情報と `Authorization: Session` は
拒否されます。

## 主な HTTP ステータス

| コード                    | 意味             | 用途                                   |
|:--------------------------|:-----------------|:---------------------------------------|
| `200 OK`                  | 成功             | レスポンス本文を伴う成功               |
| `201 Created`             | 作成済み         | リソースまたはアップロードを初期化     |
| `204 No Content`          | 成功             | 本文を伴わない成功                     |
| `400 Bad Request`         | 不正なリクエスト | パラメーターまたは本文が不正           |
| `401 Unauthorized`        | 未認証           | 資格情報がない、または不正             |
| `403 Forbidden`           | 許可なし         | 権限不足、または一時的な IP ブロック   |
| `404 Not Found`           | 見つからない     | 対象リソースが存在しない               |
| `409 Conflict`            | 競合             | 状態が競合、またはリソースが既に存在   |
| `429 Too Many Requests`   | レート制限       | 許可された要求頻度を超過               |
| `503 Service Unavailable` | 一時利用不可     | 過負荷、または依存先が一時的に利用不可 |

## API リファレンス

### 利用を始める

- [HTTP API 連携](./client-integration.md)

### 認証とセキュリティ

- [認証 API](./authentication.md)
- [API トークンとユーザー](./tokens.md)
- [ログインとトークンの安全性](./login-security.md)
- [OAuth 認可サーバー](./oauth-server.md)

### パッケージの規約

- [ストレージとアップロード API](./storage.md)
- [Maven レジストリ API](./maven.md)
- [Cargo レジストリ API](./cargo.md)
- [npm レジストリ API](./npm.md)
- [Docker / OCI Registry v2 API](./docker.md)
- [GPG 暗号 API](./gpg.md)

### サーバー管理

- [設定 API](./settings.md)
- [状態とテレメトリ API](./status.md)
- [インプレースアップデーター API](./updater.md)
- [全体ログと操作履歴](./logs.md)
- [ダウンロード統計 API](./statistics.md)
- [レート制限と防御](./rate-limit.md)

### チーム・通知・割り当て

- [グローバルチーム](./global-teams.md)
- [チケット API](./tickets.md)
- [メッセージセンター API](./messages.md)
- [通信容量枠と初期化券](./traffic.md)
- [公開クォータ](./publication-quotas.md)
