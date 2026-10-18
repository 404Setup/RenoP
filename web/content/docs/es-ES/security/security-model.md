---
title: Seguridad y permisos
order: 1
category: Seguridad
description: Límites de autenticación, permisos de repositorio, equipos y protección en profundidad
---

# Seguridad y permisos

RenoP autoriza cada solicitud por tipo de credencial, capacidad del token de API, rol de cuenta, visibilidad del
repositorio y equipo del paquete o dominio. Ninguna credencial conserva autoridad cuando su cuenta propietaria la
pierde.

## Roles de cuenta y sistema

| Rol o permiso                          | Efecto                                                                                              |
|:---------------------------------------|:----------------------------------------------------------------------------------------------------|
| Anónimo                                | Lee contenido `PUBLIC` y rutas exactas conocidas en repositorios `HIDDEN`                           |
| `base`                                 | Cuenta autenticada sin escritura implícita en repositorios                                          |
| `canview:{repo}` / `canview:*`         | Lee el repositorio indicado o todos, incluido contenido privado                                     |
| `canmoderate:{repo}` / `canmoderate:*` | Inspecciona y decide contenido en cola del repositorio indicado o de todos                          |
| `canupdate:{repo}` / `canupdate:*`     | Publica en el repositorio indicado o todos, sujeto a la política de paquete y dominio               |
| `showing`                              | Permiso antiguo compatible para descubrir repositorios ocultos en el catálogo del navegador         |
| `allview` / `proview`                  | Alias antiguos de lectura privada global                                                            |
| `manager` / `admin`                    | Superadministrador: usuarios, repositorios, ajustes, auditoría, actualizaciones y todos los equipos |

La autoridad administrativa es global. Los niveles L0-L4 de los equipos son independientes y siguen siendo la
autoridad habitual para colaborar en paquetes y dominios. Las acciones administrativas se registran y no crean
miembros visibles silenciosamente. Moderar incluye ver revisiones privadas, pero no concede publicación,
administración de usuarios, configuración de repositorios ni acceso a ajustes del sistema.

No se puede suspender a administradores o moderadores mientras mantengan esos roles. Revoca todos esos permisos
antes de bloquear una cuenta; una cuenta suspendida debe desbloquearse antes de recibirlos. La base de datos valida
ambas operaciones dentro de la transacción de cuenta, incluidos cambios de permisos y nombre. Los conflictos
devuelven `409` con `ACCOUNT_BAN_PROTECTED`; un bloqueo rechazado conserva las sesiones existentes.

## Suspensión de cuentas e IP

Los administradores suspenden cuentas desde la página de usuarios con motivo, caducidad opcional y **Bloquear también
las IP de acceso registradas**. El servidor recopila como máximo 64 direcciones normalizadas de las sesiones retenidas
más recientes y los últimos 256 accesos satisfactorios de los últimos 30 días. Conserva además direcciones cubiertas
por una suspensión IP activa. No acepta direcciones arbitrarias del navegador. Si no hay direcciones utilizables,
toda la operación falla con `409 ACCOUNT_BAN_IP_UNKNOWN`; desactiva la opción para suspender solo la cuenta.

Restricciones IP, suspensión y revocación de sesiones se confirman juntas. Sobreviven reinicios y cambios de nombre,
y caducan con el bloqueo de cuenta. El arranque conserva marcas de cuentas retiradas sin recrear credenciales ni
membresías. Desmarcar la opción elimina las restricciones IP de esa cuenta manteniendo su suspensión; desbloquear
elimina ambas. Una dirección sigue bloqueada si otra cuenta suspendida aún la cubre. Omitir `ban_ip` al editar
preserva las restricciones IP activas.

Una dirección bloqueada recibe `403` con `IP_BANNED` en solicitudes HTTP, incluidos acceso, registro, solicitudes
autenticadas y descargas públicas. También afecta a otros usuarios que compartan esa dirección. Las direcciones
reenviadas solo se aceptan de proxies configurados de confianza. La respuesta administrativa expone un recuento,
no las direcciones guardadas. Todas las rutas de suspensión exigen autoridad administrativa y devuelven metadatos
privados sin caché. Los tokens de API necesitan además `admin:users`.

| Método | Ruta                    | Solicitud o resultado                                  |
|--------|-------------------------|--------------------------------------------------------|
| GET    | `/api/tokens/:name/ban` | `{ban,ip_count,protected_role}`                        |
| PUT    | `/api/tokens/:name/ban` | `{reason,expires_at,ban_ip}`; la caducidad admite null |
| DELETE | `/api/tokens/:name/ban` | Levanta restricciones de cuenta e IP; `204`            |

