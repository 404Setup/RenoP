---
title: Administración de servicios del sistema
order: 1
category: Despliegue
description: Registra RenoP como servicio nativo mediante --install y --uninstall
---

# Administración de servicios del sistema

RenoP incorpora comandos nativos de administración de servicios del sistema operativo. Permiten registrarlo como
servicio en segundo plano con inicio automático sin recurrir a envoltorios de terceros.

## Comandos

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

`--install` guarda la ruta absoluta del ejecutable y usa su carpeta como directorio de trabajo. Ejecútalo desde el
directorio permanente del despliegue, por ejemplo `/opt/renop` o `C:\Program Files\RenoP`.

## Plataformas compatibles

| Sistema operativo         | Gestor de servicios    | Detalles                                                                          |
|:--------------------------|:-----------------------|:----------------------------------------------------------------------------------|
| **Windows**               | Servicio Windows (SCM) | Registra `RenoP` con inicio automático; se administra desde `services.msc`        |
| **Linux (systemd)**       | systemd                | Crea `/etc/systemd/system/renop.service` y ejecuta `systemctl enable --now renop` |
| **Linux (OpenRC)**        | OpenRC                 | Crea `/etc/init.d/renop` y ejecuta `rc-update add renop default`                  |
| **macOS**                 | launchd                | Crea y carga `/Library/LaunchDaemons/one.pkg.renop.plist`                         |
| **BSD (FreeBSD/OpenBSD)** | rc.d                   | Genera scripts de servicio rc.d                                                   |

## Operaciones del servicio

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
