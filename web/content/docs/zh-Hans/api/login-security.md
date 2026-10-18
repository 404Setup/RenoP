---
title: 登录与令牌安全
order: 23
category: API 参考
description: 会话环境绑定、异地登录确认、常用地址与独立令牌 IP 白名单
---

# 登录与令牌安全

## 浏览器会话环境

浏览器会话绑定显示语言、语言列表、User-Agent 和可信代理提取的客户端 IP。任一改变都会撤销会话，
尝试排入安全提醒邮件，返回 `401 SESSION_ENVIRONMENT_CHANGED`。语言头分别为
`X-Renop-Display-Language` 和 `X-Renop-Languages`，跳转时由环境 Cookie 保留。

## 异地登录确认

凭据及必需的 MFA 验证通过后，陌生或高风险地址会触发 `LOGIN_APPROVAL_REQUIRED`，不会创建会话。
安全邮件链接包含单次有效的挑战，打开页面不会自动批准；用户必须选择允许或拒绝。
邮件入队失败返回 `503 LOGIN_APPROVAL_DELIVERY_FAILED`，不会绕过拦截。

| 方法和路径                                           | 鉴权                 | protobuf 消息及结果                                                         |
|:-----------------------------------------------------|:---------------------|:----------------------------------------------------------------------------|
| `POST /api/auth/login-approval`                      | 邮件中的单次挑战     | `LoginApprovalRequest`，上限 4 KiB；`204` 成功、`400` 无效/过期、`429` 限流 |
| `GET /api/auth/profile/login-security`               | 当前账号浏览器会话   | `LoginSecurityStatus`；`200`、`401`、`503`                                  |
| `GET /api/auth/profile/login-security?account=alice` | 系统管理员浏览器会话 | 相同响应；普通用户查看其他账号返回 `403`                                    |

```json Decoded protobuf approval request
{"account":"alice","challenge":"<43-character-base64url-secret>","allow":true}
```

允许后仅信任相同语言、客户端和 IP 环境 30 天，仍需密码/MFA；拒绝后阻止该环境 24 小时。
未决定的挑战 30 分钟过期。常用地址需至少三个不同日期的成功登录，允许多个 IP，90 天不用会过期。
远距离地址、附近但不同运营商的地址仍是陌生地址。代理、VPN、机房、滥用、蜜罐、病毒、钓鱼等标签阻止学习。
只有系统管理员可见精确坐标、代理观察和基于安全常用地址推断的位置候选。
这些候选不是代理背后的真实 IP，也不证明用户的物理位置。

## 独立 API Token 白名单

`GET` 和 `PUT /api/auth/profile/api-tokens/:id/ip-policy` 仅允许令牌所有者的浏览器会话。
消息为 `APITokenIPPolicy`；PUT 上限 32 KiB、最多 128 条规则。
不存在返回 `404`，无效规则返回 `400`，无权限返回 `403`，所需查询/持久化不可用返回 `503`。

```http Request
PUT /api/auth/profile/api-tokens/<token-id>/ip-policy HTTP/1.1
Content-Type: application/x-protobuf
Accept: application/x-protobuf

<binary APITokenIPPolicy>
```

```json Decoded protobuf policy
{"enabled":true,"common_nearby":false,"rules":[{"kind":"range","value":"127.0.0.1-127.1.1.1"},{"kind":"cidr","value":"127.0.0.1/16"},{"kind":"country","value":"DE"},{"kind":"asn","value":"AS15169"},{"kind":"geo","latitude":48.14,"longitude":11.58,"radius_km":50}]}
```

规则为 OR：`ip`、`cidr`、`range`、国家 ISO 代码 `country`、`region`、`city`、`district`、`asn`、`geo`。
地理名称必须匹配 IP 数据库字段，缺失字段不授予访问权限。`common_nearby` 允许安全 IP 在常用地址 100 km 内，
缺少坐标时需城市/省区匹配。启用但没有规则会拒绝全部 IP，精确 IP/CIDR/范围不依赖地理服务。
Bearer、包协议 Basic 和 Docker 派生凭据统一执行策略；Docker 会重查令牌权限、禁用、过期、轮换及白名单。
拒绝为 `403 API_TOKEN_IP_DENIED`。密码不得放在 Docker 令牌接口的 URL 查询参数中。

## 注销和日志清理

`GET /api/auth/profile/retirement` 返回 `AccountRetirementPlan`；DELETE 接受不超过 1 KiB 的
`AccountRetirementRequest`，确认字符串必须为用户名。两者仅允许账号所有者的浏览器会话。
`409` 返回阻止注销的 protobuf 计划，成功为 `204`。
欧洲 IP 分类触发立即移除保留邮箱所有权、私有安全状态、相关审计及账号流量记录；公开墓碑和产物历史保留。
IP 分类不能代替居住地证明或运营方对删除权的审核。备份和外部服务的数据留存由部署方处理。
管理员数据库清理支持超过 30 天的审计、活动、系统及流量扣除日志，保留近期记录和普通注销保护期，报告部分失败。

## OAuth 扩展

配置支持有界的服务商特定 JSON `perms`、可选 POST/Bearer `logout_url` 及 `reuse_authorization`。
浏览器 end-session URL 不等同于服务端登出 URL。OIDC 可尝试 `prompt=none`，失败最多一次以新 state/PKCE
交互回退；不能强制第三方跳过所要求的授权确认。
`POST /api/auth/oauth/:provider/logout` 仅接受当前匹配服务商的 Cookie 会话，先撤销本地会话，返回
`LogoutResponse` 或没有外部证明时的 `204`。
`POST /api/auth/oauth/:provider/disconnect` 与删除个人资料绑定都保留最后登录方式保护；断开连接不是服务商全局撤销。
