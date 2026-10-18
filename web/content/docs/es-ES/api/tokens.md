---
title: Tokens de API y usuarios
order: 3
category: Referencia de la API
description: Ciclo de vida de tokens de API granulares, límites de autenticación y endpoints de administración de usuarios
---

# Tokens de API y usuarios

Los tokens de API son credenciales duraderas de máquina pertenecientes a una cuenta. RenoP solo guarda un resumen
SHA-256 de búsqueda para cada secreto aleatorio de 256 bits. El valor sin cifrar se devuelve una sola vez al crear o
rotar el token y no se puede recuperar después.

Cada petición debe superar dos comprobaciones independientes:

- El token debe incluir la capacidad exigida por el endpoint.
- La cuenta propietaria debe seguir autorizada para esa operación sobre el recurso de destino.

Por tanto, los cambios de rol o de membresía de equipo tienen efecto sin recrear los tokens.

## Gestionar tus tokens de API

Los cuerpos de petición y respuesta usan protobuf binario con `application/x-protobuf`; no se acepta JSON.
Los bloques JSON muestran campos decodificados, no datos transmitidos. Creación y edición usan `APITokenRequest`;
creación, edición y rotación devuelven `APITokenResult`. Los listados usan `APITokenList` o `APITokenScopes`, y los
cambios de estado usan `APITokenState`. Cada restricción de destino contiene un arreglo `values`.

Si la cuenta activa un segundo factor, toda modificación de tokens exige una verificación reciente. Sin prueba se
devuelve HTTP 428 con `SECURITY_VERIFICATION_REQUIRED`. Envía `SecurityVerificationRequest` a
`POST /api/auth/profile/security/verify`, vinculando `method`, `path` y los bytes originales en `request_body`.
Usa un código TOTP nuevo o inicia una aserción de Passkey secundaria con
`POST /api/auth/profile/security/passkey/begin`. Envía el `verification_id` recibido en
`X-Renop-Security-Verification` al repetir la petición original. La prueba caduca en un minuto y es válida una sola vez
para esa cuenta, sesión, instantánea de seguridad y modificación exacta.

Estos endpoints requieren la cookie HttpOnly `renop_session`. Los tokens de API, contraseñas, `Authorization: Session`
y credenciales en la consulta no pueden gestionar secretos de tokens.

### Listar ámbitos asignables

`GET /api/auth/profile/api-tokens/scopes`

La respuesta se filtra según la cuenta actual. Los ámbitos de administración nunca se ofrecen a usuarios ordinarios.

```json
{
  "scopes": ["repository:read", "repository:publish", "package:metadata"],
  "target_kinds": {
    "repository:read": "repository",
    "repository:publish": "repository",
    "package:metadata": "package"
  },
  "target_limit": 128
}
```

### Crear un token

`POST /api/auth/profile/api-tokens`

```json
{
  "name": "CI publishing",
  "scopes": ["repository:read", "repository:publish"],
  "targets": {
    "repository:publish": {"values": ["releases"]}
  },
  "expires_at": 1798761600000
}
```

`expires_at` es una marca opcional en milisegundos Unix, entre cinco minutos y cinco años después de la creación.
Un valor nulo u omitido crea un token sin caducidad. Cada cuenta puede poseer hasta 50 tokens de API.

```json
{
  "token": {
    "id": "07cdcf2e-0828-4a29-9817-cf771cc9fb0a",
    "name": "CI publishing",
    "scopes": ["repository:publish", "repository:read"],
    "targets": {"repository:publish": {"values": ["releases"]}},
    "created_at": 1787731200000,
    "expires_at": 1798761600000
  },
  "secret": "rnp_pat_EXAMPLE_REDACTED_COPY_THE_REAL_VALUE_ONCE"
}
```

### Listar metadatos de tokens

`GET /api/auth/profile/api-tokens`

La respuesta contiene metadatos no secretos y el límite de la cuenta. Nunca contiene secretos de tokens.

```json
{
  "tokens": [
    {
      "id": "07cdcf2e-0828-4a29-9817-cf771cc9fb0a",
      "name": "CI publishing",
      "scopes": ["repository:publish", "repository:read"],
      "targets": {"repository:publish": {"values": ["releases"]}},
      "created_at": 1787731200000,
      "expires_at": 1798761600000,
      "disabled": false
    }
  ],
  "limit": 50
}
```

### Editar un token

`PUT /api/auth/profile/api-tokens/{token_id}`

Actualiza el nombre visible, ámbitos o restricciones de destino de un token sin modificar su secreto.

```json
{
  "name": "CI publishing updated",
  "scopes": ["repository:read", "repository:publish", "package:metadata"],
  "targets": {
    "repository:publish": {"values": ["releases"]}
  }
}
```

El endpoint devuelve los metadatos actualizados:

```json
{
  "token": {
    "id": "07cdcf2e-0828-4a29-9817-cf771cc9fb0a",
    "name": "CI publishing updated",
    "scopes": ["package:metadata", "repository:publish", "repository:read"],
    "targets": {"repository:publish": {"values": ["releases"]}},
    "created_at": 1787731200000,
    "expires_at": 1798761600000
  }
}
```

### Rotar un token

`POST /api/auth/profile/api-tokens/{token_id}/rotate`

Regenera el secreto conservando nombre, ámbitos y restricciones. El secreto anterior deja de funcionar inmediatamente.

```json
{
  "token": {
    "id": "07cdcf2e-0828-4a29-9817-cf771cc9fb0a",
    "name": "CI publishing updated",
    "scopes": ["package:metadata", "repository:publish", "repository:read"],
    "targets": {"repository:publish": {"values": ["releases"]}},
    "created_at": 1787731200000,
    "expires_at": 1798761600000
  },
  "secret": "rnp_pat_NEW_REGENERATED_SECRET_VALUE_COPY_ONCE"
}
```

