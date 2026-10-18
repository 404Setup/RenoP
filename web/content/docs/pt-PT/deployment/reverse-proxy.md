---
title: Configuração de proxy inverso
order: 2
category: Implementação
description: Configurar proxies reversos Nginx e Caddy com terminação e streaming TLS
---

# Configuração de proxy reverso

Utilize um proxy inverso para terminar HTTPS e encaminhar pedidos para o RenoP. Os exemplos Nginx e Caddy preservam os
envios em fluxo. Confie nos cabeçalhos IP encaminhados apenas a partir dos endereços de proxy configurados.

## Configuração Nginx

Para transmitir artefactos grandes e camadas de imagem Docker,
ajuste as definições de buffer e os limites do corpo:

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

## Configuração do Caddy

```caddy
renop.example.com {
    reverse_proxy 127.0.0.1:3000 {
        flush_interval -1
    }
}
```

### Instalação automática

Execute o instalador do diretório de implementação de RenoP.
Descobre localizações padrão do Caddyfile, valida o novo site
através do binário Caddy, depois atualiza o Caddyfile e a base
de dados de definições com reversão em caso de falha e recarrega
o Caddy. O `renop-settings.db` de RenoP é sincronizado para
utilizar o nome de host público selecionado, um listener de
loopback e TLS gerido pelo Caddy.

```bash
./renop --install-caddy --hostname renop.example.com

# Explicit paths or offline preparation
./renop --install-caddy --hostname renop.example.com \
  --caddyfile /etc/caddy/Caddyfile \
  --settings-db /opt/renop/renop-settings.db \
  --skip-reload
```

Reinicie RenoP após um comando bem-sucedido. Omitir
`--skip-reload` em funcionamento normal; o modo offline ignora
deliberadamente a validação do Caddy quando não se pode
encontrar nenhum binário do Caddy.

## RenoP Configuração de confiança

Para preservar IPs de clientes reais para limitação de taxa e
registos de auditoria, configure proxies fiáveis em
`renop-settings.db` :

```yaml
server:
  domains:
    - "renop.example.com"
  trusted_proxies:
    - "127.0.0.1"
    - "10.0.0.0/8"
  cdn_ip_header: "X-Forwarded-For" # or "CF-Connecting-IP" for Cloudflare
```
