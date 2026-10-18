---
title: API de tickets
order: 13
category: Referencia de la API
description: Los tickets reúnen comentarios, sugerencias, denuncias, transferencias de propiedad y aprobación de publicaciones en un flujo duradero. El centro de tickets sustituye al de revisiones y conserva los identificadores y publicaciones pendientes.
---

# API de tickets

Los tickets reúnen comentarios, sugerencias, denuncias, transferencias de propiedad y aprobación de publicaciones en
un flujo duradero. Su centro sustituye al antiguo centro de revisiones y conserva los ID y publicaciones pendientes.

## Ámbito y credenciales

Todas las rutas requieren una cookie activa `renop_session` del navegador. Se rechazan credenciales Basic, tokens de
API Bearer y tokens de sesión sin esa cookie. Abre `/account/tickets`; los enlaces `/account/reviews` redirigen allí.

Los moderadores ven cualquier estado dentro de su ámbito, incluida la fase de equipo. Los administradores del sistema
ven todos los ámbitos. Los miembros T3/T4 solo gestionan flujos de propiedad y creación asignados a su equipo.
La aprobación de equipo sigue precediendo a la del repositorio. El historial usa la identidad inmutable del solicitante.

El personal autorizado puede ver identidades de otros empleados dentro del ticket. Los solicitantes nunca reciben
`assignee`, `escalated_by` ni `decided_by`. Una cuenta denunciada no puede leer ni gestionar su denuncia aunque sea
administradora; tampoco recibe la identidad del denunciante ni acceso al ticket.

Los avisos pendientes siguen la fase actual. Los resultados finales se notifican al solicitante mediante mensajes y,
si está activo, correo en su idioma. El denunciado solo recibe un aviso separado al completar con `upheld`; incluye
recurso y resultado, pero no ID del ticket, denunciante, personal ni texto privado. Desestimación y retirada no le
notifican. Los identificadores existentes de escenas de correo siguen siendo compatibles.

La auditoría de denuncias omite identidades de cuenta, operador, sesión e IP; la atribución al personal permanece
dentro de los tickets autorizados.

## Enviar comentarios, sugerencias o denuncias

POST /api/tickets acepta `kind` (`feedback`, `suggestion` o `report`), `title` (1–160 caracteres), `body` (1–8000)
y `repository` opcional. El JSON admite 48 KiB. Cada cuenta tiene hasta 16 solicitudes de soporte pendientes y 24 nuevas
por 24 horas; todos los flujos comparten un límite global de 4096 pendientes.

Una denuncia también necesita `target`: `format`, `repository`, `name` y `version` opcional. Los formatos son `user`,
`superteam`, `maven-domain`, `maven`, `cargo`, `npm` y `docker`. Los recursos globales omiten repositorio. Los paquetes
deben coincidir con el formato y acceso de lectura actual. Puedes denunciar otra cuenta, paquete o versión visible,
dominio o equipo; se rechazan recursos propios, ocultos y denuncias pendientes duplicadas.

La creación devuelve `201`, el ticket y `Location`. La denuncia registra a los propietarios mediante ID inmutables.
Marcar `upheld` no suspende cuentas ni bloquea paquetes automáticamente: aplica primero la acción de moderación
correspondiente antes de registrar un resultado con sanción.

```json
{"kind":"report","title":"Package report","body":"Please investigate this version.","target":{"format":"npm","repository":"npm","name":"@platform/tool","version":"1.0.0"}}
```

## Asignar, escalar y resolver

POST /api/tickets/{id}/action acepta `action`: `claim`, `release`, `escalate`, `process`, `complete` o `close`.
El personal debe asignarse el ticket antes de procesarlo o decidir. La asignación es atómica; otros empleados pueden
leer, pero no procesarlo. Un administrador puede usar `force: true` para asumir el ticket de un moderador, pero no
desplazar a otro administrador que no lo haya liberado.

Escalar libera el ticket y restringe la siguiente asignación a administradores. Uno puede escalar a otro administrador.
Se permiten tres escalados; tras el tercero, el siguiente asignado debe terminar, sin liberar, escalar de nuevo ni
permitir toma forzada. La aprobación de equipo libera la asignación para la fase de repositorio.

En soporte, `process` registra tratamiento sin aviso final; `complete` termina y `close` cierra. Requieren `response`
no vacío de hasta 4096 caracteres. Comentarios y sugerencias usan `outcome: resolved`; denuncias, `upheld` o
`dismissed`;
el cierre registra `closed`. El JSON de acción admite 24 KiB. Las decisiones de publicación y propiedad usan la ruta
de decisión tras asignarse el ticket.

