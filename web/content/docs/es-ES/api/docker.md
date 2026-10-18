---
title: API Docker / OCI Registry v2
order: 6
category: Referencia de la API
description: Endpoints de OCI Distribution Spec v2 y Docker Registry v2
---

# API Docker / OCI Registry v2

RenoP implementa las especificaciones OCI Distribution Spec v2 y Docker Registry v2.

Las imágenes de contenedor son recursos explícitos. Crea una con `POST /api/docker/repositories/:repo/images` o desde
la página del repositorio antes de solicitar credenciales de publicación. Los endpoints de blobs y manifiestos nunca
crean imágenes como efecto secundario. La creación puede marcarla como privada: no aparece en catálogos no autorizados
y exige membresía explícita L0-L4 o acceso de administrador para manifiestos y blobs referenciados. Devuelve
`409 Conflict` si el nombre normalizado existe localmente o en un espejo de origen aplicable y activo; si no se puede
concluir la comprobación del origen, devuelve `503 Service Unavailable` en vez de reservar el nombre.

Los endpoints de gestión del navegador conservan errores legibles en texto y devuelven `X-Renop-Error-Code` para su
tratamiento estable. La interfaz lo traduce según la configuración regional activa en lugar de mostrar texto bruto del
servidor. Los endpoints OCI mantienen la respuesta estructurada `errors` definida por la especificación.

Las páginas de imágenes ofrecen README Markdown a nivel de paquete. Un miembro L3/L4 o administrador lo actualiza con
`PUT /api/docker/repositories/{repo}/images?image={name}`. El valor JSON `description` admite 512 KiB y se renderiza con
la lista compartida de elementos y URL permitidos.

## Comprobar versión

- **Ruta**: `GET /v2/` o `HEAD /v2/`
- **Respuesta**:
    - `200 OK` con cabecera `Docker-Distribution-API-Version: registry/2.0`
    - `401 Unauthorized` con `Www-Authenticate: Bearer realm="http://.../v2/token",service="renop"` cuando se requiere
      autenticación.

---

## Autenticación con token Bearer

- **Ruta**: `GET /v2/token` o `GET /v2/auth`
- **Descripción**: Intercambia credenciales Basic Auth por un token Docker Bearer temporal. Un token de API necesita
  `repository:read` para descargar, `repository:publish` para publicar y `repository:delete` para borrar manifiestos o
  blobs publicados; se comprueban independientemente visibilidad y membresía L0-L4 antes de conceder cada acción.

---

## Catálogo y etiquetas

### Listar repositorios

- **Ruta**: `GET /v2/_catalog`
- **Respuesta JSON**: `{"repositories": ["my-org/my-app"]}`

### Listar etiquetas

- **Ruta**: `GET /v2/:name/tags/list`
- **Respuesta JSON**: `{"name": "my-org/my-app", "tags": ["latest", "1.0.0"]}`

---

## Operaciones de manifiesto

- **Obtener manifiesto**: `GET /v2/:name/manifests/:reference`
- **Subir manifiesto**: `PUT /v2/:name/manifests/:reference` (requiere imagen precreada y L1 o superior)
- **Eliminar manifiesto**: `DELETE /v2/:name/manifests/:reference`

El JSON del manifiesto admite 4 MiB. El mismo límite afecta a subidas locales, respuestas de espejos y objetos Disk/S3
persistidos; se rechaza contenido excesivo antes de analizarlo o guardarlo en caché. El resumen SHA-256 declarado debe
coincidir con los bytes JSON exactos antes de persistirlos o entregarlos.

Los manifiestos requieren `schemaVersion: 2`, un descriptor `config` y un arreglo `layers`; los índices, un arreglo
`manifests`. Cada descriptor exige tipo de medio, tamaño en bytes no negativo y resumen SHA-256 canónico. Se admiten
arreglos vacíos; tipos desconocidos de configuración o capas siguen siendo opacos. Los descriptores opcionales `subject`
usan las mismas comprobaciones; los artefactos OCI de configuración vacía también necesitan `artifactType`. Los valores
`Content-Type` específicos deben coincidir con el cuerpo y admiten parámetros de charset. Se rechazan manifiestos
inválidos antes de admitir cuotas, almacenar o revisar publicaciones.

