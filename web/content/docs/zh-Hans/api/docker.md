---
title: Docker / OCI Registry v2 API
order: 6
category: API 参考
description: OCI Distribution v2 与 Docker Registry v2 接口
---

# Docker / OCI Registry v2 API

RenoP 实现 OCI Distribution Spec v2 与 Docker Registry v2 规范。

容器镜像是显式资源。请求推送凭据前，必须通过 `POST /api/docker/repositories/:repo/images` 或仓库页面创建
镜像。Blob 与 Manifest 接口不会隐式创建镜像。私有镜像不出现在未授权目录中，读取 Manifest 与关联 Blob
要求 L0-L4 成员权限或管理员权限。

规范化名称已在本地或适用的已启用上游镜像中存在时，创建返回 `409 Conflict`。无法确定上游结果时不会占用
名称，并返回 `503 Service Unavailable`。

管理 API 失败时返回对应错误体与 `X-Renop-Error-Code` 响应头。
OCI Distribution 端点则严格遵循规范要求的 `errors` 结构。

镜像详情页支持展示 Markdown 说明文档。L3/L4 镜像成员或管理员可通过
`PUT /api/docker/repositories/{repo}/images?image={name}` 更新镜像描述（上限 512 KiB）。

## 版本检查

- **路径**：`GET /v2/` 或 `HEAD /v2/`
- **响应**：
    - `200 OK`，并带有 `Docker-Distribution-API-Version: registry/2.0`。
    - 需要认证时返回 `401 Unauthorized`，并带有
      `Www-Authenticate: Bearer realm="http://.../v2/token",service="renop"`。

---

## Bearer Token 认证

- **路径**：`GET /v2/token` 或 `GET /v2/auth`
- **用途**：将 Basic Auth 凭据换取短期 Docker Token。API Token 拉取需要 `repository:read`，推送需要
  `repository:publish`，删除需要 `repository:delete`。每个动作还会独立检查镜像可见性与 L0-L4 权限。

---

## 目录与标签

### 镜像列表

- **路径**：`GET /v2/_catalog`
- **JSON**：`{"repositories": ["my-org/my-app"]}`

### 标签列表

- **路径**：`GET /v2/:name/tags/list`
- **JSON**：`{"name": "my-org/my-app", "tags": ["latest", "1.0.0"]}`

---

## Manifest 操作

- **获取**：`GET /v2/:name/manifests/:reference`
- **发布**：`PUT /v2/:name/manifests/:reference`（要求镜像已创建且权限不低于 L1）
- **删除**：`DELETE /v2/:name/manifests/:reference`

Manifest JSON 上限为 4 MiB。本地上传、镜像源响应以及已持久化的 Disk/S3 对象使用同一限制。超限内容会在解析或
缓存前被拒绝。
持久化或返回前，系统还会验证声明的 SHA-256 摘要与 JSON 原始字节完全一致。

Manifest 必须包含 `schemaVersion: 2`、`config` 描述符和 `layers` 数组；索引必须包含 `manifests` 数组。
每个描述符必须声明媒体类型、非负的字节大小及规范的 SHA-256 摘要。允许空数组，未知的配置或层媒体类型作为
不透明数据保留。可选的 `subject` 描述符使用同样的校验；空配置 OCI 制品还必须声明 `artifactType`。
Manifest 专用的 `Content-Type` 必须与正文一致，允许字符集参数。无效内容会在配额准入、存储或发布审核前被拒绝。

被引用的 Blob 必须同时存在于存储和数据库中、关联到目标镜像，且实际字节数与声明一致。索引引用的子项必须已在
该镜像中发布，其存储 JSON、媒体类型、大小和摘要必须一致。嵌套引用最多检查 32 层，去重后的 Manifest JSON
总量限制为 64 MiB。批准发布审核时会重新执行这些检查。缺失内容返回 `MANIFEST_BLOB_UNKNOWN`，元数据不一致
返回 `MANIFEST_INVALID`，两者均使用 HTTP 400。批准失败时审核仍保持待处理状态。有效的 `subject` 可以引用
尚未上传的 Manifest。
每次校验最多处理 100,000 个不重复的 Blob 和 Manifest 引用。

Blob 挂载必须同时具备来源镜像的当前读取权限，以及凭证对来源的读取范围和目标授权。Docker Bearer 令牌还必须
授予来源的 `pull`；仅有目标推送权限不能挂载来源数据。API 令牌的读取授权会按当前设置重新校验。
只有目标存储中已存在 Blob 且元数据一致时才返回 201。跨独立存储仓库挂载时，如果目标尚无 Blob，会返回 202 和
普通上传会话，不会创建无实际内容的引用。来源或目标存储不一致时会安全拒绝操作。

---

## Blob 操作

- **检查**：`HEAD /v2/:name/blobs/:digest`
- **下载**：`GET /v2/:name/blobs/:digest`
- **开始上传**：`POST /v2/:name/blobs/uploads/`（支持 `?mount=<digest>&from=<other_repo>`）
- **追加分块**：`PATCH /v2/:name/blobs/uploads/:uuid`
- **完成上传**：`PUT /v2/:name/blobs/uploads/:uuid?digest=sha256:...`

## 资源锁定

管理员和仓库版主通过 `PUT /api/docker/repositories/{repo}/locks?image={name}` 设置手动锁定，通过
`DELETE /api/docker/repositories/{repo}/locks?image={name}` 解除。两种操作都需要有效的浏览器会话 Cookie，API Token
不能管理锁定。请求使用已存在的不可变清单摘要。`version` 为空时锁定整个镜像。

```json
{"version":"sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef","mode":"read","reason":"trojan"}
```

类型为 `write` 和 `read`。公开原因为 `hold`、`prohibited`、`expired`、`trojan`、`abuse`、`dmca`、`reup`、`squatting` 和
`quality`。读取锁定也会禁止写入：只有管理员、仓库版主、所有者和协作者（包括
L0）可以查看元数据，任何人都不能从该镜像下载或挂载层与配置内容。目录、搜索、标签分页、个人主页和团队资源遵守相同的可见性规则。

摘要锁定覆盖所有标签别名，以及多架构索引引用的子清单和 blob。记录的引用在重启后保留，直到解除来源锁定。检查响应通过 `locks`、
`inherited`、`moderator`、`member` 和 `version_locked` 字段显示公开状态，不公开操作人员身份。解除手动锁定不会移除系统锁定或继承的限制。每次锁定最多处理
8,192 个摘要和 64 MiB 清单元数据。无效或超限的引用图返回 `400`，保留原有锁定。

锁定后的修改返回 `423` 和 `X-Renop-Error-Code: resource_locked`，包括标签改指向、发布审核通过、镜像锁定后的团队修改，以及存在版本锁定时的整镜像删除或废弃。删除或替换共享
blob 时，还会检查同仓库其他镜像的锁定。已冻结的镜像内容不会被刷新或替换。
