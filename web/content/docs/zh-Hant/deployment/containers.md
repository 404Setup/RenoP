---
title: 容器部署
order: 7
category: 部署
description: 使用 Docker、Podman 或 Kubernetes 執行 RenoP
---

# 容器部署

## 執行

Release 構建為 Linux amd64 和 arm64 釋出 `mvnc.pkg.one/oci/renop:<version>` 和 `:latest`。映象複用發行版執行檔，以
UID/GID 65532 執行。

```bash
docker run -d --name renop --restart unless-stopped --stop-timeout 90 \
  -p 3000:3000 -v renop-data:/data mvnc.pkg.one/oci/renop:latest
docker logs renop
```

開啟 `http://localhost:3000`。首次啟動時，若未提供 `RENOP_DEFAULT_ADMIN_PASSWORD`，初始管理員密碼會在日誌中列印一次。使用
Podman 時，將命令中的 `docker` 替換為 `podman`。

macOS 上可通過 Docker Desktop、Podman machine、Colima、OrbStack、Rancher Desktop 或 Apple container 執行 Linux 映象。映象設定了
`RENOP_CONTAINER=1`，即使執行時隱藏常見容器標記，也能識別容器環境。

## 持久化資料

將可寫卷掛載到 `/data`。此目錄儲存 `renop-settings.db`、SQLite 資料庫、索引、軟體包和其他相對儲存路徑。繫結掛載須允許 UID/GID
65532 寫入。在啟用 SELinux 的主機上使用 Podman 時可能需要 `:Z`。請掛載整個目錄，以便 SQLite 建立事務日誌檔案。

`RENOP_SETTINGS_DB` 和 `RENOP_INDEX` 預設指向 `/data` 中的檔案。只讀根檔案系統還需要可寫的 `/tmp`，例如
`--read-only --tmpfs /tmp`。替換容器時保留持久卷，並在升級前備份。

## 升級和退出

檢測到容器後，會停用自動檢查、線上及離線執行檔更新、服務安裝和程式內重啟。請通過容器執行時更新。SIGTERM 會等待 HTTP
請求、後臺任務和資料庫狀態收尾。請預留 90 秒退出時間。

```bash
docker pull mvnc.pkg.one/oci/renop:latest
docker stop --time 90 renop
docker rm renop
docker run -d --name renop --restart unless-stopped --stop-timeout 90 \
  -p 3000:3000 -v renop-data:/data mvnc.pkg.one/oci/renop:latest
```

需要固定部署版本時，使用明確的版本標籤或映象摘要。若配置已經遷移，回滾可能需要恢復對應的備份。

## Kubernetes

使用 SQLite 或本地儲存時，採用單副本、持久卷和 `Recreate` 策略。以下 Deployment 片段假定已有 `renop-data`
PVC。請補充常規後設資料和選擇器。修改埠或啟用應用 TLS 後，應同步調整探針。

```yaml
spec:
  replicas: 1
  strategy:
    type: Recreate
  template:
    spec:
      terminationGracePeriodSeconds: 90
      securityContext:
        runAsNonRoot: true
        runAsUser: 65532
        runAsGroup: 65532
        fsGroup: 65532
      containers:
        - name: renop
          image: mvnc.pkg.one/oci/renop:latest
          ports:
            - containerPort: 3000
          readinessProbe:
            httpGet:
              path: /api/status/hash
              port: 3000
          volumeMounts:
            - name: data
              mountPath: /data
      volumes:
        - name: data
          persistentVolumeClaim:
            claimName: renop-data
```

## 本地構建

使用倉庫指定的 Go 執行時、Node.js 26 以上版本、固定版本的 pnpm 和 protoc。共享原始碼只準備一次，再分別編譯容器架構。Dockerfile
使用
`container-bin/<arch>/renop` 中的二進位制檔案，不下載其他執行檔，也不更換 Go 工具鏈重新編譯。

```powershell
./build.ps1 -PrepareOnly
foreach ($arch in 'amd64', 'arm64') {
    New-Item -ItemType Directory -Path "container-bin/$arch" -Force | Out-Null
    Push-Location "container-bin/$arch"
    try { ../../build.ps1 -Target "linux/$arch" -SkipPreparation -nb }
    finally { Pop-Location }
}
docker buildx build --platform linux/amd64 --load -t renop:local .
```