La toma forzada depende del rol actual: una promoción protege inmediatamente al administrador; perder ese rol permite
la toma antes del límite de escalado.

GET /api/tickets/{id} devuelve detalle autorizado y `actions` calculado con permisos y asignación actuales. Usa esas
acciones para mostrar controles. Los conflictos devuelven `409` con `ticket_claim_required`, `ticket_occupied` o
`ticket_escalation_limit`.

## Reglas de transferencia

El solicitante necesita propiedad L4 efectiva del proyecto o dominio, o autoridad actual de administración del
repositorio o sistema. Transferir a un equipo global exige además pertenecer a él. Un gestor T3/T4 del equipo revisor
o administrador debe aprobar o rechazar. El solicitante que tenga autoridad de revisión puede decidir su propia tarea.

Solo se transfiere la vinculación de propiedad; no se copian ni quitan miembros del paquete. No se admiten
transferencias
directas entre equipos: devuelve primero el proyecto elegible a propiedad personal y solicita otra transferencia.

Las imágenes Docker con espacio de nombres y paquetes npm con ámbito no pueden volver a propiedad personal porque
reservan el prefijo inmutable del equipo. No se transfieren recursos de espejo.

## Reglas de publicación

Maven permite desactivar revisión, revisar la primera versión de un artefacto nuevo o todas las versiones. Activarla
desactiva redespliegue. Los archivos locales se confirman, pero se retiran del índice público hasta la decisión de un
moderador o administrador. Las descargas de espejo no pasan por este flujo.

Si se exigen firmas GPG separadas, se validan primero. Después, la versión correcta entra en revisión. Los archivos
de una versión comparten tarea, incluidos sumas, firmas y metadatos Maven. Una espera de cinco segundos desde el último
archivo impide decidir mientras el cliente sigue subiendo. Aprobar sella la versión frente a nuevas incorporaciones.

En npm, ambas políticas retienen la creación explícita sin reservar nombre. Un miembro T2 empieza siempre con aprobación
T3/T4. Si la revisión de creación está activa, esa aprobación pasa la misma tarea al moderador; si no, crea el paquete
atómicamente. La aprobación final revalida permisos del repositorio y membresía viva antes de conceder L4. Con
`new_packages`, las versiones posteriores se publican normalmente. Con `every_version`, se oculta cada tarball y se
conserva un manifiesto/dist-tag acotado hasta aprobar; versión inmutable y etiquetas se registran juntos. El contenido
de origen nunca crea tareas.

Cargo almacena y oculta el crate sin cambiar índice disperso ni catálogo público. Aprobar añade la versión inmutable a
ambos almacenes de metadatos antes de exponer el archivo; rechazar elimina el archivo oculto. Con `new_packages`, el
crate sigue siendo nuevo hasta aprobar su primera versión visible. Los crates de espejo no se revisan.

En Docker, la creación T2 sigue las mismas fases ordenadas de equipo y, opcionalmente, repositorio que npm. La
aprobación
final comprueba nombres locales y externos, permisos y membresía actual antes de reservar. Con `new_packages`, los
manifiestos posteriores se publican normalmente. Con `every_version`, cada manifiesto exacto queda como archivo virtual
acotado hasta aprobar; referencia y etiqueta no entran en almacenamiento ni catálogo, y una nueva etiqueta no oculta
otra existente del mismo resumen. La aprobación registra atómicamente manifiesto, enlaces de blobs, etiqueta y decisión.
Las importaciones de espejos no se revisan.

## Listar tareas

GET /api/tickets devuelve una página acotada. `view` admite `reviewer` o `requested`; `status`, `unprocessed`,
`in_progress`, `processed`, `closed`, `completed` o `all`. `limit` admite 1–100 y `offset` no negativo.
El filtro `types`, separado por comas, admite tipos de flujo y `support`, `user`, `superteam`, `maven-domain`,
`maven`, `cargo`, `npm` y `docker`.

`ticket_status` es el ciclo compartido. El campo existente `status` conserva el resultado del flujo (`pending`,
`approved`, `rejected` o `cancelled`). Los registros existentes adquieren estado de ticket al asignarse por primera vez.

La respuesta contiene `tasks`, `total`, `limit`, `offset` y `view` resuelto. La tarea conserva prefijos de equipo origen
y destino, equipo revisor actual, nombre visible del solicitante, fechas, estado y datos de la decisión final.
`review_team_prefix` no vacío asigna la tarea a T3/T4 de ese equipo. Aprobar una creación T2 vacía ese campo conservando
`target_team_prefix` y `pending` para revisión de repositorio. Las publicaciones incluyen `resource_version`,
`file_count`, `total_size` y fecha del último archivo. La creación explícita npm/Docker usa `resource_version` reservado
`@create` y expone su JSON acotado mediante la misma API de archivos.

