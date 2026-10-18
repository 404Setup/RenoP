---
title: API del registro Maven
order: 4
category: Referencia de la API
description: Dominios de publicación verificados, equipos de dominio, catálogos de artefactos y acceso de clientes Maven
---

# API del registro Maven

Los repositorios Maven de RenoP usan espacios de nombres de dominio invertido verificados. El publicador reserva una
vez su dominio desde el menú de cuenta antes de subir artefactos a cualquier repositorio Maven. Las rutas Maven 2,
metadatos, firmas separadas y sumas de comprobación siguen siendo compatibles con Maven y Gradle.

Las subidas validan el ZIP de `.jar`, `.war`, `.ear`, `.aar` y `.zip`, incluidas todas las sumas de miembros y el final
del archivo.
Los TAR consumen el flujo completo sin comprimir, gzip, bzip2 o XZ, incluida terminación e integridad de compresión.
Los archivos almacenados y el contenido total decodificado admiten 512 MiB; cada archivo admite hasta `100000` entradas.
Los índices ZIP se validan antes de reservar memoria, dentro de 64 MiB, incluidos ZIP64 y archivos con prefijo. Se
admiten los directorios vacíos comprimidos válidos de Java JAR y se comprueba su contenido comprimido.
Los metadatos POM/XML y JSON/Gradle module deben analizarse completos dentro de 16 MiB; XML admite 256 niveles y
`1000000` tokens, sin resolver entidades externas.
Se rechaza contenido malformado antes de cuotas, cola de firmas o revisión. No se reescriben bytes firmados; firmas y
sumas complementarias conservan su tratamiento separado.

## Verificación del dominio

Crea un dominio con `POST /api/maven/domains`. RenoP devuelve un código de verificación de alta entropía y un destino
fijo para demostrar propiedad:

- Los espacios DNS usan un TXT en la raíz registrada. RenoP lee todos los valores TXT y acepta coincidencia exacta.
- `io.github.<account>` usa la biografía de un usuario público GitHub o la descripción de una organización pública.
- `io.gitlab.<account>` usa la biografía de un usuario público GitLab o la descripción de un grupo público.

Inicia la comprobación externa con `POST /api/maven/domains/:domain/verify`. Cada dominio admite un intento cada cinco
segundos. Un administrador puede usar `/verify/force`; esa excepción se registra en auditoría.

Un dominio verificado y su equipo son globales a la instancia. El mismo dominio publica en todos los repositorios
Maven sin repetir verificación, reserva ni invitaciones.

Una conexión reciente con GitLab.com también puede verificar automáticamente un espacio nuevo: la cuenta debe poseer
el espacio personal o un grupo de primer nivel, y la prueba debe tener menos de una hora. No bastan membresía pública,
propiedad de subgrupos ni instancias propias. Consulta [Acceso de terceros](../security/oauth-login.md).

## Permisos del dominio

Los equipos Maven pertenecen globalmente a dominios, no a repositorios ni artefactos individuales:

- L0: leer contenido público
- L1: publicar artefactos
- L2: gestionar versiones y descripciones
- L3: invitar y gestionar miembros
- L4: poseer y transferir el dominio

La API de miembros acepta entre uno y veinte nombres por petición. Las incorporaciones no administrativas crean
invitaciones en el centro de mensajes. Las transferencias conservan exactamente un propietario L4; no puede abandonar
el equipo antes de transferir la propiedad.

## Catálogo de artefactos

Usa `GET /api/maven/repositories/:repo/domains` para listar dominios con artefactos en un repositorio, y
`GET /api/maven/repositories/:repo/packages` para paginar o buscar su catálogo.
`GET /api/maven/repositories/:repo/package?group=...&artifact=...` devuelve detalles y versiones. Los miembros L2 pueden
actualizar descripciones y borrar versiones completas mediante los endpoints JSON correspondientes.

El detalle resume archivos primarios indexados, tamaños, fechas de modificación, sumas disponibles y cobertura de
firmas separadas. Devuelve hasta 64 archivos primarios por versión. Si el último POM indexado no supera 2 MiB, RenoP
transmite y analiza proyecto, organización, licencias, desarrolladores, control de código, incidencias, padre y
dependencias directas. Estas se limitan a 128 entradas; sumas y firmas no cuentan como archivos primarios.

Un miembro L2-L4 o administrador puede mantener un README Markdown separado a nivel de paquete mediante el endpoint
de actualización. Admite 512 KiB, solo se devuelve en el detalle y se renderiza con la lista compartida de elementos
y URL permitidos. La descripción breve del POM o catálogo sigue siendo un campo distinto.

