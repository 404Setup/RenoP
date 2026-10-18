---
title: インプレースアップデーター API
order: 13
category: API リファレンス
description: 更新確認、オンラインおよびオフラインインストール、再起動
---

# インプレース更新 API

オンラインパッケージは正規 HTTPS URL と信頼できるリダイレクトを通じて、公式 RenoP 更新ホストまたは GitHub
リリースパスから取得する必要があります。各 RenoP 実行ファイルの末尾には Android APK Signature Scheme v2
方式の署名ブロックが埋め込まれており、起動時および更新時に実行ファイル本体から直接検証されます。
分離された `.br.sig` ファイルや手動承認によるバイパスは廃止されました。

変更操作には管理者セッションまたは `admin:updates` 付き API トークンが必要です。失敗時は JSON と
`X-Renop-Error-Code` ヘッダーを返し、成功時は `application/x-protobuf` の `UpdateState` を返します
（`proto/api/v1/api.proto`）。

## 状態の取得

`GET /api/updater/status` は `UpdateState` を返します。状態は `idle`、`checking`、`available`、`downloading`、
`ready_to_restart`、`restarting`、`disabled`、`error` のいずれかです。コンテナ環境では変更操作は `409` と
`container_managed` を返します。

## 更新チャネルの確認

`POST /api/updater/check?channel=release|nightly` はバイナリ `UpdateState` を返します。クエリでチャネルを一時的に
指定できます。

## オンラインインストールの開始

`POST /api/updater/install` はダウンロード、SHA-256 検証、`.br`/`.zip` 展開、OS・アーキテクチャ確認、埋め込み
署名の抽出、現行実行ファイルの署名との一致確認、形式・有効期限・署名・ハッシュ検証をバックグラウンドで実行します。

## オフラインパッケージのインストール

`POST /api/updater/upload` は multipart フィールド `file` または `package` で `.br` / `.zip` を受け付けます。
大容量ファイルは `purpose=updater` の分割アップロード API と `POST /api/upload/chunked/{upload_id}/complete` を
使用します。オフラインパッケージもオンラインと同じ検証を行い、署名欠落・無効・期限切れ・不一致の場合は `400` と
`signature_verification_failed` を返して一時ファイルを削除します。

## 再起動

`POST /api/updater/restart` は準備済みの実行ファイルを再度現行バイナリの署名と照合・検証し、成功時のみ適用して
再起動します。検証に失敗した場合はファイルを削除し、起動を拒否します。

## 安定エラーコード

`X-Renop-Error-Code` には `forbidden`、`insufficient_space`、`missing_file`、`install_busy`、
`invalid_package`、`incompatible_binary`、`signature_verification_failed`、`package_too_large`、
`package_processing_failed`、`check_failed`、`notification_failed`、`restart_failed`、`container_managed` が
返されます。
