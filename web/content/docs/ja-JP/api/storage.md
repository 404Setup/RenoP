---
title: ストレージとアップロード API
order: 10
category: API リファレンス
description: リポジトリ直接操作と制限付き再開可能アップロード
---

# ストレージとアップロード API

直接ストレージルートは Maven、`files`、管理対象のネイティブリポジトリ用です。npm、Cargo、Docker はネイティブプロトコルを使用します。
変更操作では API Token scope、リポジトリ権限、形式、Maven ドメインポリシーをすべて確認します。

## リポジトリ直接操作

正規パスは `/{repo}/{path...}` です。読み取りは HTTP validator と byte range に対応します。`HIDDEN` は
一覧に出ませんが正確なパスで読めます。`PRIVATE` は認可が必要です。

### ダウンロード

- **要求**: `GET /{repo}/{path}` または `HEAD /{repo}/{path}`
- ローカルにないファイルは有効ミラーから解決し、設定済みポリシーに従ってキャッシュできます。

### アップロード

- **要求**: `PUT /{repo}/{path}`
- **認証**: `repository:publish` を持つ API トークンと現在の書き込み・ドメイン権限。Basic はアカウントのパスワードを拒否します。
- Maven は検証済みドメイン下の有効な座標とメタデータのみ受理します。`files` は安全化した任意パスと
  上書きを許可します。

### 削除

- **要求**: `DELETE /{repo}/{path}`
- **認証**: `repository:delete` を持つ API Token または許可された資格情報と、現在の削除権限。

## 分割再開可能アップロード

メタデータは protobuf、各 part は生バイナリです。サーバーが最終保存先を所有し、part サイズと session 数を
制限し、放棄された一時ファイルを削除します。

### 初期化

- **パス**: `POST /api/upload/chunked/`
- **Content-Type**: バイナリの `ChunkedUploadInitRequest` を `application/x-protobuf` で送信します。JSON は受け付けません。
- `purpose` は `storage` または `updater`。storage の `path` はリポジトリ名から始めます。

以下は復号後のフィールド例であり、JSON リクエストではありません。成功時は `upload_id`、`chunk_size`、
`chunk_count`、`purpose` を含むバイナリの `ChunkedUploadInitResponse` が返ります。

```json
{
  "purpose": "storage",
  "filename": "app-1.0.0.jar",
  "size": 524288000,
  "path": "releases/com/example/app/1.0.0/app-1.0.0.jar",
  "generate_checksums": true,
  "chunk_size": 4194304,
  "gpg_signature_expected": false
}
```

### part のアップロード

- **パス**: `PUT /api/upload/chunked/{upload_id}/{index}`
- **Content-Type**: `application/octet-stream`。
- part は並列送信できます。受理済み index の再送は冪等で、長さが違う part は拒否されます。

### 完了または中止

- **完了**: `POST /api/upload/chunked/{upload_id}/complete`
- **中止**: `DELETE /api/upload/chunked/{upload_id}`
- 完了処理は 1 件だけ成功し、全 part と権限を再確認してリポジトリゲート経由で確定します。

成功時はバイナリの `ChunkedUploadCompleteResponse` が返ります。以下は復号後のフィールド例です。
中止時は `204 No Content` が返ります。

```json
{
  "status": "created",
  "message": "",
  "path": "releases/com/example/app/1.0.0/app-1.0.0.jar",
  "release_id": ""
}
```

Maven で GPG が必須の場合、隔離中は `release_id` を含む `202 Accepted` になることがあります。

`purpose=updater` では、検証済み候補に対してリポジトリパスなしの `ready_to_restart` が返ります。実行ファイルの署名が
欠落・無効・期限切れ、または現行バイナリと不一致の場合は `400` と `signature_verification_failed` を返して拒否します。
状態は `GET /api/updater/status` で確認でき、詳細は [アップデータ API](./updater.md) を参照してください。

## 管理対象ネイティブリソース API

