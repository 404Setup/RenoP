---
title: Reverse Proxy einrichten
order: 2
category: Bereitstellung
description: Nginx und Caddy für TLS-Terminierung und Streaming konfigurieren
---

# Reverse Proxy einrichten

Ein Reverse Proxy kann HTTPS terminieren und Anfragen an RenoP weiterleiten. Die folgenden Beispiele für Nginx und Caddy
erhalten Streaming-Uploads. Weitergeleitete Client-IP-Header nur von konfigurierten Proxyadressen akzeptieren.

## Nginx-Konfiguration

Passen Sie für das Streaming großer Artefakte und Docker-Image-Layer Puffer und Größenlimits für Anfragen an:

```nginx
server {
    listen 80;
    server_name renop.example.com;
    return 301 https://$host$request_uri;
}

server {
    listen 443 ssl http2;
    server_name renop.example.com;

    ssl_certificate     /etc/ssl/certs/renop.example.com.crt;
    ssl_certificate_key /etc/ssl/private/renop.example.com.key;

    # Allow large artifact uploads
    client_max_body_size 0;

    location / {
        proxy_pass http://127.0.0.1:3000;
        proxy_http_version 1.1;

        proxy_set_header Host $http_host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;

        # Disable buffering for real-time streaming
        proxy_request_buffering off;
        proxy_buffering off;

        proxy_read_timeout 600s;
        proxy_send_timeout 600s;
    }
}
```

## Caddy-Konfiguration

```caddy
renop.example.com {
    reverse_proxy 127.0.0.1:3000 {
        flush_interval -1
    }
}
```

### Automatische Installation

Führen Sie den Installer im Installationsverzeichnis von RenoP aus. Er ermittelt übliche Caddyfile-Pfade und prüft
die neue Site mit dem Caddy-Programm. Anschließend aktualisiert er Caddyfile und Einstellungsdatenbank mit Rollback
bei Fehlern und lädt Caddy neu. RenoPs `renop-settings.db` wird auf den gewählten öffentlichen Hostnamen,
einen Loopback-Listener und durch Caddy verwaltetes TLS abgestimmt.

```bash
./renop --install-caddy --hostname renop.example.com

# Explicit paths or offline preparation
./renop --install-caddy --hostname renop.example.com \
  --caddyfile /etc/caddy/Caddyfile \
  --settings-db /opt/renop/renop-settings.db \
  --skip-reload
```

Starten Sie RenoP nach erfolgreichem Abschluss neu. Lassen Sie `--skip-reload` im normalen Betrieb weg.
Bei der Offlinevorbereitung wird die Caddy-Prüfung bewusst übersprungen, wenn kein Caddy-Programm gefunden wird.

## Vertrauenskonfiguration in RenoP

Konfigurieren Sie vertrauenswürdige Proxys in den über `renop-settings.db` gespeicherten Einstellungen,
damit Ratenlimits und Auditprotokolle die tatsächlichen Client-IP-Adressen verwenden:

```yaml
server:
  domains:
    - "renop.example.com"
  trusted_proxies:
    - "127.0.0.1"
    - "10.0.0.0/8"
  cdn_ip_header: "X-Forwarded-For" # or "CF-Connecting-IP" for Cloudflare
```
