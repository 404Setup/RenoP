---
title: Bolsas de tráfico y tarjetas de reinicio
order: 20
category: Referencia de la API
description: Cuotas de descarga, penalizaciones por IP, registros de deducciones y tarjetas de reinicio
---

# Bolsas de tráfico y tarjetas de reinicio

Todas las rutas usan protobuf binario de `proto/api/v1/api.proto`; las peticiones y respuestas usan
`application/x-protobuf`. Las tarjetas de reinicio y los registros de deducciones requieren una cookie de sesión del
navegador. Los administradores crean tarjetas y consultan registros; los usuarios solo pueden reclamar y usar tarjetas
para su propia cuenta.

## Cuotas e información de IP

Configura cuotas finitas para usuarios autenticados y anónimos en Ajustes → Servicio y red → Tráfico.
La información de IP admite los modos desactivado, MMDB y API del proveedor. Las claves guardadas son de solo escritura.
El tiempo de inactividad de las descargas se configura en segundos y vale 30 por defecto.
Cambiar la capacidad conserva el consumo: la capacidad restante es `max(0, new capacity - used capacity)`.

La limitación reforzada es opcional y requiere información de IP activa y cuotas globales finitas.
Las cuentas ilimitadas están exentas. Desactivar la información de IP o hacer ilimitados ambos niveles globales
desactiva
la limitación reforzada. Las marcas de proxy o abuso reducen permanentemente la bolsa de una IP anónima al 20% por
defecto,
incluso tras reinicios de ventana. Ese porcentaje es configurable.

Para cuentas autenticadas, siete días de uso de IP de riesgo aplican un factor del 60%. Mantener ese uso durante 31 días
desde la primera penalización aplica otro factor del 50%. Cada 18 días con IP limpias se elimina una penalización
activa.
Volver tras un periodo de inactividad ejecuta como máximo una eliminación pendiente, no varias acumuladas.
Tras eliminar la última penalización hay otros 14 días de observación. Usar una IP de riesgo durante la recuperación o
la observación restaura las penalizaciones eliminadas y añade un factor del 30%, hasta tres penalizaciones.
Así, `200 GB × 60% × 50% × 30% = 18 GB`.

Las IP de alojamiento comparten otra bolsa con la red declarada por su proveedor cuando se admite el prefijo exacto.
Los multiplicadores IPv4 /24, /23 y /16 valen 120, 200 y 1200 por defecto y son configurables.
Los multiplicadores IPv6 /64, /56, /48 y /32 son fijos: 2, 28, 48 y 300.
Otros prefijos no crean bolsas compartidas. La multiplicación de capacidad se satura en vez de desbordarse.

## Registros de deducciones

Los administradores pueden consultar deducciones de descargas, que se conservan 14 días. Los registros incluyen cuenta
autenticada, IP, archivo, repositorio, ruta de la petición, bytes deducidos, hilos de descarga activos e indicador de
reanudación. Los reembolsos por descargas interrumpidas actualizan el mismo registro. La paginación devuelve un
`next_cursor` opaco.

| Método | Endpoint                             | Finalidad                                                       |
|:-------|:-------------------------------------|:----------------------------------------------------------------|
| GET    | `/api/traffic-quota`                 | Cuota de la cuenta actual o de la IP anónima                    |
| GET    | `/api/traffic-quota/logs`            | Registro de deducciones de administración con `cursor` opcional |
| GET    | `/api/settings/ip-database`          | Ajustes de información de IP de administración                  |
| PUT    | `/api/settings/ip-database`          | Actualizar `IPDatabaseConfig`                                   |
| POST   | `/api/settings/ip-database/mmdb`     | Subir MMDB mediante un formulario multipart                     |
| GET    | `/api/settings/domain/traffic_limit` | Ajustes de tráfico de administración                            |
| PUT    | `/api/settings/domain/traffic_limit` | Actualizar `TrafficLimitConfig`                                 |

## Tarjetas de reinicio

Los administradores crean un CDKEY o entregan tarjetas a una cuenta o a todas las cuentas elegibles. La vista previa de
un CDKEY exige confirmación antes de reclamarlo y no reserva la tarjeta. Las tarjetas del banco permanecen en la cuenta
hasta su uso o caducidad. Las de reinicio inmediato se activan atómicamente al recibirlas. Caducidad cero significa que
no caducan. El tráfico global ilimitado impide crear, entregar, reclamar y usar tarjetas. Los usuarios ilimitados no
pueden recibir ninguna. Los CDKEY se guardan como hashes; reclamaciones concurrentes no emiten dos veces la misma
tarjeta.

| Tipo                    | Efecto                                                                                           |
|:------------------------|:-------------------------------------------------------------------------------------------------|
| `penalty`               | Eliminar de una a tres penalizaciones activas; eliminarlas todas también finaliza la observación |
| `hourly`                | Reiniciar la bolsa horaria                                                                       |
| `daily`                 | Reiniciar las bolsas horaria y diaria                                                            |
| `monthly`               | Reiniciar las bolsas horaria, diaria y mensual                                                   |
| `complete`              | Reiniciar todas las bolsas de tráfico, las penalizaciones y la observación                       |
| `traffic_credit`        | Añadir bytes acumulables por hora, día y mes                                                     |
| `publication_reset`     | Reiniciar el consumo de publicación de la cuenta, no del equipo                                  |
| `publication_credit`    | Añadir límites acumulables de archivos, bytes almacenados y número de publicaciones              |
| `publication_unlimited` | Hacer ilimitada la publicación de la cuenta; no se acumula                                       |
| `unlimited`             | Hacer ilimitado el tráfico de la cuenta y eliminar todas las penalizaciones; no se acumula       |

Los beneficios adicionales usan `extra_validity_seconds`; cero significa permanente. La caducidad reduce la capacidad
conservando el consumo. Los beneficios de publicación pertenecen al ID inmutable de la cuenta y nunca afectan a las
cuotas de equipo almacenadas por separado.

| Método | Endpoint                              | Finalidad                                                       |
|:-------|:--------------------------------------|:----------------------------------------------------------------|
| GET    | `/api/traffic-quota/cards`            | Listar las tarjetas disponibles en el banco de la cuenta actual |
| POST   | `/api/traffic-quota/cards`            | Crear o entregar `TrafficResetCardRequest` como administrador   |
| POST   | `/api/traffic-quota/cards/claim`      | Previsualizar o confirmar `TrafficResetCardClaim`               |
| POST   | `/api/traffic-quota/cards/{card}/use` | Consumir una tarjeta del banco una sola vez                     |

Las tarjetas inválidas, caducadas, consumidas o incompatibles devuelven `409` con
`X-Renop-Error-Code: traffic_card_unavailable`. Los cuerpos de creación y reclamación admiten 4096 bytes.
Las operaciones fallidas no consumen tarjetas ni actualizan parcialmente las bolsas.
