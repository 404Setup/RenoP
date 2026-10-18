---
title: Systemdienstverwaltung
order: 1
category: Bereitstellung
description: RenoP mit --install und --uninstall als nativen Systemdienst registrieren
---

# Systemdienstverwaltung

RenoP enthält native Befehle zur Dienstverwaltung des Betriebssystems. Damit kann es ohne zusätzliche Wrapper
als automatisch startender Hintergrunddienst registriert werden.

## Befehle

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

`--install` speichert den absoluten Programmpfad und legt dessen Verzeichnis als Arbeitsverzeichnis fest.
Führen Sie den Befehl daher in Ihrem dauerhaften Installationsverzeichnis aus, etwa `/opt/renop`
oder `C:\Program Files\RenoP`.

## Unterstützte Plattformen

| Betriebssystem            | Dienstverwaltung      | Einzelheiten                                                                              |
|:--------------------------|:----------------------|:------------------------------------------------------------------------------------------|
| **Windows**               | Windows Service (SCM) | Registriert den Dienst `RenoP` mit automatischem Start; Verwaltung über `services.msc`    |
| **Linux (systemd)**       | systemd               | Erstellt `/etc/systemd/system/renop.service` und führt `systemctl enable --now renop` aus |
| **Linux (OpenRC)**        | OpenRC                | Erstellt `/etc/init.d/renop` und führt `rc-update add renop default` aus                  |
| **macOS**                 | launchd               | Erstellt und lädt `/Library/LaunchDaemons/one.pkg.renop.plist`                            |
| **BSD (FreeBSD/OpenBSD)** | rc.d                  | Erzeugt rc.d-Dienstskripte                                                                |

## Betrieb des Dienstes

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
