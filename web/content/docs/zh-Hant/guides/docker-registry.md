---
title: Docker 與 OCI 倉庫
order: 3
category: 指南
description: 建立映象並使用 Docker、Podman、containerd 或 nerdctl 連線 RenoP
---

# Docker 與 OCI 倉庫指南

先建立格式為 `docker` 的倉庫，再在推送前建立每個目標映象。示例使用倉庫 `containers` 與映象
`team/service`，完整 Registry 名稱為 `containers/team/service`。

## 登入與傳輸

```bash
docker login localhost:3000
# Username: admin
# Password: <your_password_or_API_token>
```

建議使用專用 API Token：拉取使用 `repository:read`，推送使用 `repository:publish`，遠端刪除使用
`repository:delete`，通過管理 API 建立映象使用 `package:create`，管理協作者使用 `team:manage`。短期 Docker
Token 只包含許可權/目標限制與映象當前 L0-L4 策略共同允許的動作。

生產環境應使用 HTTPS。僅本地 HTTP 測試時配置：

```json
{
  "insecure-registries": ["localhost:3000"]
}
```

修改 `daemon.json` 後需重啟 Docker daemon。Podman 與 containerd 具有對應的 Registry 信任設定。

## 建立、標記與推送

開啟 `containers`，建立 `team/service` 並選擇公開或私有。私有映象不會隱式授予 L0，應從團隊面板新增只讀
使用者或協作者。名稱路徑段必須使用小寫。

本地或適用的已啟用上游中存在同名映象時，建立會被拒絕。上游檢查無法確定時也不會佔用名稱。映象發現得到的
上游映象保持只讀。

```bash
# Tag local image
docker tag service:latest localhost:3000/containers/team/service:1.0.0

# Push image to RenoP
docker push localhost:3000/containers/team/service:1.0.0
```

映象建立前，RenoP 不會授予推送動作，也不會開始 Blob 上傳或接受 Manifest。管理請求失敗後可直接重試，無需
重新登入或重開瀏覽器視窗。

啟用任一稽核策略後，建立映象會返回 `202 Accepted`，且批准前不會佔用名稱。`new_packages` 模式下，後續推送
正常執行。`every_version` 模式還會將每次 Manifest 推送送審，並返回稽核 ID。批准前，Manifest 與標籤不會出現
在拉取、標籤列表和目錄響應中。批准時重新檢查釋出者與引用 Blob，再以原子事務釋出標籤。拒絕只丟棄虛擬
Manifest，不影響共享 Blob 或已有標籤。映象源匯入不進入稽核流程。

## 拉取與執行

```bash
# Pull image
docker pull localhost:3000/containers/team/service:1.0.0

# Run container
docker run -d -p 8080:8080 localhost:3000/containers/team/service:1.0.0
```

公開映象可匿名讀取。私有映象要求 L0-L4 成員或管理員。Blob 許可權按映象隔離，知道其他映象的 Digest 不會獲得
訪問許可權。

## OCI 行為

- **多架構**：Manifest List 與 OCI Index 可引用 amd64、arm64 等平臺。
- **分塊上傳**：支援可恢復 POST/PATCH/PUT 與有界臨時儲存。
- **跨倉庫掛載**：要求源映象讀取許可權與已預建立目標映象寫入許可權。
- **刪除**：同時要求 Token 能力與映象/倉庫授權。
- **映象**：流式獲取並記錄上游來源，禁止向映象製品推送。

映象頁面顯示本地化的公開鎖定原因。工作人員可鎖定整個映象或不可變的清單摘要，摘要鎖定覆蓋標籤別名及引用的多架構內容。寫入鎖定禁止修改。讀取鎖定僅向工作人員和協作者保留後設資料，禁止任何人下載或掛載。系統鎖定和繼承的鎖定需要從其來源解除。鎖定修改後的頁面重新整理若遇到已離開的頁面，會丟棄過期結果。
