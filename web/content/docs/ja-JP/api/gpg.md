---
title: GPG 暗号 API
order: 11
category: API リファレンス
description: OpenPGP 公開鍵の管理と署名検証状態
---

# GPG 暗号 API

これらのプロフィール用ルートにはブラウザーの Cookie セッションが必要です。Basic 認証と API トークンは使用できません。
リクエストと成功時の応答は JSON ではなくバイナリ Protobuf (`application/x-protobuf`) を使用します。
`proto/api/v1/api.proto` のメッセージを符号化してください。以下のスキーマはフィールドの説明であり、テキスト本文ではありません。
制御リクエストの本文は 1 MiB 以下です。鍵一覧と公開履歴の取得には `Cache-Control: no-store` が設定されます。

## エンドポイント

| メソッドとパス                              | 成功時           | メッセージまたは効果                   |
|:--------------------------------------------|:-----------------|:---------------------------------------|
| `GET /api/auth/profile/gpg`                 | `200 OK`         | `GpgKeyList`                           |
| `POST /api/auth/profile/gpg`                | `201 Created`    | `GpgKeyReferenceRequest` → `GpgKeyDto` |
| `DELETE /api/auth/profile/gpg/:fingerprint` | `204 No Content` | 現在のユーザーの鍵との関連付けを削除   |
| `GET /api/auth/profile/gpg/releases`        | `200 OK`         | `GpgReleaseList`                       |

## 登録済み鍵の一覧

`GpgKeyList.keys` は `GpgKeyDto` の一覧です。フィールドは `fingerprint`、`key_id`、`primary_identity`、`key_created_at`、
`key_expires_at`、`added_at`、`refreshed_at` です。時刻は Unix ミリ秒で、有効期限がない場合はゼロです。
クエリの `username` を省略すると現在のアカウントを読み取ります。他のアカウントの取得には現在有効な管理権限が必要です。
一般アカウントは `403 Forbidden` となり、他のユーザーの鍵や公開履歴を閲覧できません。

## 公開鍵の参照を登録

ASCII Armor 形式の鍵をアップロードするのではなく、鍵 ID または完全な指紋を指定します。RenoP は設定済みの
HTTPS 鍵サーバーまたは検証済みキャッシュから公開鍵を解決します。秘密鍵は RenoP に渡しません。
ID の曖昧さを避けるため、完全な指紋を推奨します。

```protobuf
message GpgKeyReferenceRequest {
  string key_id = 1;
}
```

メッセージをバイナリファイルに直列化してから送信してください。

```bash
curl --cookie 'renop_session=REDACTED' \
  -H 'Content-Type: application/x-protobuf' \
  --data-binary @gpg-key-reference.pb \
  https://packages.example.com/api/auth/profile/gpg
```

成功時は `GpgKeyDto` を含む `201 Created` を返し、監査イベントを記録します。不正な参照やメッセージは `400`、
アカウントごとの鍵数上限 10 件は `409`、曖昧または解決できない参照は `422` です。
本文が上限を超える場合は `413` です。基盤障害を登録成功として扱うことはありません。

## 鍵の関連付けを削除

`DELETE /api/auth/profile/gpg/:fingerprint` に完全な指紋を指定します。変更対象は認証済みアカウントの関連付けだけで、
監査イベントが記録されます。他のアカウントの鍵を削除する対象ユーザー名は受け付けません。
MFA が有効な場合は新しいセキュリティ証明、無効な場合は十分に新しい主認証が必要です。
ブラウザーに結び付けられた証明の手順は[ログインとトークンの安全性](./login-security.md)を参照してください。

## 公開履歴

`GpgReleaseList` は `releases`、`total`、`limit`、`offset` を含みます。`limit` の既定値は 20、範囲は 1～100 です。
`offset` は既定値ゼロで、負値にはできません。任意の `username` にも鍵一覧と同じ管理権限の規則が適用されます。
履歴には `queued`、`validating`、`success`、`failed` が含まれ、隔離中のアップロードだけに限定されません。
各レコードにはリポジトリとパス、状態と失敗理由、署名フラグ、Unix ミリ秒の時刻が含まれます。
保留中の成果物は既存の公開処理と署名検証が成功するまで表示されません。
