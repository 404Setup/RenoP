---
title: 시스템 서비스 관리
order: 1
category: 배포
description: --install과 --uninstall로 RenoP를 네이티브 시스템 서비스에 등록
---

# 시스템 서비스 관리

RenoP는 운영체제 기본 서비스 관리 명령을 내장하므로 외부 래퍼 없이 자동 시작 백그라운드 서비스로 등록할 수 있습니다.

## 명령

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

`--install`은 실행 파일의 절대 경로를 기록하고 해당 디렉터리를 작업 디렉터리로 지정합니다.
`/opt/renop`, `C:\Program Files\RenoP` 같은 영구 배포 디렉터리에서 실행하세요.

## 지원 플랫폼

| 운영체제                  | 서비스 관리자         | 설명                                                                            |
|:--------------------------|:----------------------|:--------------------------------------------------------------------------------|
| **Windows**               | Windows Service (SCM) | 자동 시작 `RenoP` 서비스로 등록; `services.msc`에서 관리                        |
| **Linux (systemd)**       | systemd               | `/etc/systemd/system/renop.service` 생성 및 `systemctl enable --now renop` 실행 |
| **Linux (OpenRC)**        | OpenRC                | `/etc/init.d/renop` 생성 및 `rc-update add renop default` 실행                  |
| **macOS**                 | launchd               | `/Library/LaunchDaemons/one.pkg.renop.plist` 생성·로드                          |
| **BSD (FreeBSD/OpenBSD)** | rc.d                  | rc.d 서비스 스크립트 생성                                                       |

## 서비스 작업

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
