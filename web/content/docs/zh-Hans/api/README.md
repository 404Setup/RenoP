---
title: API 概览
order: 1
category: API 参考
description: 接口路径、凭据、二进制 protobuf 和响应处理
---

# RenoP HTTP API

RenoP 提供管理接口、软件包客户端协议和 OAuth 授权接口，默认本地地址为 `http://localhost:3000`。

先阅读[客户端集成](./client-integration.md)，确定凭据和编码格式，再通过 [API 参考](/api)
查找接口，也可下载 [OpenAPI 规范](/assets/openapi.yaml)。

## 路由结构

| 路由前缀                        | 用途                                         |
|:--------------------------------|:---------------------------------------------|
| `/api/*`                        | 认证、账号、设置、状态与消息等管理 API       |
| `/{repo}/*`                     | 按仓库引擎执行上传、下载与删除               |
| `/{npm-repo}/*`                 | npm packument、tarball、发布、发布标签与搜索 |
| `/index/*` 或 `/{repo}/index/*` | Cargo Sparse Index                           |
| `/v2/*`                         | Docker 与 OCI Distribution v2                |
| `/javadoc/*`                    | 沙箱化 Javadoc 在线预览                      |
| `/cargodoc/*`                   | 沙箱化 Cargodoc 在线预览                     |

## 传输格式与 Protobuf

### 文档与演示规范

每个接口应说明方法和路径、鉴权类型、权限/作用域、请求及响应消息、大小限制、成功/失败状态与持久化影响。
代码块必须声明语言：`http Request`及`http Response`展示报文头，`protobuf`展示模式，
`json Decoded protobuf`展示解码字段，`bash`展示可运行命令。解码后的JSON不是JSON传输协议。
示例不得包含真实凭据或会话Cookie；包生态协议的例外格式应明确说明。
新增安全接口见[登录与令牌安全](./login-security.md)。

基于 schema 的管理 API 使用二进制 protobuf。请求请发送 `Content-Type: application/x-protobuf`。也接受
`application/protobuf` 和 `application/octet-stream`，未指定 Content-Type 时默认采用 protobuf。JSON 请求体
会被拒绝，端点返回 `400` 或 `415` 错误。响应固定使用 `application/x-protobuf`，`Accept` 不会启用 JSON。
请使用与部署版本对应的 `proto/api/v1/api.proto` 消息定义。

控制请求上限仍为 1 MiB，并保留端点的更小限制。protobuf 消息旁的 JSON 示例仅展示解码后的字段，
不表示支持 JSON 传输。仅支持 JSON 的端点、包管理器原生协议、上传二进制部分、健康检查文本与
各端点的错误响应保留各自声明的格式。

管理接口在处理器缓冲请求体前检查大小，也覆盖没有 `Content-Length` 的请求；超限返回 `413`。
法律文档设置保留较大的文档预算。头像、更新包、MMDB 和原始上传分块分别执行自己的上传限制。
Docker Blob 上传以流式方式写入暂存文件；读取或写入失败会丢弃未完成的上传，不会返回成功。

## 认证方式

- **浏览器 Cookie**：使用 HttpOnly 的 `renop_session=<session_id>`，仅限浏览器交互，不支持通过 Header 或 URL 参数传递。
- **Bearer API Token**：在请求头中传入 `Authorization: Bearer <token>`。Token 的实际可用权限受账号自身权限约束，二者取交集。
- **包客户端 Basic Auth**：在请求头中传入 `Authorization: Basic <base64(user:api_token)>`。

Basic Auth 仅适用于包客户端操作，不可用于管理 API。系统不接受在 URL 查询参数或使用 `Authorization: Session` 传递凭据。

## 常用 HTTP 状态码

| 状态码                    | 含义       | 说明                           |
|:--------------------------|:-----------|:-------------------------------|
| `200 OK`                  | 成功       | 请求成功并返回响应正文         |
| `201 Created`             | 已创建     | 资源或上传任务初始化成功       |
| `204 No Content`          | 成功       | 请求成功且无响应正文           |
| `400 Bad Request`         | 请求错误   | 参数或请求正文无效             |
| `401 Unauthorized`        | 未认证     | 缺少认证信息或凭据无效         |
| `403 Forbidden`           | 无权限     | 权限不足或 IP 被临时封禁       |
| `404 Not Found`           | 未找到     | 目标资源不存在                 |
| `409 Conflict`            | 冲突       | 当前状态不允许操作或资源已存在 |
| `429 Too Many Requests`   | 请求过多   | 超出允许的请求速率             |
| `503 Service Unavailable` | 服务不可用 | 服务过载或依赖暂时不可用       |

## API 参考目录

### 开始接入

- [HTTP API 集成](./client-integration.md)

### 身份与安全

- [认证 API](./authentication.md)
- [API Token 与用户](./tokens.md)
- [登录与令牌安全](./login-security.md)
- [OAuth 授权服务器](./oauth-server.md)

### 软件包协议

- [存储与上传 API](./storage.md)
- [Maven 仓库 API](./maven.md)
- [Cargo 仓库 API](./cargo.md)
- [npm 仓库 API](./npm.md)
- [Docker / OCI Registry v2 API](./docker.md)
- [GPG 加密 API](./gpg.md)

### 服务器管理

- [设置 API](./settings.md)
- [状态与遥测 API](./status.md)
- [在线更新 API](./updater.md)
- [全局日志与行为日志](./logs.md)
- [下载统计 API](./statistics.md)
- [速率限制与防护](./rate-limit.md)

### 团队、消息与配额

- [超级团队](./global-teams.md)
- [工单 API](./tickets.md)
- [消息中心 API](./messages.md)
- [流量池与重置卡](./traffic.md)
- [发布配额](./publication-quotas.md)
