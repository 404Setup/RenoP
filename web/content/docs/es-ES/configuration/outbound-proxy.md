---
title: Proxy de salida
order: 4
category: Configuración
description: Proxies HTTP, HTTPS y SOCKS5 con nombre y rutas por réplica
---

# Configuración del proxy de salida

Configura proxies cuando RenoP debe acceder a Maven Central, crates.io, registros Docker, GitHub, GitLab o
servidores GPG por una salida controlada. El proceso comparte transportes HTTP acotados por política de ruta.

## Esquema de configuración

```yaml
proxy:
  selected: "corp_http"
  proxies:
    - name: "corp_http"
      url: "http://10.0.0.1:8080"
      username: "proxy-user"
      password: "proxy-password"
    - name: "socks_proxy"
      url: "socks5://10.0.0.2:1080"
      username: ""
      password: ""
```

`selected` es la ruta global; vacío significa acceso directo. Se admiten 16 proxies con nombres únicos.
Las URL usan `http`, `https` o `socks5`, con host y puerto adecuados y sin credenciales, rutas, consultas ni
fragmentos. Introduce credenciales solo en `username` y `password`.

## Comportamiento de las rutas

| Selector        | Resultado                             |
|:----------------|:--------------------------------------|
| `""`            | Hereda `proxy.selected` global        |
| `direct`        | Omite todos los proxies               |
| Nombre de proxy | Usa exactamente ese proxy configurado |

Cambiar selección o credenciales invalida los clientes compartidos relevantes. Un selector desconocido se rechaza,
no provoca acceso directo silencioso.

## Selección por réplica

Cada réplica de repositorio puede sustituir la ruta global con `proxy`:

```yaml
repositories:
  releases:
    name: releases
    format: maven
    mirrors:
      - name: "maven-central"
        url: "https://repo1.maven.org/maven2"
        proxy: "corp_http"
      - name: "internal"
        url: "https://mirror.internal/maven"
        proxy: "direct"
      - name: "default-route"
        url: "https://plugins.gradle.org/m2"
        proxy: ""
```

Usa `direct` para servicios internos que nunca deban atravesar el proxy global. No incluyas secretos en URL ni
registros.
