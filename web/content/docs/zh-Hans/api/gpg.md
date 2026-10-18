---
title: GPG 加密 API
order: 11
category: API 参考
description: OpenPGP 公钥管理与签名验证状态
---

# GPG 加密 API

这些个人资料路由要求浏览器 Cookie 会话，不接受 Basic 凭据或 API Token。
请求和成功响应使用二进制 Protobuf（`application/x-protobuf`），不使用 JSON。
按 `proto/api/v1/api.proto` 编码消息；下方模式只说明字段，不是可直接发送的文本正文。
控制请求正文最多 1 MiB。公钥和发布历史读取设置 `Cache-Control: no-store`。

## 接口

| 方法与路径                                  | 成功状态         | 消息或效果                             |
|:--------------------------------------------|:-----------------|:---------------------------------------|
| `GET /api/auth/profile/gpg`                 | `200 OK`         | `GpgKeyList`                           |
| `POST /api/auth/profile/gpg`                | `201 Created`    | `GpgKeyReferenceRequest` → `GpgKeyDto` |
| `DELETE /api/auth/profile/gpg/:fingerprint` | `204 No Content` | 删除当前用户的公钥关联                 |
| `GET /api/auth/profile/gpg/releases`        | `200 OK`         | `GpgReleaseList`                       |

## 查询已注册公钥

`GpgKeyList.keys` 包含 `GpgKeyDto`，字段为 `fingerprint`、`key_id`、`primary_identity`、`key_created_at`、
`key_expires_at`、`added_at` 和 `refreshed_at`。时间使用 Unix 毫秒；无到期时间时为零。
省略查询参数 `username` 时读取当前账号。读取其他账号要求实时有效的管理权限；
普通账号会收到 `403 Forbidden`，不能查看其他用户的公钥或发布历史。

## 注册公钥引用

提交公钥 ID 或完整指纹，而不是上传 ASCII Armor 公钥文本。RenoP 通过已配置的 HTTPS 公钥服务器
或已验证缓存解析公钥。私钥不会进入 RenoP。建议使用完整指纹，避免公钥 ID 歧义。

```protobuf
message GpgKeyReferenceRequest {
  string key_id = 1;
}
```

发送前将该消息序列化为二进制文件：

```bash
curl --cookie 'renop_session=REDACTED' \
  -H 'Content-Type: application/x-protobuf' \
  --data-binary @gpg-key-reference.pb \
  https://packages.example.com/api/auth/profile/gpg
```

成功返回 `201 Created` 和 `GpgKeyDto`，并记录审计事件。无效引用或损坏消息返回 `400`；
账号最多十把公钥，达到上限返回 `409`；存在歧义或无法解析的引用返回 `422`。
正文超限返回 `413`。基础设施故障不会被报告为注册成功。

## 删除公钥关联

在 `DELETE /api/auth/profile/gpg/:fingerprint` 中使用完整指纹。该操作只修改当前认证账号的关联，
并记录审计事件；不能通过目标用户名删除其他账号的公钥。
启用 MFA 时需要新的安全证明，未启用时需要足够近期的主认证。
浏览器绑定证明流程见[登录与令牌安全](./login-security.md)。

## 发布历史

`GpgReleaseList` 包含 `releases`、`total`、`limit` 和 `offset`。`limit` 默认 20，限制在 1～100；
`offset` 默认零，不允许负数。可选 `username` 参数遵循与公钥读取相同的管理权限规则。
历史包含 `queued`、`validating`、`success` 和 `failed`，不限于当前隔离中的上传。
每条记录包含存储库与路径、状态与失败原因、签名标记及 Unix 毫秒时间。
待处理制品在现有发布检查和签名检查成功前保持不可见。