## Capas de repositorio y equipo

- **Visibilidad**: Determina descubrimiento y lectura básica: `PUBLIC`, descubrimiento de `HIDDEN` con permiso o
  acceso autorizado a `PRIVATE`.
- **Permisos de repositorio**: Conceden lectura o escritura generales, pero no crean paquetes npm/Cargo/Docker
  ni verifican dominios Maven automáticamente.
- **Equipos npm/Cargo/Docker**: L0 lectura, L1 publicación, L2 ciclo de vida y metadatos, L3 miembros y L4 propiedad.
- **Equipos Maven**: Se vinculan a un dominio global verificado y se aplican en todos los repositorios Maven.
- **Imágenes Docker privadas**: Sin L0 público implícito; los blobs se limitan a las imágenes legibles para el usuario.
- **Paquetes npm privados**: Deben tener ámbito y requieren miembro explícito o administrador.

## Transporte de credenciales

- **Sesión del navegador**: Cookie HttpOnly `renop_session`, obligatoria para seguridad privada de cuentas y gestión de
  tokens.
- **Basic**: Usuario y token de API, solo en protocolos de paquetes; se rechazan contraseñas de cuentas.
- **Token Bearer de API**: Política de capacidades y destinos exactos para automatizar API y paquetes.
- **Bearer Docker**: Token temporal emitido solo con acciones permitidas por la credencial original y la imagen.

Se rechazan `Authorization: Session`, secretos de sesión en URL y credenciales en parámetros de consulta.
Los ámbitos y destinos del token siempre se intersectan con la autorización actual de la cuenta.

Un `403` al restaurar sesión no desconecta el navegador: puede haber una restricción de IP o permisos sobre una
sesión válida. Un `401` requiere volver a iniciar sesión.

## Protección en profundidad

Las modificaciones autenticadas por cookie rechazan orígenes extranjeros o mal formados con `403` y
`X-Renop-Error-Code: REQUEST_ORIGIN_DENIED`. Se permiten el mismo origen y los orígenes CORS explícitos;
las solicitudes con credenciales explícitas Authorization no dependen de estas comprobaciones de cookies.
La autenticación Passkey valida orígenes contra la configuración e ignora hosts reenviados por proxies no confiables.
Si despliegas una interfaz separada, configura explícitamente su origen público y las redes de proxy confiables.

- Contraseñas y códigos de recuperación usan verificadores unidireccionales con sal; nunca se persiste texto del token.
- Las sesiones caducan por inactividad y se revocan por dispositivo. La recuperación revoca todas las sesiones
  atómicamente.
- Límites de frecuencia, bloqueos IP progresivos, solicitudes activas acotadas y validación de proxies protegen la red.
- Cargas, extracción, réplicas y actualizaciones usan flujos acotados, rutas validadas, resúmenes y almacenamiento
  temporal. Javadoc y Cargodoc se ejecutan en visores aislados.
- Auditoría y mensajes duraderos registran resultados relevantes sin revelar al operador cuando la política exige
  notificaciones neutrales.

GET/HEAD de repositorios, incluidos metadatos, solicitudes Range y réplicas, comparten 20 solicitudes por segundo
con ráfaga de 240 por red cliente. Autenticarse no exime de límites de descarga. Se normaliza IPv4 mapeada y
las direcciones IPv6 de privacidad comparten presupuesto /64. Se responde `429`, `Retry-After` y
`Cache-Control: no-store`; Docker usa `TOOMANYREQUESTS`.

## Privacidad del perfil

El propietario puede activar **Perfil privado**. Entonces solo él, administradores y moderadores de cualquier
repositorio (`canmoderate:<repository>` o `canmoderate:*`) pueden leer perfil, avatar y membresías. Las cuentas
privadas no aparecen en sugerencias de invitación ajenas, pero siguen admitiendo invitaciones al nombre completo.
Los avatares revalidan visibilidad actual aunque no cambie su resumen.

`PUT /api/auth/profile/privacy`, exclusivo del propietario, acepta `{"user_id":"<immutable account ID>","private":true}`
y requiere la cookie de sesión actual. Devuelve el perfil propio actualizado. `private` solo se expone a quienes
están autorizados a leer el perfil.
