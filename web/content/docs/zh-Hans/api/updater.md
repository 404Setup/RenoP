---
title: 在线更新 API
order: 13
category: API 参考
description: 检查新版本、更新通道切换与应用更新接口
---

# 原地更新 API

在线更新包必须来自 RenoP 官方更新站点或 GitHub Release 路径，并严格限定为规范 HTTPS URL 与受信任重定向。
每个 RenoP 可执行文件末尾都嵌入了与 Android APK Signature Scheme v2 同构的签名块。
程序启动和更新都会直接校验程序本体内的签名；原有独立 `.br.sig` 签名文件及人工跳过验签流程已移除。

更新变更操作需要管理员会话或带 `admin:updates` 的 API 令牌。失败响应返回 JSON 与稳定的 `X-Renop-Error-Code` 响应头。
成功响应使用 `proto/api/v1/api.proto` 定义的二进制 protobuf `UpdateState`（`application/x-protobuf`）。

## 读取更新状态

`GET /api/updater/status` 返回 protobuf `UpdateState`，状态为 `idle`、`checking`、`available`、`downloading`、
`ready_to_restart`、`restarting`、`disabled` 或 `error`。
容器环境中状态仍可读取，但变更操作返回 `409` 和 `container_managed`。

## 检查更新通道

`POST /api/updater/check?channel=release|nightly` 返回二进制 `UpdateState`。
可选参数仅对本次请求覆盖通道。SHA-256 在服务端内部校验，不包含在 `UpdateState` 字段中。

## 启动在线安装

`POST /api/updater/install` 在后台执行有界下载、安装包 SHA-256 校验、`.br`/`.zip` 解压与系统架构校验，
随后从程序本体提取签名、核对是否与当前运行程序使用的签名一致，并验证格式、有效期、签名与分块哈希。
成功响应返回二进制 `UpdateState` 快照，不会自动重启进程。

## 安装离线包

`POST /api/updater/upload` 通过 multipart 字段 `file` 或 `package` 接收 `.br` 或 `.zip` 更新包。
大文件请使用 `purpose=updater` 的分片上传接口，并通过 `POST /api/upload/chunked/{upload_id}/complete` 完成上传。
离线包执行与在线更新完全一致的校验流程；签名缺失、无效、过期或与当前程序不一致时返回 `400` 和
`signature_verification_failed`，并立即删除临时文件。

## 重启应用更新

`POST /api/updater/restart` 在替换与启动前再次校验暂存程序与当前程序签名的一致性及有效性，
通过后替换并重启；校验失败则删除暂存程序并拒绝启动。
在 `status: "restarting"` 的二进制 `UpdateState` 返回客户端之前，连接可能会提前断开。

## 稳定错误码

`X-Renop-Error-Code` 可能返回 `forbidden`、`insufficient_space`、`missing_file`、`install_busy`、
`invalid_package`、`incompatible_binary`、`signature_verification_failed`、`package_too_large`、
`package_processing_failed`、`check_failed`、`notification_failed`、`restart_failed` 或 `container_managed`。
