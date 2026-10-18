---
title: API del centro de mensajes
order: 7
category: Referencia de la API
description: Notificaciones de cuenta, recuentos de mensajes sin leer, acciones de flujos y anuncios de administración
---

# API del centro de mensajes

Las rutas de mensajes requieren autenticación. Las respuestas correctas usan protobuf binario y nunca se almacenan en
caché. Un token de API necesita `messages:read`; redactar anuncios de administración exige además `admin:notifications`
y el rol de gestor de la cuenta.

Las respuestas correctas usan `application/x-protobuf`. Envía los anuncios como `SendNotificationRequest` binario;
los ejemplos JSON muestran los campos decodificados, no el formato transmitido.

## Listar o vaciar mensajes

- **Listar**: `GET /api/messages?limit=30&cursor=...`
- **Borrar mensajes resueltos**: `DELETE /api/messages`
- `limit` admite 1-100. `cursor` es el `next_cursor` opaco de la página anterior.
- El vaciado no elimina mensajes cuya acción de flujo siga en estado `pending`.

### Ejemplo de respuesta decodificada

```json
{
  "messages": [
    {
      "id": "00000000-0000-4000-8000-000000000001",
      "kind": "announcement",
      "severity": "info",
      "title": "Maintenance",
      "body": "Maintenance starts at 02:00 UTC.",
      "action_status": "",
      "created_at": 1787731200000,
      "read_at": 0
    }
  ],
  "unread_count": 1,
  "next_cursor": ""
}
```

## Consultar el recuento sin leer

- **Ruta**: `GET /api/messages/unread-count`
- **Respuesta decodificada**: `{"unread_count":3}`

## Marcar o eliminar mensajes

### Un mensaje

- **Marcar como leído**: `POST /api/messages/:id/read`
- **Eliminar**: `DELETE /api/messages/:id`
- Eliminar un mensaje de otra cuenta devuelve `404`. Eliminar un mensaje de flujo pendiente devuelve `409`.

### Todos los mensajes

- **Marcar todos como leídos**: `POST /api/messages/read-all`
- La respuesta incluye el número de filas actualizadas.

## Enviar un anuncio de administración

- **Buscar destinatarios**: `GET /api/messages/admin/users?q=alice` devuelve como máximo ocho nombres.
- **Enviar**: `POST /api/messages/admin`
- Establece `all` en `true` para todas las cuentas, o indica uno o varios `recipients` exactos. El servidor limita
  la longitud del título y del cuerpo, la gravedad y el número de destinatarios.

```json
{
  "recipients": ["alice", "bob"],
  "all": false,
  "severity": "warning",
  "title": "Scheduled maintenance",
  "body": "The service will restart at 02:00 UTC."
}
```

Los servicios responsables crean las invitaciones de los flujos y sus resultados. Los mensajes de expulsión de equipos
identifican el repositorio y el paquete o dominio Maven, pero no revelan qué miembro realizó la expulsión. Las
revisiones
envían mensajes `review_pending` deduplicados a quienes pueden revisar. La primera decisión elimina las copias de los
demás revisores y envía al solicitante un único `review_result` localizado, sin identificar al revisor.

## Notificaciones dirigidas a una sesión

Establece `session_id` con el identificador público de una sesión del navegador e indica exactamente un destinatario
con `all: false`. Un ID vacío mantiene la entrega a todas las credenciales de esa cuenta. El servidor vuelve a comprobar
que la sesión siga activa y pertenezca al destinatario; un destino revocado o caducado devuelve `409`.

`GET /api/messages/admin/sessions?username=alice&cursor=...` enumera sesiones activas en páginas de hasta 100. Sigue
`next_cursor` para obtener las restantes. La respuesta contiene identificadores públicos, información del dispositivo y
marcas de tiempo, nunca secretos de sesión. Los clientes con token de API requieren autoridad de gestor y
`admin:notifications`.

Las listas, los recuentos sin leer y las operaciones individuales o masivas de lectura y borrado respetan el ámbito de
la sesión autenticada. Otras sesiones y los tokens de API no pueden consultar ni modificar una notificación dirigida,
aunque conozcan su ID o la petición de API también incluya la cookie de destino. Estas notificaciones no se envían por
correo. El editor del navegador muestra un selector personalizado animado para un solo destinatario y selecciona todas
las sesiones por defecto.

```json
{"recipients":["alice"],"all":false,"session_id":"00000000-0000-4000-8000-000000000001","severity":"info","title":"Session notice","body":"Only this browser session can read this notification."}
```
