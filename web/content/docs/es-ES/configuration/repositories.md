---
title: Repositorios y réplicas
order: 2
category: Configuración
description: Motores, visibilidad, réplicas externas, migración y almacenamiento S3
---

# Repositorios y réplicas

Las definiciones se guardan en la base de datos y se editan desde administración. En la primera actualización,
RenoP importa `repositories.yaml`, o `RENOP_REPOSITORIES`, solo sin instantánea existente, y archiva el origen
como `repositories.yaml.migrated.<id>`. Entrada inválida detiene el arranque sin sustituirlo. Una instantánea
existente siempre prevalece, incluso vacía. Las instalaciones nuevas no tienen repositorios ni crean YAML.
Copia la base de datos y protege el archivo migrado, que puede contener credenciales S3 o de réplicas.
El nombre es una etiqueta inmutable en minúsculas y el primer segmento de URL.

Crea explícitamente repositorios nuevos desde administración. Instantáneas existentes e importaciones antiguas
conservan los configurados.

## Ejemplo de migración antigua

```yaml
repositories:
  releases:
    name: releases
    format: maven
    visibility: PUBLIC
    allow_redeployment: false
    require_gpg_signature: true
    publication_review: every_version
    download_statistics: true
    mirrors: []
  crates:
    name: crates
    format: cargo
    visibility: PUBLIC
    mirrors: []
  containers:
    name: containers
    format: docker
    visibility: PRIVATE
    allow_redeployment: false
    mirrors: []
```

## Campos del repositorio

| Campo                   | Predeterminado | Descripción                                                                                                               |
|:------------------------|:---------------|:--------------------------------------------------------------------------------------------------------------------------|
| `name`                  | Obligatorio    | Nombre inmutable y prefijo URL                                                                                            |
| `format`                | `maven`        | `maven`, `maven-classic`, `files`, `npm`, `cargo`, `docker`, `conan`, `conda`, `conda-native`, `apk`, `apt`, `rpm`, `yum` |
| `visibility`            | `PUBLIC`       | `PUBLIC`, `HIDDEN` o `PRIVATE`                                                                                            |
| `allow_redeployment`    | `false`        | Republicación Maven o sustitución files/Docker cuando sea compatible                                                      |
| `require_gpg_signature` | `false`        | Exige verificación OpenPGP separada para Maven                                                                            |
| `publication_review`    | `off`          | Revisión Maven/npm/Cargo/Docker: `off`, `new_packages` o `every_version`                                                  |
| `download_statistics`   | Según motor    | Activa para Maven/npm/Cargo/Docker; `files` sin estructura participa opcionalmente                                        |
| `mirrors`               | `[]`           | Orígenes externos ordenados                                                                                               |
| `s3`                    | Omitido        | Almacenamiento S3 específico                                                                                              |

En npm y Docker, `new_packages` revisa crear antes de reservar nombre; `every_version` revisa además cada versión
o manifiesto. Maven y Cargo no crean paquetes vacíos, así que `new_packages` revisa la primera publicación.
Las réplicas omiten revisiones en todos los motores.

`maven-classic` cambia solo la interfaz y mantiene reglas Maven. `files` no genera sumas, POM ni validación de firmas.
Maven puede migrar a `files` y volver sin mover objetos; volver reconstruye catálogo y restaura políticas guardadas.
Se conserva el interruptor efectivo de estadísticas de descarga.

Cargas y réplicas en `files` conservan archivos vecinos aunque la ruta contenga `SNAPSHOT` o termine en `.md5`,
`.asc` o `-javadoc.jar`. Limpieza de versiones y extracción Javadoc solo se aplican a Maven.

La revisión admite Maven, npm, Cargo, Docker y recursos nativos gestionados. Maven fuerza `allow_redeployment` a
`false`; npm conserva la transacción inmutable de versión y etiquetas. Archivos locales permanecen ocultos hasta
aprobar un moderador o administrador; las réplicas nunca se revisan. Revisiones pendientes impiden reconfigurar,
eliminar o migrar el motor del repositorio.

