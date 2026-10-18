---
title: Equipos globales
order: 12
category: Referencia de la API
description: Prefijos compartidos inmutables, membresía T1-T4, invitaciones y límites de cuenta
---

# Equipos globales

Los equipos globales son identidades de colaboración para toda la instancia. Cada uno posee un prefijo inmutable que
los motores referencian sin copiar miembros a las listas de paquetes. Registros y membresías usan internamente ID
inmutables de cuenta; las respuestas solo muestran nombres de usuario.

## Roles y propiedad

Los roles son acumulativos. T1 lee según visibilidad del paquete. T2 publica y mantiene versiones y puede solicitar
paquetes npm o imágenes Docker nuevos para el equipo; un T3/T4 debe aprobar. T3 gestiona T1/T2 y crea paquetes
directamente.
T4 controla metadatos y concede T3/T4.

Debe permanecer al menos un T4. T3 no modifica otros T3/T4 ni concede esos roles. Los administradores pueden gestionar
cualquier equipo sin unirse, pero al añadir miembros siguen aplicándose sus límites de cuenta. Añadir la propia cuenta
administradora no genera un mensaje redundante.

## Vinculación de paquetes y dominios

GET /api/super-teams/eligible devuelve por defecto equipos donde el usuario tiene al menos T3; `minimum_role` admite
T1-T4. Los diálogos npm y Docker piden T2 para permitir solicitudes. Las imágenes con barra deben elegir el equipo del
primer componente de ruta; los paquetes npm con ámbito, el equipo de su ámbito sin `@`. Las imágenes sin prefijo y
paquetes sin ámbito pueden conservar propiedad personal.

Una solicitud T2 no reserva nombre. Su primera fase es aprobar por T3/T4. Si el repositorio revisa nuevos paquetes,
la misma tarea pasa después a moderadores y el nombre permanece disponible hasta aprobación final. Este orden impide
saltar cualquiera de las dos fronteras de permisos.

La vinculación también se admite para crates Cargo, artefactos Maven y dominios de publicación. El acceso efectivo es
el mayor entre permiso explícito del paquete y rol de equipo asignado. Los miembros nunca se copian a tablas de
paquetes. No se elimina un equipo vinculado hasta transferir o quitar todos sus proyectos y dominios. Un propietario
L4 solicita transferencia en `/account/tickets`; un gestor T3/T4 o administrador decide una sola vez.

## Límites

Los valores globales están en `super_teams.create_limit` y `super_teams.join_limit`: cinco equipos creados y veinte
membresías por defecto. Los equipos propios cuentan en ambos.

La cuenta consulta límites y uso con GET /api/super-teams/limits. Los gestores consultan o actualizan una cuenta con
GET /api/super-teams/users/{username}/limits y PUT /api/super-teams/users/{username}/limits. Una excepción `-1` hereda
el valor global; cero impide la acción. Los gestores configuran valores globales mediante GET /api/settings/super-teams
y PUT /api/settings/super-teams.

## Ciclo de vida del equipo

GET /api/super-teams devuelve páginas acotadas ordenadas por prefijo. Las cuentas ordinarias ven sus membresías;
los administradores ven todos los equipos. POST /api/super-teams reserva prefijo y crea al usuario como T4. Admite
2–64 letras minúsculas, números, guiones o guiones bajos, empieza y termina con letra o número y no puede cambiarse.

GET /api/super-teams/{prefix} devuelve metadatos y nombres de miembros. PUT /api/super-teams/{prefix} cambia nombre
visible y descripción. DELETE /api/super-teams/{prefix} elimina el equipo y cancela atómicamente invitaciones
pendientes.

## Flujo de membresía

POST /api/super-teams/{prefix}/members acepta de uno a veinte nombres y un rol T1-T4. Los gestores crean invitaciones
de un uso, válidas siete días, en el centro de mensajes. Los administradores incorporan inmediatamente cuentas válidas.

PUT /api/super-teams/{prefix}/members/{username} cambia un rol. DELETE
/api/super-teams/{prefix}/members/{username} expulsa o permite abandonar. POST
/api/super-teams/invitations/{id}/{decision} acepta `accept` o `reject`; respuestas simultáneas o repetidas no aplican
dos veces la invitación.

## Límites de tokens de API

Las rutas globales requieren `team:manage`; los destinos exactos usan `global/{prefix}`. Consultar límites requiere
`account:read`, las excepciones `admin:users` y ajustes globales `admin:settings`. Un token restringido no puede listar
todos los equipos ni crear prefijos fuera de su destino exacto.

Los fallos devuelven `X-Renop-Error-Code` estable y un cuerpo genérico acotado. Los clientes deben usar estado y código
registrado, no mostrar texto de respuesta.

## Bloqueos de recursos

Los administradores y moderadores globales (`canmoderate:*`) bloquean con sesión activa del navegador. Moderar solo un
repositorio no autoriza modificar equipos globales; los tokens de API tampoco gestionan bloqueos.

- `PUT /api/super-teams/{prefix}/locks`
- `DELETE /api/super-teams/{prefix}/locks`

```json
{"mode":"read","reason":"abuse"}
```

Ambos modos congelan metadatos, membresías, aceptación de invitaciones, excepciones de cuotas, transferencias y creación
o modificación de recursos vinculados. `write` conserva descargas. `read` oculta el equipo a no miembros y limita
metadatos de paquetes a personal autorizado, propietarios y colaboradores existentes, incluidos T1; nadie accede a
bytes de archivos. Se conservan miembros y roles. El bloqueo del equipo de un dominio Maven abarca rutas no catalogadas;
los subdominios verificados independientemente mantienen autoridad propia.

Listas y detalles muestran `locks` públicos; el detalle incluye `moderator` para esa petición sin conceder gestión de
equipo. Las páginas de cuenta y públicas muestran motivos traducidos y controles del personal. DELETE acepta `{}` y
solo elimina el bloqueo manual; los del sistema son independientes. Escrituras bloqueadas devuelven `423` con
`X-Renop-Error-Code: resource_locked`; recursos ocultos, `404`. Desbloquear restaura permisos conservados, sujeto a
otros bloqueos efectivos.
