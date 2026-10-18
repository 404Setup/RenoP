---
title: npm 倉庫
order: 4
category: 指南
description: 預留軟體包，並通過 npm、pnpm、Yarn 或 Bun 使用 RenoP
---

# npm 倉庫指南

先建立格式為 `npm` 的倉庫，再從倉庫頁面預留每個軟體包，然後才可釋出。RenoP 不允許客戶端在釋出時
隱式建立軟體包名稱。以下示例使用 `javascript` 倉庫和 `@example/library` 軟體包。

## 配置客戶端

建立具有倉庫讀取與釋出許可權的可過期 API Token。只有自動化流程確實需要時，才授予軟體包生命週期或團隊
管理許可權。若此倉庫用於全部軟體包，可在專案或使用者級 `.npmrc` 中寫入：

```ini
registry=https://packages.example.com/javascript/
//packages.example.com/javascript/:_authToken=${RENOP_NPM_TOKEN}
always-auth=true
```

若只需將一個作用域交給 RenoP，請保留預設倉庫並單獨配置該作用域：

```ini
@example:registry=https://packages.example.com/javascript/
//packages.example.com/javascript/:_authToken=${RENOP_NPM_TOKEN}
always-auth=true
```

除受信任的本機開發網路外，應始終使用 HTTPS。npm 自動化及 Basic 密碼欄位使用 API Token；Basic 不接受帳號密碼。

## 準備併發布軟體包

預留名稱必須與 `package.json` 中的 `name` 完全一致。版本必須符合語義化版本規範，成功釋出後不可修改。

```json
{
  "name": "@example/library",
  "version": "1.0.0",
  "description": "Example library",
  "publishConfig": {
    "registry": "https://packages.example.com/javascript/"
  }
}
```

可通過任意相容客戶端釋出和安裝：

```bash
npm publish
npm install @example/library
pnpm add @example/library
yarn add @example/library
bun add @example/library
```

RenoP 會驗證大小受限的 gzip tarball，確認 `package/package.json` 與請求一致，計算 npm 相容的 SHA-1 與 SHA-512
完整性值，並且只在全部驗證通過後提交歸檔。

啟用任一發布稽核策略後，建立軟體包會返回 `202 Accepted`，且批准前不會佔用名稱。`new_packages` 模式下，
後續 `npm publish` 正常執行。`every_version` 模式還會將每次釋出送審，批准前不會出現在 packument 與 tarball
路由中。倉庫版主或系統管理員會一併稽核不可變 manifest、dist-tag 與 tarball。

## 可見性與軟體包團隊

公開軟體包遵循倉庫可見性。私有軟體包必須使用作用域，並要求明確的軟體包成員關係或管理員許可權。L0 可讀取，
L1 可釋出版本，L2 可管理版本與後設資料，L3 可管理軟體包團隊，L4 擁有軟體包。移除或降級成員時，不得使軟體包
失去最後一位 L4 所有者。

可在軟體包頁面邀請已有 RenoP 賬號。邀請是通知中心中的持久操作。映象軟體包不設本地團隊，前端會標明其上游
來源，並且始終只讀。

## 釋出標籤、棄用與取消釋出

使用標準 npm 命令管理釋出標籤和棄用後設資料：

```bash
npm dist-tag add @example/library@1.0.0 stable
npm deprecate @example/library@1.0.0 "Use version 2"
npm unpublish @example/library@1.0.0
```

取消釋出會為版本建立墓碑並刪除 tarball，但版本號不可複用。刪除軟體包會為全部版本建立墓碑，並繼續保留軟體包名稱。

## 上游映象

npm 倉庫可按順序代理上游倉庫。可用精確軟體包名稱和 `@scope/*` 規則約束映象範圍。RenoP 會限制 packument
大小、合併併發重新整理、將上游 tarball 地址替換為本地地址，並從本地目錄移除上游已刪除的版本。通過映象發現的軟體包
不能接受本地推送。

## 資源鎖定

包與版本頁面顯示本地化的公開鎖定原因，管理員和對應倉庫的版主可在頁面中管理人工鎖定。
禁止寫入會凍結修改。禁止讀取還會將後設資料限制為工作人員和當前協作者可見，並禁止所有檔案下載。
移除人工鎖定不會解除仍有效的系統限制。

鎖定的版本會保留關聯標籤，並阻止整個包的生命週期操作。如果現有標籤指向鎖定版本，
釋出其他版本時需使用獨立標籤。映象重新整理會保留被鎖定的已儲存內容。
介面和響應碼見 [npm API](/api/npm)。

頁面跳轉後會丟棄舊的包資料及鎖定重新整理響應，避免覆蓋新包的頁面狀態。
