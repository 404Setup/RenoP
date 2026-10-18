---
title: API de almacenamiento y subidas
order: 10
category: Referencia de la API
description: Operaciones directas de repositorio y subidas reanudables acotadas
---

# API de almacenamiento y subidas

Las rutas directas se aplican a Maven, `files` y repositorios nativos gestionados. npm, Cargo y Docker usan sus API
nativas. Toda modificación comprueba ámbitos del token, permisos y formato del repositorio, y política del dominio
Maven.

## Operaciones directas de repositorio

La ruta canónica es `/{repo}/{path...}`. Las lecturas admiten validadores HTTP y rangos de bytes. Los repositorios
`HIDDEN` no se listan, pero sus rutas exactas siguen legibles; los `PRIVATE` requieren autorización.

### Descargar

- **Petición**: `GET /{repo}/{path}` o `HEAD /{repo}/{path}`
- Los archivos locales ausentes pueden resolverse mediante un espejo activo y transmitirse según la política de caché.

### Subir

- **Petición**: `PUT /{repo}/{path}`
- **Autenticación**: Token con `repository:publish` y permisos actuales de escritura/dominio; Basic no admite
  contraseñas de cuenta.
- Maven solo acepta coordenadas y metadatos válidos bajo un dominio verificado. `files` acepta rutas arbitrarias
  saneadas y permite reemplazo.

### Eliminar

- **Petición**: `DELETE /{repo}/{path}`
- **Autenticación**: Token con `repository:delete` u otra credencial permitida, más permiso actual de borrado.

## Subidas reanudables por fragmentos

Estas subidas usan metadatos protobuf y partes binarias raw. El servidor controla destino, tamaño de partes y número
de sesiones, y elimina temporales abandonados.

### Inicializar

- **Ruta**: `POST /api/upload/chunked/`
- **Content-Type**: `application/x-protobuf` con `ChunkedUploadInitRequest` binario; no se acepta JSON.
- `purpose` es `storage` o `updater`. El `path` de almacenamiento incluye el nombre del repositorio.

El ejemplo muestra campos decodificados, no petición JSON. El éxito devuelve `ChunkedUploadInitResponse` binario
con `upload_id`, `chunk_size`, `chunk_count` y `purpose`.

```json
{
  "purpose": "storage",
  "filename": "app-1.0.0.jar",
  "size": 524288000,
  "path": "releases/com/example/app/1.0.0/app-1.0.0.jar",
  "generate_checksums": true,
  "chunk_size": 4194304,
  "gpg_signature_expected": false
}
```

### Subir una parte

- **Ruta**: `PUT /api/upload/chunked/{upload_id}/{index}`
- **Content-Type**: `application/octet-stream`.
- Las partes pueden enviarse concurrentemente. Repetir un índice aceptado es idempotente; una longitud incorrecta
  se rechaza.

### Completar o abortar

- **Completar**: `POST /api/upload/chunked/{upload_id}/complete`
- **Abortar**: `DELETE /api/upload/chunked/{upload_id}`
- Solo un actor completa. Se verifican todas las partes, se revalida autorización y se confirma mediante la puerta del
  repositorio.

El éxito devuelve `ChunkedUploadCompleteResponse` binario; el ejemplo muestra campos decodificados.
Abortar devuelve `204 No Content`.

```json
{
  "status": "created",
  "message": "",
  "path": "releases/com/example/app/1.0.0/app-1.0.0.jar",
  "release_id": ""
}
```

Si Maven exige GPG, completar puede devolver `202 Accepted` con `release_id` y mantener publicación en cuarentena.
Para `purpose=updater`, un candidato verificado devuelve `ready_to_restart` sin ruta de repositorio. Las firmas de
ejecutables ausentes, inválidas, vencidas o distintas devuelven `400` con `signature_verification_failed` y rechazan el
candidato; consulta `UpdateState` en `GET /api/updater/status` y revisa la [API del actualizador](./updater.md).

