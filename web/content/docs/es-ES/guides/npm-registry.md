---
title: Registro npm
order: 4
category: Guías
description: Reserva paquetes y usa npm, pnpm, Yarn o Bun con RenoP
---

# Guía del registro npm

Crea un repositorio con formato `npm` y reserva cada paquete desde su página antes de publicar. RenoP no permite
que el cliente cree implícitamente un nombre de paquete. Los ejemplos usan el repositorio `javascript` y
el paquete `@example/library`.

## Configurar un cliente

Crea un token de API con caducidad y ámbitos de lectura y publicación. Añade ciclo de vida o administración de
equipos solo si la automatización lo necesita. Para un registro dedicado, añade al `.npmrc` del proyecto o usuario:

```ini
registry=https://packages.example.com/javascript/
//packages.example.com/javascript/:_authToken=${RENOP_NPM_TOKEN}
always-auth=true
```

Para dirigir solo un ámbito a RenoP, conserva el registro predeterminado y configura ese ámbito por separado:

```ini
@example:registry=https://packages.example.com/javascript/
//packages.example.com/javascript/:_authToken=${RENOP_NPM_TOKEN}
always-auth=true
```

Usa HTTPS fuera de una red local de desarrollo confiable. Para automatizar npm y como contraseña Basic usa un token
de API; Basic no acepta contraseñas de cuentas.

## Preparar y publicar un paquete

El nombre reservado y `name` de `package.json` deben coincidir exactamente. Las versiones usan versionado semántico
y son inmutables después de publicarse correctamente.

```json
{
  "name": "@example/library",
  "version": "1.0.0",
  "description": "Example library",
  "publishConfig": {
    "registry": "https://packages.example.com/javascript/"
  }
}
```

Publica y consume el paquete con cualquier cliente compatible:

```bash
npm publish
npm install @example/library
pnpm add @example/library
yarn add @example/library
bun add @example/library
```

RenoP valida el tarball gzip acotado, exige que `package/package.json` coincida con la solicitud, calcula los valores
de integridad SHA-1 y SHA-512 compatibles con npm y confirma el archivo solo tras superar la validación.

Con cualquiera de las políticas de revisión habilitada, crear un paquete devuelve `202 Accepted` sin reservar el nombre
hasta su aprobación. Con `new_packages`, los siguientes `npm publish` son normales. Con `every_version`, publicar
correctamente también abre una revisión: la versión no aparece en packuments ni rutas de tarballs. Un moderador del
repositorio o administrador revisa conjuntamente el manifiesto inmutable, las etiquetas y el tarball.

## Visibilidad y equipos

Los paquetes públicos siguen la visibilidad del repositorio. Los privados deben tener ámbito y exigen pertenencia
explícita al paquete o acceso administrativo. L0 lee, L1 publica versiones, L2 administra versiones y metadatos,
L3 administra el equipo y L4 es propietario. Quitar o degradar miembros no puede dejar el paquete sin un propietario L4.

Invita cuentas RenoP existentes desde la página del paquete. Las invitaciones son acciones duraderas del centro
de mensajes. Un paquete replicado carece de equipo local, muestra el origen externo y solo permite descargas.

## Etiquetas, obsolescencia y retirada

Los comandos npm habituales administran etiquetas de distribución y metadatos de obsolescencia:

```bash
npm dist-tag add @example/library@1.0.0 stable
npm deprecate @example/library@1.0.0 "Use version 2"
npm unpublish @example/library@1.0.0
```

Retirar una versión deja una marca de eliminación y borra su tarball, pero el número no se puede reutilizar.
Eliminar un paquete marca todas sus versiones y mantiene reservado el nombre.

## Réplicas externas

Un repositorio npm puede actuar como proxy de un registro externo ordenado. Los nombres exactos y reglas `@scope/*`
limitan el acceso. Los packuments actualizados son acotados, se agrupan actualizaciones concurrentes, las URL locales
sustituyen a las externas y las versiones desaparecidas del origen se retiran del catálogo local.
Los paquetes descubiertos mediante réplicas no admiten publicaciones locales.

## Bloqueos de recursos

Las páginas de paquetes y versiones muestran motivos de bloqueo públicos traducidos. Administradores y moderadores
gestionan bloqueos manuales desde ellas. Los de escritura congelan cambios; los de lectura limitan metadatos al
personal y colaboradores actuales y bloquean todas las descargas. Quitar uno manual no elimina restricciones del
sistema.

Las versiones bloqueadas conservan sus etiquetas y bloquean cambios de ciclo de vida de todo el paquete.
Publica otras versiones con una etiqueta separada si una existente apunta a una versión bloqueada.
Las actualizaciones de réplicas preservan el contenido bloqueado. Consulta la [API npm](/api/npm) para rutas y códigos.

La navegación descarta respuestas y actualizaciones de bloqueo obsoletas para que no sobrescriban la página de otro
paquete.
