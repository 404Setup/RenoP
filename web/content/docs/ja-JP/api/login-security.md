---
title: ログインとトークンの安全性
order: 23
category: API リファレンス
description: セッション環境、異常ログイン確認、トークン別 IP 許可ルール
---

# ログインとトークンの安全性

## ブラウザーセッションの環境

表示言語、言語リスト、User-Agent と信頼済みプロキシから取得した IP をセッションに結び付けます。
`X-Renop-Display-Language` と `X-Renop-Languages` は言語設定を送り、Cookie はリダイレクト中も保持します。
変更時はセッションを失効させて通知メールを試み、`401 SESSION_ENVIRONMENT_CHANGED` を返します。
これらの値や IP 位置情報は、機器や人物が本物である証明にはなりません。

## 異常ログインの確認

資格情報と必須 MFA の検証後、新しい場所や危険な場所では `LOGIN_APPROVAL_REQUIRED` で拒否します。
メールの URL フラグメントに単回利用の 256 ビット乱数が入ります。ページを開くだけでは承認されず、
許可か拒否の選択が必要です。メール登録失敗時は `503 LOGIN_APPROVAL_DELIVERY_FAILED` を返し、セッションを発行しません。

| メソッドとパス                                       | 認証                         | メッセージと制限                                   |
|:-----------------------------------------------------|:-----------------------------|:---------------------------------------------------|
| `POST /api/auth/login-approval`                      | メールの一回限りのチャレンジ | `LoginApprovalRequest`、4 KiB；`204`、`400`、`429` |
| `GET /api/auth/profile/login-security`               | 本人のブラウザーセッション   | `LoginSecurityStatus`；`200`、`401`、`503`         |
| `GET /api/auth/profile/login-security?account=alice` | システム管理者               | 同じ応答；他人の情報は権限なしで `403`             |

```json Decoded protobuf approval request
{"account":"alice","challenge":"<43-character-base64url-secret>","allow":true}
```

表示言語、言語リスト、User-Agent、信頼済みプロキシから抽出した IP をセッションに結び付けます。
変更時はセッションを失効させ、メール送信を試み、`401 SESSION_ENVIRONMENT_CHANGED` を返します。
異常ログインでは資格情報と MFA の検証後、メール確認が完了するまでセッションを発行しません。
許可は同じ環境のみ 30 日、拒否は 24 時間、チャレンジは 30 分で期限切れです。
メール登録失敗時は `503 LOGIN_APPROVAL_DELIVERY_FAILED` で拒否します。

異なる 3 日の成功ログインで通常の住所となり、90 日未使用で失効します。遠方や別通信事業者は未知と判断します。
プロキシ、VPN、データセンター、悪用などの IP は学習しません。座標と推定位置候補は管理者専用です。
これらは物理的な所在地やプロキシ背後の実際の IP を証明しません。

## API トークンの IP 許可リスト

`GET` と `PUT /api/auth/profile/api-tokens/:id/ip-policy` はトークン所有者のブラウザーセッションが必要です。
`APITokenIPPolicy` の PUT は 32 KiB、128 ルールまでです。所有トークンがなければ `404`、無効ルールは `400`、
権限不足は `403`、必要な位置検索や保存が利用不可なら `503` を返します。

```http Request
PUT /api/auth/profile/api-tokens/<token-id>/ip-policy HTTP/1.1
Content-Type: application/x-protobuf
Accept: application/x-protobuf

<binary APITokenIPPolicy>
```

```json Decoded protobuf policy
{"enabled":true,"common_nearby":false,"rules":[{"kind":"range","value":"127.0.0.1-127.1.1.1"},{"kind":"cidr","value":"127.0.0.1/16"},{"kind":"country","value":"DE"},{"kind":"asn","value":"AS15169"},{"kind":"geo","latitude":48.14,"longitude":11.58,"radius_km":50}]}
```

OR ルールは `ip`、`cidr`、`range`、ISO 国コード `country`、`region`、`city`、`district`、`asn`、`geo` に対応します。
`common_nearby` は安全な通常住所から 100 km、座標がなければ同じ市・地域を許可します。
不足フィールドは許可を与えず、有効な空のルールはすべて拒否します。Bearer、パッケージ Basic、Docker 派生資格情報に
同じ制限を適用し、拒否は `403 API_TOKEN_IP_DENIED` です。Docker は失効・更新も再確認します。

位置名は設定されたサービスのフィールドと一致する必要があります。精確 IP、CIDR、範囲は位置サービスなしでも動作します。
Docker は現行のスコープ、対象、無効化、期限、ローテーション、IP ポリシーを再確認します。

## 退会とログの削除

`GET /api/auth/profile/retirement` は `AccountRetirementPlan`、DELETE は `AccountRetirementRequest`（1 KiB）です。
本人のセッションとユーザー名による確認が必要です。拒否 `409` は計画を返し、成功は `204` です。
欧州 IP 分類で関連する私的情報・ログを直ちに削除しますが、公開履歴と墓標は残します。
バックアップと外部サービスのデータは運営者の責任です。管理者の DB 清掃は 30 日より古いログを含み、部分失敗を報告します。

通常の退会の保護期間と最近のログは保持します。IP の欧州分類は居住地の証明や削除権の法的審査に代わるものではありません。

## サービス側の拡張

OAuth の `perms`、`logout_url`、`reuse_authorization` はサービス側の対応が必要です。OIDC は `prompt=none` の後に
最大一回だけ対話的に再試行し、同意の要否はサービスが決定します。
`POST /api/auth/oauth/:provider/logout` は対応する Cookie セッション専用で、`LogoutResponse`、または外部証明なしで `204`
を返します。
`POST /api/auth/oauth/:provider/disconnect` も Cookie セッションが必要です。
ローカル失効を先に実施し、接続解除では最後のログイン手段を保護します。解除はサービス全体のトークン失効ではありません。
サーバーの POST/Bearer 登出 URL とブラウザーの end-session URL は交換できません。
対話的な再試行は新しい state/PKCE と元の同意ゲートを使い、署名付き失効・backchannel の検証を維持します。
