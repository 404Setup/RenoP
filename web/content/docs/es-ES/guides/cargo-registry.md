---
title: Registro Cargo (Rust)
order: 2
category: Guías
description: Crea un repositorio Cargo y configura índice disperso, publicación, propiedad y Cargodoc
---

# Guía del registro Cargo (Rust)

Crea un repositorio con formato `cargo` antes de configurar los clientes. Los ejemplos usan el nombre `crates`.
RenoP implementa el protocolo de índice disperso de Cargo y transmite archivos de crates sin clonar un índice Git.

## Configurar Cargo (`.cargo/config.toml`)

```toml
[registries.renop]
index = "sparse+http://localhost:3000/crates/"

# Optional: replace default crates.io upstream
# [source.crates-io]
# replace-with = "renop"
# [source.renop]
# registry = "sparse+http://localhost:3000/crates/"
```

Usa HTTPS en producción. `config.json` del repositorio anuncia rutas de descarga y API. Un repositorio privado
establece `auth-required` y exige credenciales para leer el índice y los crates.

## Autenticación

Crea un token de API dedicado con caducidad. Los ámbitos habituales son `repository:read`, `repository:publish` y
`package:create` para la primera publicación. Añade `package:lifecycle` para archivo o retirada y `team:manage`
para administrar propietarios.

```bash
cargo login --registry renop
# Paste your RenoP token when prompted
```

Cargo guarda el valor en `~/.cargo/credentials.toml`:

```toml
[registries.renop]
token = "your_renop_token"
```

El token se envía como valor completo de `Authorization`. RenoP sigue intersectando sus ámbitos y restricciones
de destino con los permisos actuales de la cuenta sobre el repositorio y el equipo del paquete.

## Dependencias y publicación

### Añadir una dependencia (`Cargo.toml`)

```toml
[dependencies]
my-crate = { version = "0.1.0", registry = "renop" }
```

### Publicar un crate

```bash
cargo publish --registry renop
```

La primera publicación satisfactoria reserva el nombre normalizado y concede L4 al editor. RenoP rechaza nombres
existentes localmente o en una réplica habilitada aplicable. Si la comprobación externa es inconcluyente, responde
con `503` sin reservar el paquete. Las versiones posteriores requieren el nivel de publicación del equipo.

Con revisión de publicaciones habilitada, `cargo publish` devuelve `202 Accepted` tras guardar el archivo. El crate
no aparece en el índice disperso ni en el catálogo público hasta que un moderador del repositorio o administrador
lo apruebe. Con `new_packages`, esto se aplica hasta que exista una versión visible. Los crates de réplicas omiten la
revisión.

### Buscar, retirar y restituir versiones

```bash
# Search crates
cargo search --registry renop my-crate

# Yank a version
cargo yank --registry renop --version 0.1.0 my-crate

# Unyank
cargo yank --registry renop --undo --version 0.1.0 my-crate
```

Los propietarios administran colaboradores L0-L4 e invitaciones desde la página del paquete. Los crates de réplicas
se identifican como contenido externo, no tienen propietario local y solo se descargan hasta que se publique
localmente un nombre distinto disponible.

## Cargodoc

Cuando se carga documentación, RenoP valida y extrae rustdoc a un visor aislado. Habilita Cargodoc y establece sus
límites de tamaño en los ajustes del sistema.

URL de acceso: `http://localhost:3000/cargodoc/{repo}/{crate}/{version}/index.html`

## Bloqueos de recursos

Los administradores y moderadores pueden bloquear un paquete o una versión desde su página y elegir un motivo
público. El bloqueo de escritura congela cambios; el de lectura limita además los metadatos al personal y
colaboradores y bloquea todas las descargas y vistas Cargodoc. Los miembros conservan acceso a metadatos, no permiso
para modificar contenido bloqueado. Quitar un bloqueo manual mantiene los del sistema. Se puede publicar una
versión no bloqueada aunque otra esté bloqueada; las operaciones que reescriben todo el paquete siguen impedidas.

Consulta la [API Cargo](/api/cargo) para solicitudes de bloqueo, motivos y códigos de respuesta.
