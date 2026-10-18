---
title: Configuración del proxy inverso
order: 2
category: Despliegue
description: Configura Nginx y Caddy con terminación TLS y transferencias en flujo
---

# Configuración del proxy inverso

Use un proxy inverso para terminar HTTPS y reenviar solicitudes a RenoP. Los ejemplos de Nginx y Caddy conservan las
cargas en flujo. Confíe en las cabeceras de IP reenviadas solo desde las direcciones de proxy configuradas.

## Configuración de Nginx

Para transmitir artefactos grandes y capas de imágenes Docker en flujo, ajusta los búferes y los límites del cuerpo:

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

## Configuración de Caddy

```caddy
renop.example.com {
    reverse_proxy 127.0.0.1:3000 {
        flush_interval -1
    }
}
```

### Instalación automática

Ejecuta el instalador desde el directorio de despliegue de RenoP. Detecta las ubicaciones habituales de Caddyfile,
valida el nuevo sitio con el ejecutable Caddy y actualiza Caddyfile y la base de datos de ajustes con reversión
en caso de error; después recarga Caddy. `renop-settings.db` se sincroniza para usar el nombre público seleccionado,
un puerto de escucha local y TLS gestionado por Caddy.

```bash
./renop --install-caddy --hostname renop.example.com

# Explicit paths or offline preparation
./renop --install-caddy --hostname renop.example.com \
  --caddyfile /etc/caddy/Caddyfile \
  --settings-db /opt/renop/renop-settings.db \
  --skip-reload
```

Reinicia RenoP tras completar el comando. En funcionamiento normal no uses `--skip-reload`; el modo sin conexión
omite deliberadamente la validación de Caddy cuando no puede encontrar su ejecutable.

## Configuración de confianza de RenoP

Para preservar las IP reales en los límites de solicitudes y la auditoría, configura los proxies de confianza en
`renop-settings.db`:

```yaml
server:
  domains:
    - "renop.example.com"
  trusted_proxies:
    - "127.0.0.1"
    - "10.0.0.0/8"
  cdn_ip_header: "X-Forwarded-For" # or "CF-Connecting-IP" for Cloudflare
```
