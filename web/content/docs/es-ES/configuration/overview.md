---
title: Resumen de configuración
order: 1
category: Configuración
description: Ajustes del servidor, almacenamiento, proxies, identidad visual y actualizaciones
---

# Resumen de configuración

RenoP guarda ajustes del sistema en la base SQLite privada `renop-settings.db`, seleccionada con `RENOP_SETTINGS_DB`.
Edítalos en las páginas administrativas, incluidos IP y puerto de escucha y conexión de la base de datos de la
aplicación. Cambiar la escucha requiere reiniciar. Documentos legales pertenecen a Interfaz e índices a Almacenamiento.
Los ejemplos describen campos guardados; no crees ni edites un archivo YAML de configuración.

La navegación agrupa apariencia y políticas, cuentas y acceso, publicación, almacenamiento y caché, servicio y red
y correo. Cada subpágina conserva borradores y guardados independientes.

Solo en el primer arranque, un `config.yaml` existente, o `RENOP_CONFIG`, se importa y archiva tras confirmar.
Después se usa exclusivamente la instantánea de base de datos. Copia ajustes y base de datos de aplicación;
las claves de cifrado se guardan en la base de ajustes.

## Archivos de configuración

| Archivo             | Sustitución          | Finalidad                                                                          |
|:--------------------|:---------------------|:-----------------------------------------------------------------------------------|
| `renop-settings.db` | `RENOP_SETTINGS_DB`  | Servidor, base de datos, vistas previas, proxy, interfaz, auditoría y actualizador |
| Base de datos       | DSN de base de datos | Motores, visibilidad, réplicas, política Maven y S3                                |
| `index.json`        | `RENOP_INDEX`        | Instantánea persistente reconstruible desde almacenamiento cuando hace falta       |

Cuentas, tokens, sesiones, equipos, auditoría y mensajes son registros de base de datos, no configuración YAML.
Protege las copias para que solo la cuenta de servicio pueda leerlas; pueden contener credenciales.

Las definiciones de repositorios forman parte de la copia de base de datos. YAML antiguo solo se importa si no
existe configuración de repositorios y no sustituye una instantánea existente. Conserva archivos de migración
por separado si necesitas volver a una versión anterior.

## Campos guardados

### Almacenamiento y vistas previas

```yaml
storage_path: "storage"
enable_javadoc_preview: true
javadoc_extract_path: ""
max_javadoc_size_mb: 48
enable_cargodoc_preview: true
cargodoc_extract_path: ""
max_cargodoc_size_mb: 128
```

Una ruta de extracción vacía usa la caché de la plataforma. Se validan rutas y tamaños antes de exponer contenido
por `/javadoc` o `/cargodoc`.

### Red y seguridad de `server`

```yaml
server:
  host: "0.0.0.0"
  port: 3000
  ssl_enabled: false
  ssl_cert_path: ""
  ssl_key_path: ""
  domains: ["localhost"]
  cors_origins: []
  file_cache_size_mb: 16
  max_active_requests: 512
  trusted_proxies: []
  cdn_ip_header: "X-Forwarded-For"
  debug_mode: false
  gpg:
    key_servers: ["https://keys.openpgp.org", "https://keyserver.ubuntu.com"]
```

`domains` aporta nombres públicos y hosts CORS predeterminados. `cors_origins` admite orígenes exactos, hosts o
comodines; `*` permite todos. Solo se confía en IP reenviadas si el par inmediato coincide con `trusted_proxies`.
Cambios de host, puerto, TLS, depuración y algunas cachés necesitan reinicio.

GitHub OAuth usa `server.github_oauth`; configura identificador y secreto de solo escritura desde la interfaz.

Otros [proveedores OAuth](../security/oauth-login.md) se configuran con `server.oauth_providers`. El editor
administrativo ofrece plantillas oficiales, escribe credenciales sin devolverlas y aplica cambios inmediatamente
a nuevas autorizaciones.

### Conexión `database`

```yaml
database:
  driver: "sqlite3"
  dsn: "renop.db"
  max_open_conns: 25
  max_idle_conns: 25
  conn_max_lifetime_sec: 300
```

Se admiten `sqlite3` o `sqlite`, `mysql`, `postgres` y `clickhouse` nativo.
Consulta la [Configuración de base de datos](./database.md).

### Rutas externas `proxy`

```yaml
proxy:
  selected: ""
  proxies:
    - name: "corp_proxy"
      url: "http://proxy.internal:8080"
      username: ""
      password: ""
```

La lista admite hasta 16 proxies HTTP, HTTPS o SOCKS5.
Consulta la [Configuración del proxy de salida](./outbound-proxy.md).

### Identidad visual de `frontend`

```yaml
frontend:
  id: "renop"
  title: "RenoP Package Registry"
  description: "Self-hosted package repository"
  organization_website: ""
  organization_logo: "/svg/logo.svg"
  background_url: ""
  font_preset: "system"
  font_url: ""
  icp_license: ""
  public_security_filing: ""
```

Las URL visuales se validan antes de usarse. Fondos deben cumplir política WebP y tamaño.
`font_preset` admite `system`, `inter`, `noto_sans`, `open_sans`, `source_sans` o `custom`. Las plantillas usan
fuentes locales. Una personalizada puede ser WOFF2, WOFF, TTF directo o CSS de Google Fonts. Se obtiene de forma
asíncrona y solo se activa tras cargar su familia principal, sin bloquear el renderizado inicial.

### Política de `updater`

```yaml
updater:
  channel: "release"
  mode: "manual"
```

`channel` admite `release` o `nightly`; `mode`, `manual`, `auto_check` o `auto_install`. El planificador global
agrupa comprobaciones automáticas y comunica resultados a administradores mediante el centro de mensajes.

[Documentos legales y preferencias de cookies](./legal.md)