Los blobs referenciados deben existir en almacenamiento y base de datos, pertenecer a la imagen de destino y tener los
tamaños declarados. Los hijos de índices deben estar publicados en esa imagen, con JSON almacenado, tipos de medio,
tamaños y resúmenes coincidentes. Las referencias anidadas se comprueban hasta una profundidad de 32 y con 64 MiB para
JSON de manifiestos únicos. Se repiten las comprobaciones al aprobar una revisión. El contenido ausente devuelve
`MANIFEST_BLOB_UNKNOWN`; los metadatos incoherentes, `MANIFEST_INVALID`, ambos con HTTP 400. Un fallo deja la revisión
pendiente. Un `subject` válido puede referenciar un manifiesto aún no subido.
Cada validación admite hasta 100 000 referencias únicas a blobs y manifiestos.

El montaje de blobs exige permiso actual de lectura de la imagen origen y ámbitos y destinos de lectura de la
credencial. Los tokens Docker Bearer también deben conceder `pull` del origen; un permiso solo de publicación en destino
no basta. La autoridad de lectura del token de API se revalida con los ajustes actuales. Solo se devuelve 201 si el blob
existe en almacenamiento de destino con metadatos coincidentes. Entre repositorios de almacenamiento distintos, un blob
ausente en destino devuelve 202 con una sesión normal de subida, no una referencia sin respaldo. Las inconsistencias de
almacenamiento de origen o destino deniegan la operación de forma segura.

---

## Operaciones de capas blob

- **Comprobar blob**: `HEAD /v2/:name/blobs/:digest`
- **Descargar blob**: `GET /v2/:name/blobs/:digest`
- **Iniciar subida**: `POST /v2/:name/blobs/uploads/` (admite `?mount=<digest>&from=<other_repo>`)
- **Añadir fragmento**: `PATCH /v2/:name/blobs/uploads/:uuid`
- **Confirmar subida**: `PUT /v2/:name/blobs/uploads/:uuid?digest=sha256:...`

## Bloqueos de recursos

Los administradores y moderadores usan `PUT /api/docker/repositories/{repo}/locks?image={name}` para establecer un
bloqueo manual y `DELETE /api/docker/repositories/{repo}/locks?image={name}` para quitarlo. Ambos requieren cookie de
sesión actual; los tokens de API no pueden gestionar bloqueos. La petición identifica un resumen de manifiesto inmutable
existente; `version` vacío bloquea toda la imagen.

```json
{"version":"sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef","mode":"read","reason":"trojan"}
```

Los modos son `write` y `read`. Los motivos públicos son `hold`, `prohibited`, `expired`, `trojan`, `abuse`, `dmca`,
`reup`, `squatting` y `quality`. Los bloqueos de lectura también congelan escrituras: solo administradores, moderadores,
propietarios y colaboradores, incluidos L0, ven metadatos; nadie puede descargar ni montar capas o configuración de esa
imagen. Catálogos, búsquedas, páginas de etiquetas, perfiles y recursos de equipo mantienen la misma visibilidad.

Los bloqueos por resumen abarcan todas las etiquetas alias y los manifiestos hijos y blobs referenciados por índices
multiarquitectura. Las referencias capturadas sobreviven a reinicios hasta quitar el bloqueo original. La inspección
expone `locks`, `inherited`, `moderator`, `member` y `version_locked`, sin identidades de operadores. Quitar un bloqueo
manual conserva restricciones del sistema y heredadas. El procesamiento admite 8192 resúmenes y 64 MiB de metadatos de
manifiestos; los grafos inválidos o demasiado grandes devuelven `400` sin alterar el bloqueo anterior.

Las modificaciones bloqueadas devuelven `423` con `X-Renop-Error-Code: resource_locked`, incluidos reasignar etiquetas,
aprobar publicaciones, cambiar equipos con la imagen bloqueada y borrar o declarar obsoleta toda la imagen si alguna
versión está bloqueada. El borrado y reemplazo de blobs compartidos también comprueban otras imágenes del repositorio.
El contenido congelado de espejos no se actualiza ni reemplaza.
