---
title: 下載統計 API
order: 14
category: API 參考
description: 有界下載計數、分層查詢、儲存庫控制及 API Token 要求
---

# 下載統計 API

RenoP 對成功的軟體包下載進行聚合，不為每次請求單獨儲存資料庫記錄。計數包含下載次數、邏輯位元組數與最後
更新時間。使用者歸屬繫結賬號的不可變 ID，因此修改使用者名稱不會拆分歷史資料。

Maven、npm、Cargo 與 Docker 儲存庫預設啟用統計。非結構化 `files` 引擎需要手動啟用。校驗和、分離簽名、Maven
後設資料及 Javadoc 伴隨請求不會計入。`HEAD`、`304`、失敗請求及非起始分段請求不會計入。Docker 在返回
Manifest 時記錄一次拉取，不按每個 Blob 重複計數。

## 賬號查詢

`GET /api/statistics` 返回 API Token 所屬賬號的統計。`GET /api/statistics/users/:username` 使用相同的賬號
邊界。查詢其他賬號必須使用系統管理員 Token。

兩個介面均要求攜帶 `statistics:read` 許可權的 Bearer API Token。
查詢時會自動刷寫記憶體中的待寫入計數，確保返回最新、完整的下載統計資料。

## 系統查詢

`GET /api/statistics/system` 要求系統管理員賬號及 `admin:statistics` 許可權。支援按 `user`、`repository`、
`namespace`、`package` 或 `version` 分組。賬號介面支援除 `user` 外的全部分組。

可選精確篩選項為 `username`（僅 system）、`repository`、`format`、`namespace`、`package` 與 `version`。
分頁使用 1 至 100 的 `limit` 和從零開始、最大為 1,000,000 的 `offset`。每頁還返回完整篩選結果的
`count`、`bytes`，以及分組記錄總數。

## 儲存庫控制

管理員通過 `GET /api/settings/repositories/download-statistics` 查詢有效開關，通過
`PUT /api/settings/repositories/:name/download-statistics` 修改單個儲存庫。JSON 請求體為
`{"enabled": true}` 或 `{"enabled": false}`。

`DELETE /api/settings/repositories/:name/download-statistics` 會永久清除已儲存和待寫入計數。對於 Docker，
還會重置映象頁面顯示的相容拉取計數。刪除儲存庫時會自動清除其統計資料。

完整響應結構與引數限制見 `web/assets/openapi.yaml`。
