---
title: 系統服務管理
order: 1
category: 部署
description: 使用 --install 與 --uninstall 註冊系統守護程序與開機自啟
---

# 系統服務管理

RenoP 二進位制內建了對主流作業系統的服務管理能力，可以通過命令列直接將其註冊為後臺常駐的系統服務，無需編寫額外的配置檔案。

## 常用命令

```bash
# Register and start as a system service
./renop --install

# Configure a local Caddy reverse proxy
./renop --install-caddy --hostname renop.example.com

# Stop and remove the system service
./renop --uninstall

# View CLI help
./renop --help
```

執行 `--install` 時，程式會將執行檔的當前絕對路徑以及所在目錄作為服務的工作目錄進行登記。因此，建議在固定的安裝目錄（如
`/opt/renop` 或 `C:\Program Files\RenoP`）下執行該命令。

## 各作業系統平臺支援

| 作業系統                  | 服務管理器            | 安裝與管理機制                                                                                 |
|:--------------------------|:----------------------|:-----------------------------------------------------------------------------------------------|
| **Windows**               | Windows Service (SCM) | 註冊為名為 `RenoP` 的 Windows 服務，自啟動型別設為自動，可通過 `services.msc` 或 `sc.exe` 管理 |
| **Linux (systemd)**       | systemd               | 生成 `/etc/systemd/system/renop.service` 單元檔案並執行 `systemctl enable --now renop`         |
| **Linux (OpenRC)**        | OpenRC                | 生成 `/etc/init.d/renop` 啟動指令碼並執行 `rc-update add renop default`                        |
| **macOS**                 | launchd               | 生成 `/Library/LaunchDaemons/one.pkg.renop.plist` 並載入執行                                   |
| **BSD (FreeBSD/OpenBSD)** | rc.d                  | 生成 `/etc/rc.d/renop` 或 `/usr/local/etc/rc.d/renop` 服務指令碼                               |

## 日常服務運維

### Linux (systemd)

```bash
systemctl status renop    # Check service status
systemctl restart renop   # Restart service
journalctl -u renop -f    # Tail real-time logs
```

### Windows (PowerShell)

```powershell
Get-Service RenoP         # Check service status
Restart-Service RenoP     # Restart service
```
