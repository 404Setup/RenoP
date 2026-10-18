---
title: Registros globales y de actividad
order: 13
category: Referencia de la API
description: Consulta de diagnósticos operativos y filtrado de la actividad de las cuentas
---

# Registros globales y de actividad

## Acceso

Abre **Registros globales** desde el panel de administración. El endpoint global exige que la cuenta siga siendo
administradora del sistema; los tokens de API también necesitan `admin:audit`. Ser moderador de repositorios no concede
acceso. La actividad personal queda limitada a la cuenta actual; un administrador puede consultar la de otra cuenta.

El iniciador es la cuenta que solicitó la operación; el operador es la cuenta o el proceso que la ejecutó.
Las operaciones directas existentes y los registros históricos utilizan al operador como iniciador. Ambos campos de
identidad tienen las mismas restricciones de ocultación y filtrado en las vistas personales. El origen permanece en
`trigger`. El cambio de nombre y la limpieza tras la retirada de una cuenta afectan a ambas identidades.

```http
GET /api/auth/logs?kind=system&severity=error&trigger=http&page=1&page_size=20
GET /api/auth/profile/audit-logs?action=LOGIN&from=1788739200000&until=1788825599999
GET /api/auth/users/alice/audit-logs?operator=admin&trigger=web
```

## Filtros

Los filtros se combinan mediante AND. Los filtros de texto usan valores exactos; un valor vacío elimina el filtro. Los
controles de tiempo usan la hora local del navegador y envían milisegundos Unix. Los filtros inválidos devuelven `400`
con `LOG_FILTER_INVALID`. Acción y origen admiten 64 bytes; cuenta y operador, 255 bytes.

| Parámetro           | Valores                                                                                        |
|---------------------|------------------------------------------------------------------------------------------------|
| `kind`              | `audit`, `system`                                                                              |
| `action`            | Identificador de acción exacto, por ejemplo `LOGIN`, `SYSTEM_LOG`, `SYSTEM_HTTP_ERROR`         |
| `operator`          | Nombre de usuario exacto; la vista personal también admite `@administrator`                    |
| `initiator`         | Nombre de usuario exacto; la vista personal también admite `@administrator`                    |
| `username`          | Cuenta afectada, solo en la vista global                                                       |
| `trigger`           | Origen exacto: `web`, `api`, `http`, `system`, `unknown`                                       |
| `severity`          | `info`, `warning`, `error`                                                                     |
| `from`, `until`     | Milisegundos Unix inclusivos; se puede omitir cualquiera de los límites                        |
| `page`, `page_size` | Valores predeterminados `1`, `20`; tamaño de página `1`–`200`; desplazamiento máximo `1000000` |

## Visibilidad

Las respuestas usan el protobuf `AuditLogList` existente, con los campos adicionales `kind`, `trigger`, `initiator` y
`severity`. Los endpoints de actividad personal y por cuenta siempre restringen `kind` a `audit`. Las vistas personales
ocultan otros operadores bajo la etiqueta Administrador; `operator=@administrator` selecciona ese grupo visible.
Intentar adivinar el nombre de otro operador devuelve `400`, incluso si el nombre no existe, para que los filtros no
revelen administradores ocultos. El filtro `username` no puede ampliar el ámbito de un endpoint de cuenta.

## Diagnósticos del sistema

Los registros del proceso se capturan después de iniciar los servicios en segundo plano. Los fallos del servidor HTTP
se registran sin devolver detalles de diagnóstico a clientes públicos. Antes de almacenar cada registro, se ocultan
patrones habituales de contraseñas, cabeceras de credenciales, tokens y datos de usuario en URL; el límite es 4096
bytes.
Los productores existentes derivan el origen del método de autenticación; los registros históricos migrados usan
`unknown`. Los mensajes de proceso sin estructura asignan la gravedad mediante palabras clave; los fallos HTTP
estructurados usan `error`.

## Retención y entrega

Un único consumidor escribe los registros de actividad y del sistema. El cierre normal restaura el registrador del
proceso y vacía la cola. La cola admite 500 registros. Si se llena, la actividad utiliza la escritura síncrona de
respaldo;
los registros del proceso permanecen en la salida original, incrementan el contador de fallos y emiten un registro de
saturación cuando vuelve a haber capacidad. Los fallos de persistencia solo se escriben en el registro original del
proceso para evitar recursión. La actividad conserva la retención y el presupuesto de filas configurados en `audit_log`;
los registros del sistema tienen un presupuesto separado de hasta 30 días y 10000 filas, reducido si la configuración
establece límites inferiores. La limpieza se ejecuta cada diez minutos. La retención tras retirar cuentas y las reglas
para eliminar definitivamente la auditoría también se aplican a los registros del sistema relacionados. No se importan
registros históricos del proceso.