`npm` exige reserva antes de publicar, guarda versiones semánticas inmutables y etiquetas, admite privados con
ámbito y equipos L0-L4 y replica nombres exactos o patrones `@scope/*`.

### Visibilidad

- **PUBLIC**: Lectura y descubrimiento anónimos.
- **HIDDEN**: Se omite de catálogos anónimos y sin privilegios y de membresías de perfiles. Administradores y lectores
  con permiso explícito del navegador lo descubren; rutas exactas conocidas siguen siendo legibles.
- **PRIVATE**: Lecturas, listados y escrituras requieren autorización explícita. Imágenes Docker privadas exigen
  además membresía L0-L4 de imagen.

## Réplicas externas

Si falta un objeto local, RenoP puede transmitirlo desde una réplica habilitada ordenada. Puede persistirlo sin
cargar todo el cuerpo. Cargo y Docker impiden creación local si existe un nombre externo aplicable.

```yaml
mirrors:
  - name: "central"
    url: "https://repo1.maven.org/maven2"
    persist: true
    cache_ttl_secs: 86400
    negative_cache: true
    timeout_secs: 30
    proxy: ""
    allow_artifacts: []
    deny_artifacts: []
```

| Campo             | Predeterminado | Descripción                                  |
|:------------------|:---------------|:---------------------------------------------|
| `name`            | Obligatorio    | Nombre único en el repositorio               |
| `url`             | Obligatorio    | URL base externa                             |
| `persist`         | `true`         | Guarda respuestas correctas en el backend    |
| `cache_ttl_secs`  | `86400`        | Vida de caché positiva                       |
| `negative_cache`  | `true`         | Guarda ausencias externas compatibles        |
| `timeout_secs`    | `30`           | Tiempo de espera por solicitud               |
| `proxy`           | `""`           | Ruta global, `direct` o nombre exacto        |
| `allow_artifacts` | `[]`           | Reglas permitidas por formato                |
| `deny_artifacts`  | `[]`           | Reglas de denegación por formato; prevalecen |

Las credenciales usan campos estructurados de autorización; no incluyas secretos en `url`.

## Almacenamiento compatible con S3

Cada repositorio usa disco o backend S3 independiente. Cambiar almacenamiento o motor se serializa con cargas,
eliminaciones, confirmaciones GPG y escrituras de réplicas mediante su barrera.

```yaml
s3:
  enabled: true
  endpoint: "https://s3.us-east-1.amazonaws.com"
  bucket: "my-renop-bucket"
  key_prefix: "releases/"
  region: "us-east-1"
  access_key_id: "YOUR_ACCESS_KEY"
  secret_access_key: "YOUR_SECRET_KEY"
  force_path_style: false
  redirect_downloads: false
```

MinIO suele necesitar `force_path_style`. Con `redirect_downloads: true`, RenoP autoriza y devuelve redirección
prefirmada temporal; si no, transmite el objeto a través del servidor.

`capacity_limit_bytes` limita bytes instalados por repositorio; `0` no limita. La interfaz lo edita en MiB.
Confirmaciones Disk y S3 cuentan artefactos, sumas generadas, revisiones pendientes y caché externa, no temporales
de preparación. Se reserva antes de confirmar para compartir límite entre cargas concurrentes. Excesos devuelven
`507 repository_capacity_exceeded`; una respuesta externa válida aún se transmite sin guardarla. Bajar límite
bajo uso actual conserva lecturas. Tras cambios ajenos a RenoP, reconstruye índice o reinicia para medir.
Omitir este campo opcional conserva el límite en clientes antiguos.

## Repositorios de paquetes nativos

Conan admite revisiones de recetas y binarios mediante su cliente. Conda y Conda native aceptan `.conda` y
`.tar.bz2` en carpetas de plataforma como `noarch/` y generan `repodata.json`. APK genera `APKINDEX.tar.gz` junto
a paquetes de arquitectura como `x86_64/`. apt acepta `.deb`, genera `Packages`, `Packages.gz` y
`dists/<suite>/Release` y asigna `pool/<component>/` al componente. rpm/yum genera `repodata/repomd.xml` y sus
metadatos.

