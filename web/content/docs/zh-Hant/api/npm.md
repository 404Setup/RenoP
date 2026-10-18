---
title: npm 倉庫 API
order: 7
category: API 參考
description: npm 軟體包後設資料、釋出、tarball、釋出標籤、團隊與管理介面
---

# npm 倉庫 API

每個格式為 `npm` 的倉庫都在 `/{repo}/` 下提供相容 npm 的 JSON 倉庫。在首次釋出前，必須通過管理 API
或 Web 介面預留軟體包名稱。

## 倉庫發現與身份

- **可用性**：`GET /{repo}/-/ping`
- **當前賬號**：`GET /{repo}/-/whoami`
- **搜尋**：`GET /{repo}/-/v1/search?text={query}&size={limit}&from={offset}`

協議錯誤使用包含穩定 `error` 與 `reason` 欄位的 JSON：

```json
{
  "error": "not_found",
  "reason": "npm package was not found"
}
```

## 軟體包後設資料與 tarball

- **完整或精簡 packument**：`GET /{repo}/{package}`
- **tarball**：`GET /{repo}/{package}/-/{name}-{version}.tgz`
- **釋出或編輯後設資料**：`PUT /{repo}/{package}`

作用域軟體包名稱可編碼為單個路徑引數，例如 `%40example%2Flibrary`。packument 響應支援 ETag 與 Last-Modified
條件請求。請求 `application/vnd.npm.install-v1+json` 的客戶端會收到大小受限的精簡後設資料。私有響應禁止共享快取。

每次釋出僅支援包含一個語義化版本及一個 Base64 編碼的 tarball 附件。
壓縮 tarball 限制為 64 MiB，解壓限制為 512 MiB，`package.json` 上限為 2 MiB。
服務端執行嚴格的歸檔完整性校驗，校驗通過後製品方可正式入庫釋出。

## 釋出標籤與生命週期

- **列出標籤**：`GET /{repo}/-/package/{package}/dist-tags`
- **設定標籤**：`PUT /{repo}/-/package/{package}/dist-tags/{tag}`
- **刪除標籤**：`DELETE /{repo}/-/package/{package}/dist-tags/{tag}`
- **按修訂號更新後設資料或取消釋出**：`PUT /{repo}/{package}/-rev/{revision}`
- **按修訂號刪除軟體包**：`DELETE /{repo}/{package}/-rev/{revision}`

軟體包版本具備不可變性。取消釋出或刪除後將永久廢棄該版本號，不可重新上傳同名版本。
修訂號衝突時返回 `409 Conflict`，客戶端需重新獲取最新後設資料後重試。

## 瀏覽器管理 API

同源管理介面使用 JSON，失敗時通過穩定的 `X-Renop-Error-Code` 響應頭報告錯誤型別。

- `GET /api/npm/repositories/{repo}/packages`
- `POST /api/npm/repositories/{repo}/packages`
- `PUT /api/npm/repositories/{repo}/packages?package={package}`
- `DELETE /api/npm/repositories/{repo}/packages?package={package}`
- `DELETE /api/npm/repositories/{repo}/versions?package={package}&version={version}`
- `GET /api/npm/repositories/{repo}/owners?package={package}`
- `POST /api/npm/repositories/{repo}/owners?package={package}`
- `PUT /api/npm/repositories/{repo}/owners/{user}?package={package}`
- `DELETE /api/npm/repositories/{repo}/owners/{user}?package={package}`
- `GET /api/npm/repositories/{repo}/users/search?package={package}&q={query}`
- `POST /api/npm/repositories/{repo}/invitations/{id}/{accept|reject}`

目錄響應通過 `limit` 與 `offset` 分頁。`limit` 範圍為 1 至 100。呼叫者沒有軟體包成員關係或管理員許可權時，
私有軟體包不會出現。團隊詳情只返回給 L3/L4 成員和管理員。

軟體包詳情響應會從選定的已釋出版本中返回大小受限的 README、作者、貢獻者、維護者、許可證、執行環境、
關鍵詞與專案連結後設資料。瀏覽器通過元素與 URL 白名單渲染 README Markdown，不會啟用軟體包提供的 HTML
或不安全連結。

## 認證與授權

npm 用戶端可將 API Token 填入 Basic 密碼欄位，或用作 `_authToken`。Basic 不接受帳號密碼。Bearer API Token
許可權會與賬號當前許可權和可選的精確倉庫、軟體包或團隊目標取交集。釋出仍要求軟體包已存在且使用者至少為 L1。
後設資料與取消釋出需要 L2，團隊變更需要 L3，所有權與軟體包刪除需要 L4。

## 資源鎖定

管理員和此倉庫的版主使用有效的瀏覽器會話 Cookie 管理鎖定：

- `PUT /api/npm/repositories/{repo}/locks?package={package}`
- `DELETE /api/npm/repositories/{repo}/locks?package={package}`

```json
{"version":"1.2.3","mode":"read","reason":"trojan"}
```

省略 `version` 或使用 `""` 可鎖定整個包。模式為 `write` 和 `read`。本地化公開顯示的原因包括
`hold`、`prohibited`、`expired`、`trojan`、`abuse`、`dmca`、`reup`、`squatting` 和 `quality`。
DELETE 接受 `{"version":"1.2.3"}`，僅移除指定的人工鎖定，系統鎖定仍獨立生效。
API 令牌不能管理鎖定。包和版本的詳細資訊會公開顯示 `locks` 記錄。

兩種模式均凍結修改。禁止讀取還會將後設資料的可見範圍限制為管理員、倉庫版主、所有者和協作者，
包括 L0 成員與繫結的全域性團隊成員。所有人均無法下載檔案。
其他訪問者無法在完整或精簡 packument、搜尋、使用者資料和團隊資源中看到受限版本及其標籤。
經過過濾的後設資料會停用快取，也不會返回過期的 `304`。

版本鎖定還會凍結關聯的 dist-tag 修改，並阻止整個包的歸檔、永久棄用和刪除。
完整 packument 可以重複包含未修改的鎖定後設資料。使用不會移動鎖定版本標籤的新標籤時，仍可釋出其他版本。
任何鎖定都會停止上游 packument 的整體替換。受影響的已快取 tarball 不會過期或重新獲取。
存在鎖定時，倉庫不可重新配置或刪除。

被拒絕的修改返回 `423` 及 `X-Renop-Error-Code: resource_locked`。被拒絕的讀取返回 `404`。
