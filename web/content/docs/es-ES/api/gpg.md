---
title: API de criptografía GPG
order: 11
category: Referencia de la API
description: Gestión de claves públicas OpenPGP de usuario y endpoints de validación de firmas
---

# API de criptografía GPG

Estas rutas de perfil requieren sesión por cookie del navegador; no admiten Basic ni tokens de API. Las peticiones y
respuestas correctas usan protobuf binario (`application/x-protobuf`), no JSON. Codifica mensajes de
`proto/api/v1/api.proto`; el ejemplo describe campos, no un cuerpo textual. Los cuerpos de control admiten 1 MiB.
Las consultas de claves e historial establecen `Cache-Control: no-store`.

## Endpoints

| Método y ruta                               | Éxito            | Mensaje o efecto                              |
|:--------------------------------------------|:-----------------|:----------------------------------------------|
| `GET /api/auth/profile/gpg`                 | `200 OK`         | `GpgKeyList`                                  |
| `POST /api/auth/profile/gpg`                | `201 Created`    | `GpgKeyReferenceRequest` → `GpgKeyDto`        |
| `DELETE /api/auth/profile/gpg/:fingerprint` | `204 No Content` | Quitar asociación de clave del usuario actual |
| `GET /api/auth/profile/gpg/releases`        | `200 OK`         | `GpgReleaseList`                              |

## Listar claves registradas

`GpgKeyList.keys` contiene registros `GpgKeyDto` con `fingerprint`, `key_id`, `primary_identity`, `key_created_at`,
`key_expires_at`, `added_at` y `refreshed_at`. Las fechas son milisegundos Unix; caducidad ausente vale cero.
Sin `username` se consulta la cuenta actual. Consultar otra exige autoridad gestora actual; una cuenta ordinaria
recibe `403 Forbidden` y no puede consultar claves ni historial de otro usuario.

## Registrar una referencia de clave pública

Indica ID o huella completa, no una clave ASCII-armored. RenoP resuelve la clave pública mediante servidores HTTPS
configurados o caché verificada. Las claves privadas nunca entran en RenoP. Prefiere huella completa para evitar ID
ambiguos.

```protobuf
message GpgKeyReferenceRequest {
  string key_id = 1;
}
```

Serializa el mensaje a un archivo binario antes de enviarlo:

```bash
curl --cookie 'renop_session=REDACTED' \
  -H 'Content-Type: application/x-protobuf' \
  --data-binary @gpg-key-reference.pb \
  https://packages.example.com/api/auth/profile/gpg
```

El éxito devuelve `201 Created` con `GpgKeyDto` y registra auditoría. Referencias inválidas o mensajes malformados
devuelven `400`; superar diez claves por cuenta, `409`; referencias ambiguas o irresolubles, `422`.
Los cuerpos excesivos devuelven `413`. Un fallo de infraestructura nunca se presenta como registro correcto.

## Quitar una asociación de clave

Usa la huella completa en `DELETE /api/auth/profile/gpg/:fingerprint`. Solo cambia la asociación de la cuenta
autenticada
y registra auditoría; no acepta un usuario de destino para quitar claves ajenas. Con MFA activo requiere prueba de
seguridad reciente; sin MFA, autenticación primaria suficientemente reciente. Consulta
[seguridad de acceso y tokens](./login-security.md) para el flujo vinculado al navegador.

## Historial de publicación

`GpgReleaseList` contiene `releases`, `total`, `limit` y `offset`. `limit` vale 20 por defecto, limitado a 1–100;
`offset` empieza en cero y no admite negativos. `username` opcional tiene la misma regla de gestor que la lectura de
claves.
El historial incluye `queued`, `validating`, `success` y `failed`, no solo subidas actualmente en cuarentena.
Cada registro incluye repositorio/ruta, estado, motivo de fallo, indicadores de firma y fechas en milisegundos Unix.
Los artefactos pendientes siguen invisibles hasta superar las comprobaciones existentes de publicación y firma.
