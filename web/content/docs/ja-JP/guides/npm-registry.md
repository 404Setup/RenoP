---
title: npm レジストリ
order: 4
category: ガイド
description: パッケージを予約し、npm、pnpm、Yarn、Bun から RenoP を利用する
---

# npm レジストリガイド

`npm` 形式のリポジトリを作成し、公開前にリポジトリ画面から各パッケージを予約します。RenoP はクライアント
による暗黙の名前作成を許可しません。例ではリポジトリ `javascript` とパッケージ `@example/library` を使います。

## クライアント設定

リポジトリの読み取り・公開権限（スコープ）を持つ有効期限付き API トークンを作成します。ライフサイクルやチーム管理のスコープ
は自動化に必要な場合のみ追加してください。専用レジストリではプロジェクトまたはユーザーの `.npmrc` に記述します。

```ini
registry=https://packages.example.com/javascript/
//packages.example.com/javascript/:_authToken=${RENOP_NPM_TOKEN}
always-auth=true
```

特定スコープのみを RenoP に向ける場合は、既定レジストリを維持してスコープを個別に設定します。

```ini
@example:registry=https://packages.example.com/javascript/
//packages.example.com/javascript/:_authToken=${RENOP_NPM_TOKEN}
always-auth=true
```

信頼済みのローカル開発環境以外では HTTPS を使用してください。npm の自動化と Basic のパスワード欄には
API トークンを使います。Basic はアカウントのパスワードを拒否します。

## パッケージの準備と公開

予約名と `package.json` の `name` は完全一致が必要です。バージョンは SemVer で、公開成功後は変更できません。

```json
{
  "name": "@example/library",
  "version": "1.0.0",
  "description": "Example library",
  "publishConfig": {
    "registry": "https://packages.example.com/javascript/"
  }
}
```

互換クライアントから公開・インストールできます。

```bash
npm publish
npm install @example/library
pnpm add @example/library
yarn add @example/library
bun add @example/library
```

RenoP はサイズ制限付き gzip 圧縮 tarball を検証し、`package/package.json` と要求の一致を確認し、npm 互換の SHA-1
と SHA-512 の整合性（integrity）を計算します。すべての検証に成功した後のみアーカイブを確定します。

どちらの公開審査方針でもパッケージ作成申請は `202 Accepted` を返し、承認されるまで名前は予約されません。
`new_packages` では承認後の `npm publish` は通常どおり実行されます。`every_version` では各 publish も審査対象となり、
承認されるまで packument や tarball 配布経路には現れません。リポジトリ審査者またはシステム管理者が不変の
マニフェスト、配布タグ、tarball をまとめて審査します。

## 可視性とパッケージチーム

公開パッケージはリポジトリの公開範囲に従います。非公開パッケージはスコープ付き名（`@scope/...`）が必須で、明示的なメンバーまたは
管理者のみがアクセスできます。L0 は読み取り、L1 は公開、L2 はバージョンとメタデータ、L3 はチーム管理、L4
は所有権です。最後の L4 所有者を失う削除・降格は拒否されます。

既存 RenoP アカウントをパッケージ画面から招待します。招待はメッセージセンターの永続アクションです。ミラー
パッケージにはローカルチームがなく、上流の出所を表示し、常に読み取り専用です。

## Dist-tag、非推奨化、公開取消

標準 npm コマンドで配布タグと非推奨メタデータを管理します。

```bash
npm dist-tag add @example/library@1.0.0 stable
npm deprecate @example/library@1.0.0 "Use version 2"
npm unpublish @example/library@1.0.0
```

公開取消はバージョンを tombstone 化して tarball を削除しますが、番号は再利用できません。パッケージ削除は全
バージョンを tombstone 化し、名前の予約を維持します。

## 上流ミラー

npm リポジトリは順序付き上流レジストリをプロキシできます。完全名と `@scope/*` で対象を制限します。RenoP
は packument サイズを制限し、同時更新を統合し、tarball URL をローカル URL に置換し、上流から消えた
バージョンをローカル catalog から除外します。ミラーで発見したパッケージにはローカル公開できません。

## リソースのロック

パッケージとバージョンのページに、翻訳された公開のロック理由を表示します。管理者と対象リポジトリの審査者は
これらのページで手動ロックを管理できます。書き込みロックは変更を停止し、読み取りロックはメタデータの閲覧を
管理担当者と現在の協力者に限定して、すべてのファイル取得を禁止します。手動ロックを解除してもシステムの制限は残ります。

ロック済みバージョンは関連するタグを保持し、パッケージ全体のライフサイクル変更を禁止します。既存タグがロック済みの
バージョンを指す場合は、別のタグで新しいバージョンを公開してください。ミラー更新はロック済みの保存内容を保持します。
エンドポイントと応答コードは [npm API](/api/npm) を参照してください。

移動前のパッケージ応答やロック更新の応答は破棄し、別のパッケージページを上書きしません。
