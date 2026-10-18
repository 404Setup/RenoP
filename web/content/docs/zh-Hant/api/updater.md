---
title: 線上更新 API
order: 13
category: API 參考
description: 檢查新版本、更新通道切換與應用更新介面
---

# 原地更新 API

線上更新套件必須來自 RenoP 官方更新站點或 GitHub Release 路徑，並嚴格限定為規範 HTTPS URL 與受信任重新導向。
每個 RenoP 執行檔末尾皆嵌入與 Android APK Signature Scheme v2 同構的簽章區塊。
程式啟動與更新皆直接驗證程式本體內的簽章；原有獨立 `.br.sig` 簽章檔與人工略過驗證流程已移除。

更新變更操作需要管理員工作階段或帶 `admin:updates` 的 API 權杖。失敗回應傳回 JSON 與穩定的 `X-Renop-Error-Code` 標頭。
成功回應使用 `proto/api/v1/api.proto` 定義的二進位 protobuf `UpdateState`（`application/x-protobuf`）。

## 讀取更新狀態

`GET /api/updater/status` 傳回 protobuf `UpdateState`，狀態為 `idle`、`checking`、`available`、`downloading`、
`ready_to_restart`、`restarting`、`disabled` 或 `error`。
容器環境中狀態仍可讀取，但變更操作傳回 `409` 與 `container_managed`。

## 檢查更新通道

`POST /api/updater/check?channel=release|nightly` 傳回二進位 `UpdateState`。
選填參數僅對本次請求覆寫通道。SHA-256 在伺服器內部驗證，不包含於 `UpdateState` 欄位中。

## 啟動線上安裝

`POST /api/updater/install` 於背景執行有界下載、安裝套件 SHA-256 驗證、`.br`/`.zip` 解壓與系統架構驗證，
隨後從程式本體提取簽章、核對是否與目前執行程式使用的簽章一致，並驗證格式、有效期、簽章與分塊雜湊。
成功回應傳回二進位 `UpdateState` 快照，不會自動重新啟動處理序。

## 安裝離線套件

`POST /api/updater/upload` 透過 multipart 欄位 `file` 或 `package` 接收 `.br` 或 `.zip` 更新套件。
大檔案請使用 `purpose=updater` 的分片上傳介面，並透過 `POST /api/upload/chunked/{upload_id}/complete` 完成上傳。
離線套件執行與線上更新完全一致的驗證流程；簽章缺失、無效、過期或與目前程式不一致時傳回 `400` 與
`signature_verification_failed`，並立即刪除暫存檔案。

## 重新啟動套用更新

`POST /api/updater/restart` 於取代與啟動前再次驗證暫存程式與目前程式簽章的一致性及有效性，
通過後取代並重新啟動；驗證失敗則刪除暫存程式並拒絕啟動。
在 `status: "restarting"` 的二進位 `UpdateState` 傳回用戶端之前，連線可能會提前中斷。

## 穩定錯誤碼

`X-Renop-Error-Code` 可能傳回 `forbidden`、`insufficient_space`、`missing_file`、`install_busy`、
`invalid_package`、`incompatible_binary`、`signature_verification_failed`、`package_too_large`、
`package_processing_failed`、`check_failed`、`notification_failed`、`restart_failed` 或 `container_managed`。