Los repositorios Maven heredados se incorporan al catálogo de dominios al actualizar. Los dominios importados se
verifican, pero no reciben miembros automáticamente; un administrador debe asignar acceso antes de publicar de nuevo.
Los espejos configurados siguen resolviendo artefactos ausentes.

## Diseños y repositorios de archivos

Maven usa por defecto la interfaz de catálogo de dominios. Un administrador puede cambiar al árbol clásico de archivos
y volver después. Solo cambia la presentación: se rechazan rutas arbitrarias y se sigue exigiendo un dominio verificado
y una ruta válida de artefacto o metadatos Maven.

El formato separado `files` está destinado a contenido no estructurado. Admite subida directa, reemplazo, borrado,
almacenamiento S3 y espejos. No genera sumas ni POM, ni procesa firmas OpenPGP.

## Acceso de clientes Maven

Las lecturas y publicaciones usan `/{repo}/{maven-path}`. Autentica Maven o Gradle con un token que tenga
`repository:read` y/o `repository:publish`; Basic rechaza contraseñas de cuenta. La visibilidad del repositorio controla
la lectura; la membresía de dominio verificado y el nivel L0-L4 de la cuenta controlan modificaciones. El listado
completo de endpoints y esquemas está en `web/assets/openapi.yaml`.

## Bloqueos de recursos

Los administradores y moderadores de ese repositorio gestionan bloqueos de artefactos o versiones con cookie activa:

- `PUT /api/maven/repositories/{repo_name}/package/locks?group={group}&artifact={artifact}`
- `DELETE /api/maven/repositories/{repo_name}/package/locks?group={group}&artifact={artifact}`

```json
{"version":"1.2.3","mode":"read","reason":"trojan"}
```

Omite `version` o usa una cadena vacía para bloquear el artefacto. DELETE acepta `{"version":"1.2.3"}` y elimina solo
ese bloqueo manual; los del sistema son independientes. No admite tokens de API. La interfaz traduce los motivos
públicos: `hold`, `prohibited`, `expired`, `trojan`, `abuse`, `dmca`, `reup`, `squatting` y `quality`.

Ambos modos congelan escrituras. `write` conserva descargas almacenadas; `read` también limita metadatos a
administradores, moderadores, propietarios y colaboradores del dominio, incluidos L0, y miembros de cualquiera de los
equipos globales vinculados. Nadie puede descargar bytes, POM, firmas ni sumas. Los autorizados ven detalles del
catálogo
y `maven-metadata.xml` analizado; otros no descubren el recurso restringido en catálogos, búsquedas, directorios,
versiones ni estadísticas. El XML compartido omite versiones ocultas y ajusta latest/release sin alterar el archivo
almacenado.

Los bloqueos abarcan complementos arbitrarios y archivos SNAPSHOT con fecha. Los bytes congelados no caducan ni se
recargan de espejos. No se sobrescriben metadatos compartidos con una versión bloqueada; también se impiden la
obsolescencia del artefacto completo y la reconfiguración o borrado del repositorio. El detalle expone `locks`,
`moderator`, `member` y `version_locked`. Las modificaciones denegadas devuelven `423` con
`X-Renop-Error-Code: resource_locked`; las lecturas denegadas, `404`.

Borrar una versión valida todos los segmentos de coordenadas antes de cambiar almacenamiento; se rechazan separadores
de ruta y alias de directorios con puntos.

Los artefactos y dominios vinculados heredan bloqueos de equipos globales. Las respuestas de dominio incluyen `locks`
públicos. Un dominio bloqueado congela verificación, membresía, transferencias, cierre y publicación, incluso archivos
y metadatos no catalogados. El bloqueo de lectura conserva metadatos para colaboradores existentes y moderadores
autorizados, pero impide todos los bytes. Un subdominio verificado independientemente conserva su autoridad. Las
membresías y permisos se mantienen durante el bloqueo y se restauran cuando se eliminan todas las restricciones
aplicables.

Los administradores del sistema y moderadores globales gestionan un dominio en todos los repositorios con sesión activa:

- `PUT /api/maven/domains/{domain}/locks`
- `DELETE /api/maven/domains/{domain}/locks`

```json
{"mode":"write","reason":"hold"}
```

PUT acepta el cuerpo siguiente; DELETE acepta `{}`. Ambos devuelven `204`. Ni tokens de API ni moderadores limitados a
repositorios gestionan dominios globales. Eliminar un bloqueo manual conserva los del sistema y equipos heredados.
El detalle incluye `moderator` para la petición actual; páginas públicas, de cuenta y de repositorio comparten el
control. Cambios, migraciones y borrado de repositorios también comprueban espacios bloqueados presentes solo en disco
o en el índice de archivos.

## Salud y recuperación del dominio