APK、apt、Conan、Conda/Conda native、rpm/yum の公開リソースを管理する JSON API です。変更にはブラウザー Cookie
セッションが必要です。クライアントは引き続きネイティブパスを使用し、Token のリポジトリ scope と現在のリソース権限の両方を確認します。

| 操作     | エンドポイント                                                          | 用途                                                                                     |
|----------|-------------------------------------------------------------------------|------------------------------------------------------------------------------------------|
| `GET`    | `/api/native/repositories/{repo}/resources`                             | リソース一覧。`name` で詳細を選び、`limit` は1–100、`offset` は最大10000です。           |
| `POST`   | `/api/native/repositories/{repo}/resources`                             | `{"name":"example"}` でリソースを登録します。リポジトリの公開権限が必要です。            |
| `PUT`    | `/api/native/repositories/{repo}/resources`                             | `name`、`description`、公開 `signing_key` を更新します。L3 が必要です。                  |
| `DELETE` | `/api/native/repositories/{repo}/resources`                             | `name` で指定した空のリソースを解除します。L4 が必要で、審査待ちは許可されません。       |
| `PUT`    | `/api/native/repositories/{repo}/resources/members`                     | `name`、`username`、`level`（0–4、削除は-1）を指定します。最後の L4 所有者は保持します。 |
| `GET`    | `/api/native/repositories/{repo}/resources/key?name={name}`             | 公開者の公開鍵を取得します。未公開リソースの可視性制限も適用します。                     |
| `GET`    | `/api/native/repositories/{repo}/resources/users?name={name}&q={query}` | L3 権限編集用に、閲覧可能なユーザー名を最大8件検索します。                               |

`new_packages` は最初の公開、`every_version` は各バージョンを審査します。`202` のファイルは署名完了または審査を待って非公開です。審査には
`X-RenoP-Review-ID` が返ります。ファイル名はメタデータと一致する必要があり、生成インデックスはアップロードできません。APK と
RPM は設定した公開鍵による署名検証が必須です。Conan は `scripts/conan/sign.py` の署名マニフェストを必要とします。APT
はリポジトリインデックスを署名し、Conda は追加の分離署名を要求しません。[リポジトリ設定](/docs/configuration/repositories)
を参照してください。

APT の送信時には制御用と本体用の TAR 全体、圧縮末尾、ar 内の項目境界を検証します。制御用は展開後 64 MiB、
4,096 項目までで、制御ファイルは 1 MiB に制限します。本体は展開後 8 GiB、100,000 項目までです。本体の後にある
有効な追加 ar 項目は引き続き利用できます。Conda の旧形式 bzip2 TAR も末尾まで検証します。`.conda` には形式 2 の
`metadata.json`、情報用 TAR、本体 TAR が一つずつ必要です。ZIP の全項目を読み切り、検査値を確認します。
ZIP 内は階層のない 16 項目まで、項目の総量は 8 GiB までです。情報用 TAR は 64 MiB、4,096 項目、本体と旧形式
TAR は 8 GiB、100,000 項目に制限します。APK の署名用・制御用 gzip TAR 断片は独立したまま扱いますが、最後の
本体には完全な TAR と正しい gzip 末尾が必要です。制御用は 64 MiB、4,096 項目、本体は 8 GiB、100,000 項目まで
です。TAR の後にはゼロ埋めだけを許可し、隠れた連結 TAR は拒否します。これらの公開前検証は署名検証の代わりではありません。

RPM の受け入れではメタデータのヘッダーだけでなく、制限付き CPIO ペイロード全体を読みます。`070701`、`070702`、`07070X` に対応し、
省略形式のファイル番号とハードリンク、CPIO チェックサム、必須の `TRAILER!!!` または省略形式の終端を検証します。
非圧縮、gzip、bzip2、XZ、旧 LZMA、Zstandard のペイロードは展開後 8 GiB、項目数 `100000` 以下です。辞書容量は 64 MiB 以下に制限します。
終端後にはゼロ埋めだけを許可します。旧 LZMA にはチェックサムがなく、形式確認はネイティブ署名や元のペイロードのダイジェスト検証を置き換えません。
