---
title: Descripción general de la API
order: 1
category: Referencia API
description: Rutas, credenciales, protobuf binario y gestión de respuestas
---

# API HTTP de RenoP

RenoP ofrece API de gestión, protocolos de paquetes y autorización OAuth. La dirección local predeterminada es
`http://localhost:3000`.

Consulte la [integración de clientes](./client-integration.md) para elegir credenciales y codificación. Busque endpoints
en la [referencia API](/api) o descargue la [especificación OpenAPI](/assets/openapi.yaml).

## Estructura de rutas

| Prefijo                        | Finalidad                                                         |
|:-------------------------------|:------------------------------------------------------------------|
| `/api/*`                       | Administración: autenticación, tokens, ajustes, estado y mensajes |
| `/{repo}/*`                    | Almacenamiento Maven/files o protocolo del formato                |
| `/{npm-repo}/*`                | Packuments npm, tarballs, publicación, etiquetas y búsqueda       |
| `/index/*` o `/{repo}/index/*` | Índice disperso Cargo                                             |
| `/v2/*`                        | Docker y OCI Distribution v2                                      |
| `/javadoc/*`                   | Visor HTML Javadoc                                                |
| `/cargodoc/*`                  | Visor HTML Cargodoc                                               |

## Formatos de transmisión y protobuf

### Convención documental

Cada referencia indica método, ruta, credencial, permisos y ámbitos, mensajes acotados, estados y efectos
duraderos. Los bloques llevan idioma: `http Request` y `http Response` para cabeceras, `protobuf` para esquemas,
`json Decoded protobuf` para campos legibles y `bash` para comandos. Un ejemplo JSON decodificado no cambia
el formato declarado. No pegues cookies ni secretos reales. Las excepciones de ecosistemas nombran su formato propio.

Las políticas y mensajes de seguridad se indexan en [Seguridad de acceso y tokens](./login-security.md).

Las API administrativas con esquema usan protobuf binario. Envía `Content-Type: application/x-protobuf`;
se aceptan también `application/protobuf`, `application/octet-stream` y ausencia de tipo como protobuf.
JSON se rechaza con `400` o `415` específico. Las respuestas siempre usan `application/x-protobuf`;
`Accept` no habilita JSON. Usa mensajes de `proto/api/v1/api.proto` de la versión desplegada.

Las solicitudes de control se limitan a 1 MiB, manteniendo límites menores por ruta.
JSON junto a mensajes protobuf muestra campos decodificados, no un formato JSON de transmisión.
Rutas solo JSON, protocolos nativos, fragmentos crudos, texto de estado y errores específicos conservan
sus representaciones declaradas.

La admisión comprueba el cuerpo antes de que un manejador lo almacene, incluso sin `Content-Length`;
exceder devuelve `413`. Ajustes legales mantienen presupuestos mayores. Avatar, actualizador, MMDB y
fragmentos aplican límites propios. Blobs Docker se transmiten a temporales; fallos de lectura o escritura
descartan cargas incompletas en vez de declarar éxito.

## Transportes de autenticación

- **Cookie del navegador**: `renop_session=<session_id>`; el secreto HttpOnly no se acepta en cabeceras ni URL.
- **Token Bearer de API**: `Authorization: Bearer <token>`; ámbitos se intersectan con permisos actuales.
- **Basic para paquetes**: `Authorization: Basic <base64(user:api_token)>`.

Basic no accede a administración. Se rechazan credenciales en consultas y `Authorization: Session`.

## Estados HTTP

| Código                    | Significado          | Descripción                                         |
|:--------------------------|:---------------------|:----------------------------------------------------|
| `200 OK`                  | Éxito                | Respuesta con cuerpo                                |
| `201 Created`             | Creado               | Recurso o tarea de carga inicializados              |
| `204 No Content`          | Éxito                | Sin cuerpo                                          |
| `400 Bad Request`         | Solicitud incorrecta | Parámetros o formato inválidos                      |
| `401 Unauthorized`        | No autenticado       | Credenciales ausentes o inválidas                   |
| `403 Forbidden`           | Prohibido            | Permisos insuficientes o IP bloqueada temporalmente |
| `404 Not Found`           | No encontrado        | Recurso ausente                                     |
| `409 Conflict`            | Conflicto            | Artefacto existente que no se puede sustituir       |
| `429 Too Many Requests`   | Frecuencia excedida  | Supera límites de solicitudes                       |
| `503 Service Unavailable` | Sobrecarga           | Máximo de solicitudes activas alcanzado             |

## Índice de referencias

### Primeros pasos

- [Integración de la API HTTP](./client-integration.md)

### Identidad y seguridad

- [API de autenticación](./authentication.md)
- [Tokens de API y usuarios](./tokens.md)
- [Seguridad de acceso y tokens](./login-security.md)
- [Servidor de autorización OAuth](./oauth-server.md)

### Protocolos de paquetes

- [API de almacenamiento y subidas](./storage.md)
- [API del registro Maven](./maven.md)
- [API del registro Cargo](./cargo.md)
- [API del registro npm](./npm.md)
- [API Docker / OCI Registry v2](./docker.md)
- [API de criptografía GPG](./gpg.md)

### Operación del servidor

- [API de ajustes](./settings.md)
- [API de estado y telemetría](./status.md)
- [API de actualización en el servidor](./updater.md)
- [Registros globales y de actividad](./logs.md)
- [API de estadísticas de descargas](./statistics.md)
- [Límites de solicitudes y protección](./rate-limit.md)

### Equipos, mensajes y cuotas

- [Equipos globales](./global-teams.md)
- [API de tickets](./tickets.md)
- [API del centro de mensajes](./messages.md)
- [Bolsas de tráfico y tarjetas de reinicio](./traffic.md)
- [Cuotas de publicación](./publication-quotas.md)