RenoP comprueba dominios registrados mediante RDAP con el [arranque de IANA](https://data.iana.org/rdap/dns.json).
Comprueba hasta 16 dominios pendientes por minuto; las comprobaciones correctas se programan cada seis horas y las
no disponibles se repiten tras 15 minutos.

| Estado del registro                                                                               | Motivo público de bloqueo |
|---------------------------------------------------------------------------------------------------|---------------------------|
| `serverHold`, `clientHold`                                                                        | `hold`                    |
| `pendingDelete`, `restorable`, `redemptionPeriod`, `pendingRestore` o fecha de caducidad superada | `expired`                 |
| `clientRenewProhibited`, `serverRenewProhibited`, `renew prohibited`                              | `prohibited`              |

Se aceptan equivalentes RDAP separados por espacios. Un fallo del proveedor no elimina restricciones ni amplía una
caducidad conocida. Un registro no disponible no puede completar una comprobación nueva. La verificación de pruebas
y la aprobación administrativa de reclamaciones necesitan un resultado saludable.

Para `io.github.<account>` y `io.gitlab.<account>`, RenoP comprueba la cuenta pública en vez de la caducidad del
registro.
La verificación guarda su ID numérico inmutable y si es usuario u organización/grupo. Una cuenta ausente congela la
publicación; un cambio de ID o tipo se considera disputa aunque el nombre siga igual. Los espacios heredados
verificados sin ID necesitan una nueva prueba antes de restaurar permisos.

El bloqueo de salud congela el dominio y su contenido conservando descargas y membresías. El primer bloqueo rota el
código. Tras restaurar la cuenta o dominio externo, su propietario L4 actual debe publicar la nueva prueba y seleccionar
**Solicitar recuperación**, que llama a `POST /api/maven/domains/{domain}/redeem` con la cookie activa `renop_session`.
Se admite un intento cada cinco segundos. Una comprobación saludable en segundo plano no restaura control por sí sola.
La recuperación solo elimina el bloqueo de salud; se mantienen restricciones independientes manuales, del sistema y de
equipos. La respuesta expone `health` con estado, fechas de comprobación y caducidad, identidad, bloqueo y liberación.

## Artefactos de dominios liberados

Los bloqueos de seguridad reservan el nombre dos años naturales por defecto. Los [ajustes de dominio](settings.md)
configuran entre 1 y 100 meses o años; cambiarlo afecta a futuros bloqueos. El cierre voluntario mantiene su reserva
separada de 31 días. Tras liberarlo, un nuevo solicitante debe demostrar propiedad y obtener aprobación administrativa,
incluida una comprobación de salud reciente.

Los artefactos históricos, incluidos archivos indexados antes no catalogados, conservan descargas, pero siguen
bloqueados para escritura tras reclamar el dominio. Los nombres nuevos pueden publicarse una vez aprobado el dominio.
El propietario actual solicita acceso desde la página del artefacto antiguo mediante
`POST /api/tickets/maven-restorations`. Debe aprobar un moderador del repositorio o administrador. La aprobación
revalida reclamación y propietario actuales, restaura solo ese artefacto y lo vincula al equipo actual del dominio.
Los artefactos de espejo u obsoletos permanentemente no se restauran.
Consulta [API de tickets y revisiones](tickets.md).

Preparar una reclamación transmite metadatos Disk o S3 con un plazo de un minuto. Un fallo o vencimiento deja la
reclamación actual intacta. Las publicaciones pendientes siguen en su flujo de revisión y no se importan al catálogo
público.

Las páginas ofrecen Gestionar equipo del dominio a administradores y colaboradores L3/L4. Abre la página existente del
equipo; los cambios se aplican a todos los paquetes del dominio, incluidos los heredados. Las coordenadas largas se
ajustan aparte de los botones. Los datos del artefacto y último POM usan todo el ancho; los formatos de dependencias
admiten cambio animado y navegación por teclado.

El diálogo permite quitar directamente el bloqueo manual del recurso seleccionado. Las restricciones heredadas se
cambian en el dominio o equipo global; los bloqueos de seguridad mantienen sus flujos de recuperación y restauración.

Catálogo y detalle incluyen bloqueos del paquete y restricciones heredadas. La interfaz muestra una insignia y una
acción explícita Desbloquear para el bloqueo manual elegido. Desbloquear solo elimina ese bloqueo; no elimina los del
padre ni del sistema.

Todas las API de bloqueo admiten `reason: custom` con `reason_text` no vacío, de hasta 256 caracteres. El texto es
visible
para usuarios autorizados, se renderiza como texto sin formato y no admite caracteres de control. Omite `reason_text`
para motivos predefinidos.

```json
{"mode":"write","reason":"custom","reason_text":"Awaiting source verification"}
```
