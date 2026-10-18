---
title: OAuth 授权服务器
description: 客户端注册、审批、浏览器同意、PKCE 和身份授权撤销。
category: API
order: 90
---

# OAuth 授权服务器

## 配置与审批

此功能与第三方登录分开。管理员在 **OAuth 应用** 中启用服务并配置公开签发方来源地址。
除本机回环开发地址外必须使用 HTTPS，默认关闭。
用户提交名称、说明、HTTPS 网站和隐私政策、精确回调网址以及请求的权限范围。
公共客户端没有密钥；机密客户端仅获取一次密钥，并且只能将其保存在服务端。
注册与元数据修改均须管理员审批。申请中的新回调地址和范围不会生效。
编辑、审批、禁用、删除或轮换密钥会使该应用现有的授权码和访问令牌失效。

| 浏览器操作         | 端点                                                               |
|--------------------|--------------------------------------------------------------------|
| 服务状态           | `GET /api/oauth/status`                                            |
| 自己的应用         | `GET /api/oauth/applications`                                      |
| 注册               | `POST /api/oauth/applications`                                     |
| 提交元数据         | `PUT /api/oauth/applications/{id}`                                 |
| 审批或生命周期操作 | `POST /api/oauth/applications/{id}/actions`                        |
| 准备同意请求       | `GET /api/oauth/authorization`                                     |
| 回答同意请求       | `POST /api/oauth/consent`                                          |
| 自己的授权         | `GET /api/oauth/grants`                                            |
| 撤销授权           | `DELETE /api/oauth/grants/{id}`                                    |
| 管理员设置         | `GET /api/settings/oauth-server`, `PUT /api/settings/oauth-server` |

浏览器操作使用二进制 `application/x-protobuf` 和会话 Cookie，不接受 API 令牌或密码。
启用 MFA 后，应用变更和设置修改使用现有的单次安全验证流程。
审批绑定当前应用修订号，并重新检查审批人的实时权限。

## 协议与同意

发现端点是 `GET /.well-known/oauth-authorization-server`。通过 `GET /oauth/authorize` 发起请求，提供 `response_type=code`、
已注册的 `client_id`、精确的 `redirect_uri`、`scope`、非空且不可预测的 `state`、`code_challenge` 和
`code_challenge_method=S256`。禁止回调片段、通配匹配和重复参数。
浏览器先在本地登录，然后展示已批准的应用、隐私链接、精确目的地址及请求的信息。
同意请求五分钟后过期，绑定该浏览器会话且只能回答一次。拒绝时返回
`error=access_denied`。接收回调后必须核对 `state` 和 `iss`，再接受授权码。

在 `POST /oauth/token` 用表单编码和原始 PKCE 校验值交换两分钟有效的授权码：

```sh
curl --request POST "$RENOP_URL/oauth/token" \
  --data-urlencode "grant_type=authorization_code" \
  --data-urlencode "client_id=$CLIENT_ID" \
  --data-urlencode "code=$CODE" \
  --data-urlencode "redirect_uri=$REDIRECT_URI" \
  --data-urlencode "code_verifier=$CODE_VERIFIER"
```

机密客户端还须采用 `client_secret_basic` 或 `client_secret_post` 认证，不可同时发送两种方式。
访问令牌有效期为十五分钟。`GET /oauth/userinfo` 仅接受其 Bearer 授权头。
成对的 `sub` 因客户端而异。`profile` 仅分享用户名和显示名称；`email` 在可用时分享
已验证的主邮箱。角色、仓库权限、外部服务授权和凭据都不会被分享。
这是 OAuth 授权码服务而非 OpenID Connect：不提供身份令牌、隐式或密码授权、刷新令牌。

## 撤销与边界

`POST /oauth/revoke` 使用表单编码、令牌和相同的客户端认证。未知或已撤销的
令牌也返回成功，不泄露归属。有效授权码重放会撤销该码已签发的访问令牌。
账号安全变更、有效封禁、注销、过期以及应用拥有者被封禁都会使访问失效。
关闭服务或更改签发方同样会撤销旧授权；重新启用不会恢复它们。
公开协议端点允许不携带浏览器凭据的 CORS；浏览器管理接口仍遵循实例来源策略。
每个账号最多注册 32 个应用，实例最多接纳 2,048 个。同意、授权码和令牌记录分别拥有
账号及全局上限、过期清理和有界网络准入。凭据不会写入日志。
