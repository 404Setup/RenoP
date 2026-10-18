---
title: 快速开始
order: 3
category: 快速开始
description: 首次启动、管理员初始化、健康检查与存储库创建
---

# 快速开始

## 启动服务

首次启动时，RenoP 会在数据库中创建 `admin` 系统超级管理员。建议显式设置密码：

```bash
# Linux / macOS
RENOP_DEFAULT_ADMIN_PASSWORD='your-admin-password' ./renop

# Windows (PowerShell)
$env:RENOP_DEFAULT_ADMIN_PASSWORD='your-admin-password'
.\renop.exe
```

未设置时，RenoP 会生成随机密码并只在 stdout 输出一次。应立即保存，然后打开 `http://localhost:3000`。
服务默认监听 `0.0.0.0:3000`。生产环境应使用 TLS 或可信反向代理。

## 创建存储库

全新安装的存储库列表为空。以管理员身份登录，在仓库管理中逐个显式创建存储库。
配置客户端之前，先确定名称、协议、可见性、存储和发布策略。
`releases`、`snapshots` 和 `private` 只是名称示例，不会自动创建对应路径。
Maven、npm、Cargo、Docker、Conan、Conda、APK、apt、rpm/yum 和 `files` 均采用这一创建流程。

存储库定义保存在应用数据库中。只有数据库尚无已提交的存储库设置时，才会导入现有 `repositories.yaml`，
然后将其归档。主动保存的空列表在重启后仍为空。编辑已归档的 YAML 不会改变运行配置。

Docker 镜像与 npm 软件包必须先从对应
存储库页面预留，客户端才能推送。Cargo 名称仅在上游名称检查成功后创建。Maven 发布还要求账号菜单中已有验证通过的域。

## 健康检查

```bash
curl -s http://localhost:3000/api/status/health
# Output: "UP"
```

protobuf 运行时指标位于 `/api/status/instance`。健康检查只说明进程正在响应。接收生产流量前，应通过一次真实的
认证操作验证数据库与存储。

## 重要环境变量

| 变量                           | 默认值              | 用途                               |
|:-------------------------------|:--------------------|:-----------------------------------|
| `RENOP_SETTINGS_DB`            | `renop-settings.db` | 主配置文件路径                     |
| `RENOP_REPOSITORIES`           | `repositories.yaml` | 旧配置导入路径，数据库初始化后忽略 |
| `RENOP_INDEX`                  | `index.json`        | 持久化文件索引快照路径             |
| `RENOP_DEFAULT_ADMIN_PASSWORD` | 首次生成            | `admin` 不存在时的初始密码         |

账号、会话、团队、API Token、行为日志与消息属于数据库数据，没有对应 YAML 路径变量。

## 后续步骤

- [配置概览](../configuration/overview.md) — TLS、数据库、代理、文档预览与更新器
- [存储库与镜像](../configuration/repositories.md) — 引擎、可见性、上游、迁移与 S3
- [Maven 与 Gradle](../guides/maven-client.md) — 验证发布域并配置 JVM 客户端
- [Cargo 存储库](../guides/cargo-registry.md) — 创建 Cargo 存储库并发布 crate
- [Docker 存储库](../guides/docker-registry.md) — 推送前创建镜像并配置 Docker 或 Podman
- [npm 存储库](../guides/npm-registry.md) — 预留软件包并配置 npm 兼容客户端
