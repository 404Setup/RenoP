---
title: 狀態與遙測 API
order: 9
category: API 參考
description: 公開健康檢查、執行時指標、歷史快照與受保護診斷
---

# 狀態與遙測 API

標明的響應使用 protobuf。健康檢查與例項狀態公開可讀。記憶體診斷要求管理員許可權，並且程序啟動時已啟用
`server.debug_mode`。

基於 schema 的狀態介面返回二進位制 protobuf。`Accept: application/json` 不會改變響應格式。請將響應儲存到檔案，再使用對應版本
schema 中的 `InstanceStatus` 解碼。下方示例展示解碼後的邏輯值。健康檢查文本與效能分析下載保留原有格式。

```sh
curl --fail -H "Accept: application/x-protobuf" -o instance-status.pb http://localhost:3000/api/status/instance
```

## 健康檢查與前端雜湊

- **健康檢查**：`GET /api/status/health`，程序正常服務時返回 `"UP"`。
- **前端雜湊**：`GET /api/status/hash`，返回用於檢測 UI 是否需要重新載入的嵌入資源雜湊。

## 當前例項狀態

- **路徑**：`GET /api/status/instance`
- **格式**：protobuf `InstanceStatus`。
- **內容**：版本、執行時間、RSS/VSS、磁碟、goroutine、CPU、失敗次數、除錯狀態與更新狀態。

### 解碼示例

```json
{
  "version": "1.0.0",
  "uptime": 86400,
  "used_memory": 33554432,
  "vss_memory": 268435456,
  "renop_used_disk": 5242880000,
  "disk_used": 107374182400,
  "disk_total": 536870912000,
  "used_threads": 24,
  "logical_cores": 16,
  "failures_count": 0,
  "debug_mode": false
}
```

## 歷史快照與診斷

- **歷史快照**：`GET /api/status/snapshots`，返回包含時間、記憶體、goroutine、開啟檔案數與 VSS 的
  `StatusSnapshotList`。
- **Heap profile**：`GET /api/debug/memory/heap`（`?gc=0` 跳過預設的預先 GC）。
- **Allocation profile**：`GET /api/debug/memory/allocs`。
- **Goroutine profile**：`GET /api/debug/memory/goroutine`。
- **Runtime breakdown**：`GET /api/debug/memory/runtime`（`?gc=1` 先執行 GC）。

```json
{
  "snapshots": [
    {
      "timestamp": 1787731200000,
      "used_memory": 33554432,
      "used_threads": 24,
      "open_files": 18,
      "vss_memory": 268435456
    }
  ]
}
```

二進位制 pprof 可使用 `go tool pprof` 或 Speedscope 開啟。程序啟動時未啟用除錯模式，即使管理員呼叫診斷
介面也會返回 `403`。