## API de recursos nativos gestionados

Estos endpoints JSON gestionan recursos de publicación APK, apt, Conan, Conda/Conda native y rpm/yum. Las modificaciones
requieren cookie de sesión. Los clientes siguen subiendo a sus rutas nativas, con ámbitos de token intersectados con
permisos actuales del recurso.

| Operación | Endpoint                                                                | Finalidad                                                                          |
|-----------|-------------------------------------------------------------------------|------------------------------------------------------------------------------------|
| `GET`     | `/api/native/repositories/{repo}/resources`                             | Listar; `name` selecciona detalle, con `limit` 1–100 y `offset` hasta 10000.       |
| `POST`    | `/api/native/repositories/{repo}/resources`                             | Reservar recurso alojado con `{"name":"example"}`; exige permiso de publicación.   |
| `PUT`     | `/api/native/repositories/{repo}/resources`                             | Actualizar `name`, `description` y `signing_key` público; exige L3.                |
| `DELETE`  | `/api/native/repositories/{repo}/resources`                             | Liberar recurso vacío por `name`; exige L4 y ninguna revisión pendiente.           |
| `PUT`     | `/api/native/repositories/{repo}/resources/members`                     | Establecer `name`, `username` y `level` (0–4, -1 para quitar); conserva último L4. |
| `GET`     | `/api/native/repositories/{repo}/resources/key?name={name}`             | Descargar clave pública; sigue aplicándose visibilidad de recursos sin publicar.   |
| `GET`     | `/api/native/repositories/{repo}/resources/users?name={name}&q={query}` | Buscar hasta ocho nombres visibles para editor L3.                                 |

`new_packages` revisa la primera publicación y `every_version` cada versión. `202` significa archivos ocultos hasta
completar firmas o revisión, que aporta `X-RenoP-Review-ID`. Los nombres nativos deben coincidir con metadatos; no se
suben índices generados. APK y RPM requieren firmas nativas válidas contra la clave configurada. Conan necesita el
manifiesto de `scripts/conan/sign.py`. APT firma índices; Conda no requiere firmas separadas adicionales.
Consulta [configuración de repositorios](/docs/configuration/repositories).

APT valida todos los flujos TAR de control y contenido, finales de compresión y límites de miembros ar. Control admite
64 MiB decodificados, 4096 entradas y archivo control de 1 MiB. El contenido admite 8 GiB y 100 000 entradas; se
permiten
miembros ar adicionales válidos tras él. Los TAR bzip2 heredados de Conda se comprueban hasta EOF. Un contenedor
`.conda`
requiere `metadata.json` de formato 2, un TAR informativo y otro de contenido; todos los miembros ZIP se leen
comprobando
sumas. Admite hasta 16 miembros planos y 8 GiB de bytes. Los TAR informativos admiten 64 MiB/4096 entradas; los de
contenido y heredados, 8 GiB/100 000. APK conserva fragmentos TAR gzip independientes de firma y control; el contenido
final debe ser TAR completo con final gzip válido. El control conserva 64 MiB/4096; el contenido, 8 GiB/100 000.
Las colas pueden incluir relleno cero, no TAR concatenados ocultos. Todo se valida antes de publicar y no sustituye
la verificación de firma nativa.

RPM lee el contenido CPIO completo y acotado, no solo cabeceras. Admite `070701`, `070702` y `07070X`, incluidos índices
compactos y enlaces duros, y verifica sumas CPIO y `TRAILER!!!` o terminador compacto obligatorio. Los contenidos sin
comprimir, gzip, bzip2, XZ, LZMA heredado y Zstandard admiten 8 GiB decodificados y `100000` entradas; los diccionarios
se limitan a 64 MiB. Solo puede haber relleno cero tras terminar. LZMA heredado no tiene suma; estas comprobaciones no
sustituyen la firma nativa ni la verificación del resumen del contenido raw.
