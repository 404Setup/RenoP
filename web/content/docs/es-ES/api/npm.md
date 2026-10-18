---
title: API del registro npm
order: 7
category: Referencia de la API
description: Metadatos, publicación, archivos tarball, dist-tags, equipos y endpoints de gestión de paquetes npm
---

# API del registro npm

Cada repositorio de formato `npm` expone un registro JSON compatible bajo `/{repo}/`. Antes de la primera publicación,
los nombres de paquetes deben reservarse mediante la API de gestión o la interfaz web.

## Descubrimiento e identidad del registro

- **Disponibilidad**: `GET /{repo}/-/ping`
- **Cuenta actual**: `GET /{repo}/-/whoami`
- **Búsqueda**: `GET /{repo}/-/v1/search?text={query}&size={limit}&from={offset}`

Los fallos del registro usan JSON con campos estables `error` y `reason`:

```json
{
  "error": "not_found",
  "reason": "npm package was not found"
}
```

## Metadatos y archivos tarball

- **Packument completo o abreviado**: `GET /{repo}/{package}`
- **Tarball**: `GET /{repo}/{package}/-/{name}-{version}.tgz`
- **Publicar o editar metadatos**: `PUT /{repo}/{package}`

Los nombres con ámbito pueden codificarse en un único parámetro de ruta, como `%40example%2Flibrary`. Las respuestas
packument admiten validadores ETag y Last-Modified. Quienes solicitan `application/vnd.npm.install-v1+json` reciben
metadatos abreviados y acotados. Las respuestas privadas desactivan la caché compartida.

Un documento de publicación puede contener una versión semántica y un adjunto tarball en base64. El cuerpo JSON admite
96 MiB; el tarball comprimido, 64 MiB; el contenido descomprimido, 512 MiB; las entradas, 100 000; y `package.json`,
2 MiB. Un paquete conserva hasta 5000 versiones y 4 MiB de metadatos de versión agregados. El servidor transmite los
bytes decodificados al área temporal y nunca publica un tarball parcialmente validado.

## Dist-tags y ciclo de vida

- **Listar etiquetas**: `GET /{repo}/-/package/{package}/dist-tags`
- **Establecer etiqueta**: `PUT /{repo}/-/package/{package}/dist-tags/{tag}`
- **Eliminar etiqueta**: `DELETE /{repo}/-/package/{package}/dist-tags/{tag}`
- **Actualizar metadatos o retirar con revisión**: `PUT /{repo}/{package}/-rev/{revision}`
- **Eliminar paquete con revisión**: `DELETE /{repo}/{package}/-rev/{revision}`

Las versiones son inmutables. La retirada y el borrado crean marcas permanentes, por lo que una versión publicada no
puede reutilizarse. Los conflictos de revisión devuelven `409 Conflict` y exigen obtener el packument actual.

## API de gestión del navegador

Estos endpoints de gestión del mismo origen usan JSON y, en caso de fallo, devuelven una cabecera estable
`X-Renop-Error-Code`.

- `GET /api/npm/repositories/{repo}/packages`
- `POST /api/npm/repositories/{repo}/packages`
- `PUT /api/npm/repositories/{repo}/packages?package={package}`
- `DELETE /api/npm/repositories/{repo}/packages?package={package}`
- `DELETE /api/npm/repositories/{repo}/versions?package={package}&version={version}`
- `GET /api/npm/repositories/{repo}/owners?package={package}`
- `POST /api/npm/repositories/{repo}/owners?package={package}`
- `PUT /api/npm/repositories/{repo}/owners/{user}?package={package}`
- `DELETE /api/npm/repositories/{repo}/owners/{user}?package={package}`
- `GET /api/npm/repositories/{repo}/users/search?package={package}&q={query}`
- `POST /api/npm/repositories/{repo}/invitations/{id}/{accept|reject}`

Los catálogos se paginan con `limit` de 1 a 100 y `offset` acotado. Se omiten paquetes privados salvo que el cliente sea
miembro o administrador. Los detalles del equipo solo se devuelven a miembros L3/L4 y administradores.

El detalle de paquete incluye metadatos acotados de README, autor, colaboradores, mantenedores, licencia, entorno de
ejecución, palabras clave y enlaces de proyecto de la versión publicada elegida. El navegador renderiza README Markdown
con una lista de elementos y URL permitidos; nunca activa HTML controlado por paquetes ni enlaces inseguros.

## Autenticación y autorización

Los clientes npm pueden usar Basic con un token de API como contraseña o `_authToken` con un token de API. Basic no
admite contraseñas de cuenta. Los ámbitos Bearer se intersectan con permisos actuales y restricciones exactas opcionales
de repositorio, paquete o equipo. Publicar sigue exigiendo un paquete existente y L1 o superior; modificar metadatos o
retirar exige L2, cambiar equipos L3, y gestionar propiedad o eliminar el paquete L4.

## Bloqueos de recursos

Los administradores y moderadores de ese repositorio gestionan bloqueos con una cookie de sesión actual del navegador:

- `PUT /api/npm/repositories/{repo}/locks?package={package}`
- `DELETE /api/npm/repositories/{repo}/locks?package={package}`

```json
{"version":"1.2.3","mode":"read","reason":"trojan"}
```

Omite `version` o usa `""` para dirigirte al paquete. Los modos son `write` y `read`. Los motivos públicos y localizados
son `hold`, `prohibited`, `expired`, `trojan`, `abuse`, `dmca`, `reup`, `squatting` y `quality`.
DELETE acepta `{"version":"1.2.3"}` y elimina solo ese bloqueo manual. Los bloqueos del sistema son independientes.
Los tokens de API no pueden gestionarlos. Los detalles de paquetes y versiones muestran registros públicos `locks`.

Ambos modos congelan cambios. Los bloqueos de lectura también limitan los metadatos a administradores, moderadores,
propietarios y colaboradores, incluidos L0 y miembros vinculados de equipos globales. Nadie puede descargar archivos.
Los demás no ven versiones restringidas ni sus etiquetas en packuments completos o abreviados, búsquedas, perfiles o
recursos de equipo. Los metadatos filtrados desactivan la caché y nunca devuelven un `304` obsoleto.

Los bloqueos de versión congelan cambios de dist-tags asociados e impiden archivar, declarar obsoleto permanentemente
o eliminar todo el paquete. Los packuments completos pueden repetir metadatos bloqueados sin cambios. Se permiten
otras versiones con etiquetas que no muevan las de una versión bloqueada. Cualquier bloqueo congela el reemplazo del
packument del origen; los tarballs afectados en caché no caducan ni se recargan. Un repositorio bloqueado no puede
reconfigurarse ni eliminarse.

Las modificaciones denegadas devuelven `423` con `X-Renop-Error-Code: resource_locked`; las lecturas denegadas, `404`.