### Actualizar el estado de un token

`PUT /api/auth/profile/api-tokens/{token_id}/state`

Desactiva temporalmente o reactiva un token de API sin revocarlo.

```json
{
  "disabled": true
}
```

El endpoint devuelve la confirmación del estado actualizado:

```json
{
  "disabled": true
}
```

### Revocar un token

`DELETE /api/auth/profile/api-tokens/{token_id}`

La revocación correcta devuelve HTTP 204 No Content e invalida inmediatamente la autenticación en caché.

## Gestionar sesiones activas y bloqueos de IP

Revisa sesiones del navegador, peticiones Basic Auth y accesos con tokens de API. Consulta las IP recientes y bloquea
directamente clientes que no sean de confianza.

### Listar sesiones activas

`GET /api/auth/profile/sessions`

Devuelve sesiones activas agrupadas por dispositivo. Cada sesión incluye hasta diez IP recientes.

```json
{
  "sessions": [
    {
      "public_id": "a1b2c3d4",
      "username": "alice",
      "ip": "192.168.1.100",
      "user_agent": "Mozilla/5.0 (Windows NT 10.0 Win64 x64)",
      "created_at": 1787731200000,
      "last_active": 1787734800000,
      "expires_at": 1788940800000,
      "current": true,
      "login_method": "password+totp",
      "recent_ips": ["192.168.1.100", "192.168.1.101"]
    }
  ]
}
```

### Revocar sesiones activas

`DELETE /api/auth/profile/sessions/{session_id}`

Revoca una sesión mediante su identificador. Para revocar las demás conservando activo el dispositivo actual:

`POST /api/auth/profile/sessions/revoke-others`

Ambos endpoints devuelven HTTP 200 con StatusOk tras el éxito.

### Gestionar direcciones IP bloqueadas

Los bloqueos de cuenta impiden que determinadas IP accedan a ella.

Lista las IP bloqueadas:

`GET /api/auth/profile/ip-bans`

```json
{
  "ips": ["203.0.113.195"]
}
```

Bloquea una IP nueva:

`POST /api/auth/profile/ip-bans`

```json
{
  "ip": "203.0.113.195"
}
```

Desbloquea una IP:

`DELETE /api/auth/profile/ip-bans/{ip}`

## Referencia de ámbitos

| Ámbito                | Capacidad                                                                             |
|:----------------------|:--------------------------------------------------------------------------------------|
| `repository:read`     | Leer catálogos, metadatos, archivos, imágenes y versiones de repositorios             |
| `repository:publish`  | Publicar mediante Maven, npm, Cargo, Docker, archivos o subidas por fragmentos        |
| `repository:delete`   | Eliminar archivos, versiones, etiquetas o imágenes de repositorios                    |
| `package:create`      | Reservar paquetes npm/Cargo o imágenes Docker tras autorizar el repositorio           |
| `package:metadata`    | Actualizar descripciones y otros metadatos de paquetes                                |
| `package:lifecycle`   | Archivar, restaurar, retirar o rehabilitar paquetes y versiones                       |
| `team:manage`         | Consultar y administrar equipos e invitaciones de npm, Cargo, Docker y dominios Maven |
| `domain:read`         | Leer la configuración privada de dominios de publicación Maven                        |
| `domain:create`       | Crear dominios de publicación Maven                                                   |
| `domain:verify`       | Solicitar o forzar la verificación de propiedad de dominios Maven                     |
| `domain:lifecycle`    | Cerrar o reclamar dominios de publicación Maven                                       |
| `messages:read`       | Leer, marcar y eliminar entradas del centro de mensajes de la cuenta                  |
| `account:read`        | Leer datos privados y el historial personal de auditoría                              |
| `account:write`       | Actualizar el perfil público de la cuenta mediante la API                             |
| `statistics:read`     | Consultar estadísticas de descarga disponibles para la cuenta                         |
| `admin:users`         | Administrar cuentas y sus dispositivos de acceso                                      |
| `admin:repositories`  | Administrar repositorios y reconstruir sus índices                                    |
| `admin:settings`      | Administrar ajustes del sistema y diagnósticos                                        |
| `admin:audit`         | Leer o borrar datos de auditoría y estado visibles para administradores               |
| `admin:notifications` | Redactar notificaciones de administración                                             |
| `admin:updates`       | Consultar, subir, instalar y reiniciar actualizaciones del sistema                    |
| `admin:statistics`    | Consultar estadísticas de descarga de todo el sistema                                 |

Solo un administrador puede crear ámbitos `admin:*`. Dejan de autorizar operaciones administrativas en cuanto la
cuenta propietaria pierde ese rol.

## Usar un token

Usa un token sin prefijo como credencial Bearer para automatización de API con ámbitos:

```http
Authorization: Bearer rnp_pat_REDACTED
```

Los clientes de paquetes deben usar Basic Auth con un token de API como contraseña. No se aceptan contraseñas de
acceso de usuario para Basic Auth. Los permisos siguen estrictamente los ámbitos configurados en el token.

```http
Authorization: Basic YWxpY2U6cm5wX3BhdF9SRURBQ1RFRF9UT0tFTg==
```

npm envía el token mediante `_authToken` o Basic. Cargo lo envía en una cabecera Authorization.
Docker intercambia credenciales en `GET /v2/token` por acceso de corta duración.

## Endpoints compatibles

Las operaciones de administración de usuarios están disponibles en `GET /api/tokens`. El endpoint heredado
`POST /api/auth/profile/token` sigue disponible por compatibilidad. Las nuevas integraciones deben usar los endpoints
granulares del perfil.
