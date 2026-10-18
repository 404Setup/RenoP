---
title: API del registro Cargo
order: 5
category: Referencia de la API
description: Endpoints del índice disperso de Cargo, publicación, descarga y retirada de crates
---

# API del registro Cargo

RenoP implementa las especificaciones Cargo Registry y Sparse Index.

## Configuración del índice disperso (`config.json`)

- **Ruta**: `GET /{repo}/config.json` o `GET /{repo}/index/config.json`
- **Descripción**: Cargo lo consulta al conectarse inicialmente para descubrir los endpoints.

### Respuesta JSON

```json
{
  "dl": "http://localhost:3000/{repo}/api/v1/crates",
  "api": "http://localhost:3000/{repo}",
  "auth-required": false
}
```

---

## Metadatos del índice disperso

- **Ruta**: `GET /{repo}/index/{prefix}/{crate_name}`
- **Descripción**: Devuelve metadatos de crates como JSON por líneas, siguiendo las reglas estándar de partición del
  índice Cargo.

---

## Publicar un crate

- **Ruta**: `PUT /{repo}/api/v1/crates/new`
- **Autenticación**: Token obligatorio (`Authorization: <token>`).
- **Cuerpo**: Longitud JSON de 4 bytes little-endian, metadatos JSON, longitud del archivo de 4 bytes little-endian y
  contenido binario `.crate`.
- **Conflictos de nombre**: La primera publicación devuelve `409 Conflict` si el nombre normalizado existe localmente
  o en un espejo aplicable y activo. Una comprobación de origen inconcluyente devuelve `503 Service Unavailable`.

Para publicaciones locales, RenoP lee `package.readme` del `Cargo.toml` validado y extrae el archivo declarado sin
almacenar el crate completo en memoria. El detalle de paquete expone hasta 512 KiB de Markdown, renderizado por el
navegador mediante la lista compartida de elementos y URL permitidos. Catálogos y búsquedas no cargan cuerpos README.

---

## Descargar un crate

- **Ruta**: `GET /{repo}/api/v1/crates/{crate_name}/{version}/download`
- **Respuesta**: Archivo binario `.crate` (`application/x-tar`).

---

## Retirar y rehabilitar

- **Retirar**: `DELETE /{repo}/api/v1/crates/{crate_name}/{version}/yank`
- **Rehabilitar**: `PUT /{repo}/api/v1/crates/{crate_name}/{version}/unyank`
- **Autenticación**: Propietario del crate o administrador.

## Bloqueos de recursos

Los administradores y moderadores de ese repositorio usan `PUT /{repo}/api/v1/crates/{crate_name}/locks` con cookie de
sesión activa del navegador. Los tokens de API y credenciales de paquetes no pueden gestionar bloqueos.

```json
{"version":"1.2.3","mode":"read","reason":"trojan"}
```

Omite `version` o usa `""` para bloquear el paquete. Los modos son `write` y `read`. Los motivos públicos y localizados
son `hold`, `prohibited`, `expired`, `trojan`, `abuse`, `dmca`, `reup`, `squatting` y `quality`.
El éxito devuelve `{"ok":true}`. Para quitar exactamente un bloqueo manual, envía
`DELETE /{repo}/api/v1/crates/{crate_name}/locks` con `{"version":"1.2.3"}`.

Los bloqueos de escritura congelan modificaciones y actualizaciones de origen, conservando descargas almacenadas.
Los de lectura también impiden todas las descargas y vistas previas de documentación, incluso al personal.
Los metadatos siguen visibles para administradores, moderadores, propietarios y colaboradores, incluidos miembros L0
y de equipos globales vinculados. Otros usuarios no ven el paquete o versión bloqueados en metadatos, índice disperso,
búsquedas, perfiles ni listas de recursos de equipo.

Los metadatos de paquetes y versiones exponen registros públicos `locks` con `mode`, `reason`, `source` y `locked_at`.
Los bloqueos manuales y del sistema son independientes; quitar uno manual conserva restricciones del sistema.
Las modificaciones devuelven `423` con `X-Renop-Error-Code: resource_locked`; las lecturas denegadas, `404`.
Una versión bloqueada impide archivar, declarar obsoleto y eliminar todo el paquete, pero permite publicar otras
versiones. No se permite reconfigurar ni eliminar repositorios mientras tengan bloqueos de recursos.