Reserva cada recurso nativo antes de cargar. La identidad viene de metadatos o referencias Conan, sin prefijo
de equipo global. L0 lee, L1 publica, L2 sustituye o elimina versiones, L3 administra ajustes y miembros y L4
es propietario; debe conservarse al menos uno. Escribir el repositorio no concede acceso a otro recurso.
Los repositorios nativos de réplicas solo admiten descargas.

`new_packages` revisa la primera publicación tras reservar; `every_version`, cada versión nativa o revisión Conan.
Firmas incompletas y revisiones pendientes no aparecen en descargas ni índices, incluso tras reiniciar. APK exige
clave RSA PEM del editor y firma nativa válida sobre control y datos; RPM exige OpenPGP de confianza sobre datos
directamente o mediante resumen firmado. Configura la clave pública en el recurso. APT firma índices, no cada `.deb`;
Conda usa resúmenes nativos y no exige otra carga `.asc`.

Las cargas nuevas no sustituyen índices generados. Metadatos antiguos existentes se conservan hasta eliminarlos
un administrador. Un índice automático admite 10 000 paquetes; divide colecciones mayores entre repositorios o
subcarpetas nativas. Cargas admiten 8 GiB y 256 archivos sin publicar por recurso, 16 384 por instancia.
Artefactos antiguos sin catálogo siguen legibles; un administrador debe tratarlos antes de una carga gestionada
que entre en conflicto.

Metadatos APK, apt y rpm generados se firman con claves persistentes independientes en ajustes privados. Se sirven
claves públicas en `renop.rsa.pub`, `renop.asc` y `repodata/repomd.xml.key`, respectivamente. apt sirve además
`InRelease` y `Release.gpg`; rpm, `repomd.xml.asc`. Importa claves antes de los comandos del navegador.
Las firmas de paquetes rpm siguen siendo del editor y necesitan sus claves.

Conan exige manifiesto oficial de su extensión de firma y OpenPGP. Instala `scripts/conan/sign.py` en
`<CONAN_HOME>/extensions/plugins/sign/sign.py`, registra clave pública del recurso y define `RENOP_CONAN_GPG_KEY`
con huella privada y `RENOP_CONAN_GPG_KEYRING` con llavero público binario de confianza para `gpgv`.
Las cargas quedan ocultas hasta llegar todos los archivos y firma. Reintentos de bytes idénticos publicados son
idempotentes.

```sh
conan cache sign "PACKAGE/*"
conan upload "PACKAGE/*" --remote "REPOSITORY" --confirm
```

## Contenido compartido de archivos

Archivos Disk idénticos comparten contenido inmutable mediante enlaces duros y conservan rutas lógicas. Escribir
sustituye atómicamente; eliminar una ruta preserva otras referencias. Una tarea de fondo examina archivos existentes
por lotes, omite repositorios ocupados y pausa entre lotes. Índices mutables, temporales y cachés externas Disk
caducables conservan archivos independientes.

Datos S3 de al menos 64 KiB usan referencias lógicas a contenido compartido; objetos menores permanecen directos.
Resúmenes y referencias persisten en el índice privado. Registros conocidos evitan consultas repetidas. Objetos
antiguos sin resumen fiable no se modifican hasta una carga o descarga completa mediante RenoP; deduplicar en
segundo plano no los descarga solo para comparar. Reconstruir índice puede usar LIST y verificar una vez metadatos
faltantes. Recoger usa la cola indexada de reclamación, no barridos repetidos del bucket.

Una copia completa incluye `.renop-content-v1` privado, objetos de repositorios e índice. Despliegues independientes
deben usar prefijos distintos. Contenido sin referencias se reclama tras un plazo de gracia. Capacidad y cómputo
de descargas siguen tamaños lógicos independientemente de la compartición física.