## Solicitar transferencia

POST /api/tickets/super-team-transfers acepta `resource_type`, `repository`, `resource_key` y `target_team_prefix`.
Los dominios Maven omiten `repository`; los artefactos usan la clave `groupId:artifactId`.
Un destino vacío solicita volver a propiedad personal.

Solo puede haber una transferencia pendiente por recurso, independientemente del destino. La creación devuelve
`201 Created`, cuerpo de tarea y ubicación de API.

## Archivos de revisión

GET /api/tickets/{id}/files devuelve hasta 256 archivos relativos al repositorio, con identificador estable, tamaño,
fecha de subida e indicador de archivo crítico. GET /api/tickets/{id}/files/{file_id} transmite un archivo oculto.
Solo acceden solicitante, T3/T4 del equipo asignado, moderador en ámbito o administrador con sesión del navegador.

El centro web descarga con hasta cuatro trabajadores adaptativos y dos reintentos por fallo. Si todo se descarga,
crea un ZIP en el navegador con rutas estándar del repositorio. Si queda algún fallo, abre individualmente los archivos
críticos en lugar de ofrecer un archivo incompleto.

## Decidir o cancelar

El actor actual debe tener asignado el ticket para esa fase. POST /api/tickets/{id}/decision acepta `approved` o
`rejected`. Aprobar la creación T2 la completa o devuelve la misma tarea `pending` con `review_team_prefix` vacío si
se requiere revisión de repositorio. Rechazar una transferencia exige motivo no vacío de hasta 512 caracteres.
Rechazar publicación requiere `reason_code`: `invalid_metadata`, `quality`, `policy_violation`, `copyright`, `malware`
o `custom`. El motivo personalizado admite 505 caracteres. Aprobar registra los metadatos de versión antes de exponer
archivos; rechazar elimina los ocultos. Ambos conservan la decisión duradera mediante comparación y actualización
atómica.

DELETE /api/tickets/{id} permite al solicitante retirar soporte, transferencia o restauración Maven pendientes. Cierra
el ticket e impide decisiones posteriores. No cancela publicaciones. Las decisiones finales concurrentes no pueden
modificar dos veces el recurso.

## Tratamiento de errores

Los fallos exponen `X-Renop-Error-Code` estable. `400` indica filtros, identidades o decisiones malformados. `403`
indica
falta de propiedad, membresía de destino o autoridad revisora. `404` indica tarea o archivo ausente. `409` cubre
solicitudes
pendientes duplicadas, tarea completada, cambio de propietario, transferencia restringida o publicación aún recibiendo
archivos.

Los clientes deben traducir el código registrado y no mostrar directamente el cuerpo de respuesta.

## Restaurar un artefacto Maven reclamado

`POST /api/tickets/maven-restorations` exige cookie activa `renop_session` del propietario L4 actual del dominio:

```json
{"resource_type":"maven_artifact","repository":"releases","resource_key":"com.example:demo"}
```

Devuelve tarea `maven_restore` con `pending` y HTTP `201`; una solicitud pendiente equivalente devuelve `409`.
La ven moderadores y administradores. Se aplican las rutas existentes de decisión y cancelación. Aprobar revalida
atómicamente reclamación, propietario actual y bloqueos independientes antes de restaurar publicación y vinculación al
equipo actual. Una reclamación cambiada cancela la solicitud obsoleta. Rechazar o cancelar conserva restricciones y
descargas. Hay hasta 64 solicitudes pendientes por cuenta y 4096 globales. No tienen archivos descargables de revisión.

El editor de denuncias ofrece asuntos editables para spam, abuso, malware, derechos de autor, suplantación y otros.
No muestra acciones de denuncia del propio perfil, y el servidor también rechaza autodenuncias por ID inmutable.
Los selectores de categoría y ámbito usan los mismos controles etiquetados que los ajustes.

## Mensajes de conversación y límites

La lista inicial usa `status=all`; abrir el centro reinicia filtros anteriores.

GET /api/tickets/{id}/messages devuelve los 50 mensajes más recientes en orden cronológico. `limit` admite 1–100;
usa `X-Renop-Next-Cursor` como `before` para consultar anteriores. POST /api/tickets/{id}/messages acepta `body` de
hasta 16 384 caracteres en JSON de 24 KiB. Se revalidan sesión y autoridad al confirmar; los tickets cerrados rechazan
comentarios. Cada cuenta publica hasta 20 por minuto y 200 por hora, con 1000 por ticket. La creación de soporte además
admite seis solicitudes por diez minutos. La admisión tiene presupuestos separados de lectura/escritura; deniega con
`429` y `review_limit`.
