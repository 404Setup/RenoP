---
title: Gestão de serviços do sistema
order: 1
category: Implementação
description: A registar RenoP como um serviço nativo do sistema utilizando --install e --uninstall
---

# Gestão de serviços do sistema

RenoP inclui comandos nativos de gestão de serviços do sistema
operativo, permitindo que seja registado como um serviço em
segundo plano de arranque automático sem wrappers de terceiros.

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

A execução de `--install` regista o caminho absoluto para o
binário e define o seu diretório como o diretório de trabalho.
Execute este comando dentro do seu diretório de implementação
permanente (por exemplo, `/opt/renop` ou
`C:\Program Files\RenoP` ).

## Suporte à plataforma

| Sistema operativo         | Gestor de Serviços    | Detalhes                                                                                            |
|:--------------------------|:----------------------|:----------------------------------------------------------------------------------------------------|
| **Janelas**               | Serviço Windows (SCM) | Regista como serviço `RenoP` com o tipo de início Automático; gerenciável através de `services.msc` |
| **Linux (sistemad)**      | sistema               | Cria `/etc/systemd/system/renop.service` e executa `systemctl enable --now renop`                   |
| **Linux (OpenRC)**        | OpenRC                | Cria `/etc/init.d/renop` e executa `rc-update add renop default`                                    |
| **macOS**                 | lançamento            | Cria e carrega `/Library/LaunchDaemons/one.pkg.renop.plist`                                         |
| **BSD (FreeBSD/OpenBSD)** | rc.d                  | Gera scripts de serviço rc.d                                                                        |

## Operações de assistência

### Linux (sistema)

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
