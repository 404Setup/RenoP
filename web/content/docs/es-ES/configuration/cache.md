---
title: Backends de caché
order: 5
category: Configuración
description: Cachés en memoria, Redis y Valkey con invalidación segura de credenciales
---

# Backends de caché

RenoP usa memoria por defecto. Administradores pueden elegir Redis o Valkey en los ajustes.
Cambiar backend entra en vigor tras reiniciar.

## Configuración

```yaml
cache:
  mode: memory
  address: localhost:6379
  username: ""
  password: ""
  database: 0
  tls: false
  timeout_ms: 1000
```

`mode` admite `memory`, `redis` o `valkey`. `address` usa `host:port`, con corchetes para IPv6.
El usuario es opcional; se admiten contraseña y TLS con validación del certificado. La base de datos debe existir
en el servicio y estar entre 0 y 65535. `timeout_ms` admite 10–10000 milisegundos para conexión, espera de grupo,
lectura y escritura. El grupo admite ocho conexiones. Con modo externo, arrancar exige una caché externa accesible.

## Datos en caché

El backend se aplica a contenido de metadatos, metadatos Maven analizados, autenticación, búsquedas de cuentas,
sesiones, perfiles e identidades, políticas derivadas de repositorios, tokens Docker externos y recursos SPA.
La página HTML generada también lo usa. Base de datos, sesiones activas, bloqueos, sockets y trabajadores mantienen
su propiedad y persistencia existentes.

Valores externos se cifran y autentican con una clave privada del proceso. Las claves de caché son opacas y no
incluyen rutas ni credenciales. Los índices locales conservan campos para expulsión acotada e invalidación dirigida.
Revocar descarta referencias incluso si falla el borrado remoto; una carga de autenticación obsoleta no repuebla
una caché invalidada.

Se conservan capacidades y caducidades lógicas existentes. Los archivos siguen `server.file_cache_size_mb`.
Cada valor externo tiene máximo 2 MiB y caduca en 24 horas; archivos, políticas y SPA, en una hora. Configura límite
de memoria y expulsión del servidor de caché para tu presupuesto total. RenoP no cambia ajustes del servidor compartido.

Reiniciar, expulsar, una entrada ausente, cifrado inválido o fallo de conexión hacen volver al propietario: base
de datos, almacenamiento o generador. Se omite caché compartida cinco segundos tras fallo antes de reintentar.
Reiniciar RenoP crea espacio de nombres y clave nuevos; valores antiguos caducan naturalmente. Ningún valor es
autoritativo.

## API administrativa

```http
GET /api/settings/cache
PUT /api/settings/cache
POST /api/settings/cache/test
```

Estas rutas exigen administrador o token autorizado `admin:settings`. GET y PUT nunca devuelven contraseña;
`password_configured` indica si existe y `restart_required: true` exige reinicio. Contraseña vacía conserva la
anterior; `clear_password: true` la elimina.

PUT acepta los campos indicados. Probar acepta los mismos, conserva contraseña omitida y comprueba sin guardar.
Los cuerpos se limitan a 8 KiB. Errores estables: `cache_settings_invalid`, `cache_settings_save_failed`
y `cache_connection_failed`.

La cuenta de caché necesita PING, SET, GETRANGE y DEL sobre `renop:*`, además de autenticación y selección de base
de datos del servidor. Estas rutas no configuran descubrimiento Sentinel ni clúster.

Las cachés de lectura agrupan búsquedas remotas y fallos concurrentes. La E/S remota ocurre fuera de los bloqueos
de fragmentos. Invalidar separa solicitudes nuevas de cargas antiguas e impide repoblar con valores obsoletos.
Revocar credenciales mantiene metadatos de invalidación locales acotados.

Búsquedas negativas del índice y registros nativos analizados también usan el backend. Pertenencia a archivos
y carpetas, bloqueos de publicaciones pendientes y referencias privadas siguen siendo autoritativos localmente.
Un fallo de caché es un fallo de búsqueda: no elimina archivos instalados ni expone una publicación pendiente.

Claves y metadatos tienen presupuesto acotado separado, con mínimo 4 KiB. Valores vacíos y rutas largas no
pueden eludir la expulsión.
