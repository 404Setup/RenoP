---
title: Verificación del correo de seguridad
order: 5
category: Seguridad
description: Verifica el correo privado de la cuenta mediante un código entregado o GitHub
---

# Verificación del correo de seguridad

## Cambiar una dirección

Edita el correo privado en **Seguridad de la cuenta**. Si hay envío de correo, guardar encola una verificación
para la dirección nueva. Introduce su código de ocho dígitos para aplicar el cambio. La dirección actual sigue
funcionando hasta verificar correctamente. Si el envío está deshabilitado, guardar aplica la dirección directamente.

La lista de bloqueo o permitidos se aplica en ambos métodos, incluso sin envío. Las reglas abarcan un buzón completo,
un proveedor @dominio exacto o un .sufijo con subdominios. Bloquear puede usar la lista integrada de correos temporales;
permitir la ignora. Unicode y Punycode del mismo dominio internacionalizado coinciden con la misma regla.
No se puede reclamar una dirección con propietario o aún reservada por una cuenta retirada.

## Alias de acceso

Direcciones principales y secundarias comparten un registro de propiedad. Vincular un proveedor falla si identidad
o algún correo devuelto pertenece a otra cuenta, incluidas reservas tras retirarla. Vínculo, reservas y cambios
de seguridad se confirman juntos; fallar no cambia la cuenta existente. El correo nunca fusiona cuentas.

**Otros correos de acceso** muestra direcciones secundarias privadas para acceso por contraseña o Passkey,
con la política de segundo factor existente. No restablecen contraseña ni recuperan cuentas. Notificaciones
y recuperación por correo solo usan el principal actual. Cada cuenta admite 128 direcciones, incluida la principal.

La recuperación sin conexión acepta el correo principal actual o uno anterior durante 14 días tras sustituirlo,
y cuatro códigos sin usar. Recuperar con uno anterior lo restaura, elimina el sustituto y cierra la ventana.
Nombres de usuario y alias normales no identifican solicitudes de recuperación. Cambiar el principal normalmente
bloquea sustituir códigos, añadir o quitar Passkeys y cambiar segundos factores durante 14 días
(`ACCOUNT_SECURITY_HOLD`).
Los factores actuales funcionan y se permite generar un conjunto inicial de códigos. No pueden eliminarse
principales anteriores durante ese plazo. La respuesta privada incluye `security_hold_until` y
`previous_primary_emails` (`email`, `expires_at`).

El proveedor debe verificar la dirección devuelta o esta debe pertenecer ya a la cuenta conectada. Si no,
verifícala con él o usa **Añadir un correo verificado** antes de conectarlo. Añadir exige envío RenoP y su diálogo
de código. El registro con correo externo no verificado debe confirmar esa dirección, no otra.
Se excluyen direcciones GitHub sin respuesta.

Desconectar un proveedor conserva sus alias. Eliminar un alias libera la dirección; una autorización posterior
puede añadirla otra vez. No se elimina el principal como alias. Bloquear cuentas conserva direcciones y retirarlas
las reserva 14 días aunque no tengan principal. La liberación anticipada administrativa afecta a todo el conjunto.

| Método | Ruta                            | Solicitud o respuesta                                                          |
|--------|---------------------------------|--------------------------------------------------------------------------------|
| GET    | `/api/auth/profile/security`    | Añade `email_aliases` junto a `email`                                          |
| PUT    | `/api/auth/profile/email`       | `{"email":"alias@example.com","alias":true}`; `202` con recibo de verificación |
| DELETE | `/api/auth/profile/email/alias` | `{"email":"alias@example.com"}`; seguridad actualizada                         |

Confirmar alias usa la ruta existente; su finalidad se guarda con el desafío y la solicitud no puede cambiarla.
Eliminar exige acceso de navegador de los últimos cinco minutos. Los errores `ACCOUNT_EMAIL_PROOF_REQUIRED`,
`ACCOUNT_EMAIL_LIMIT` y `ACCOUNT_EMAIL_PRIMARY` usan `409`; una sesión antigua recibe `MFA_REAUTH_REQUIRED`.

Las actualizaciones completan la propiedad de principales existentes. Proveedores vinculados antes adquieren alias
en su próxima autorización porque las instalaciones antiguas no los conservaban. Persistir sesiones revalida
bloqueos y caducidad de cuentas dentro de la transacción antes de emitir otra sesión.

## API de verificación

Estas operaciones exigen la cookie actual. Los cuerpos JSON requieren `Content-Type: application/json` y se
limitan a 4096 bytes.

| Método | Ruta                              | Solicitud o respuesta                                                                             |
|--------|-----------------------------------|---------------------------------------------------------------------------------------------------|
| GET    | `/api/auth/profile/security`      | Incluye `email` y `email_verification_required`                                                   |
| PUT    | `/api/auth/profile/email`         | `{"email":"new@example.com"}`; `202` con `{id,status,ticket}` si se encola, o `200` con seguridad |
| POST   | `/api/auth/profile/email/confirm` | Correo y código; `200` con seguridad actualizada                                                  |
| GET    | `/api/auth/mail/:id`              | Estado de entrega; autoriza la cuenta solicitante o `X-Renop-Mail-Ticket`                         |

```json
{"email":"new@example.com","code":"01234567"}
```

Los códigos caducan en diez minutos, admiten cinco errores y pertenecen a la sesión que los pidió. Se emite otro
tras 60 segundos, sujeto al límite IP. Encolar un sustituto correctamente invalida el anterior; fallar la inserción
lo preserva. Almacenamiento del código, inserción y cómputo IP se confirman conjuntamente.

Un código incorrecto, caducado, consumido u obsoleto devuelve `400` con `ACCOUNT_EMAIL_CODE_INVALID`; conserva
la sesión. Una dirección ocupada devuelve `409 ACCOUNT_EMAIL_CONFLICT`; política de destinatarios, `400`
con `mail_recipient_blocked`. Una sesión revocada no confirma cambios. Modificar credenciales o seguridad invalida
pruebas pendientes.

## Verificación mediante GitHub

Con GitHub configurado, **Usar correo GitHub verificado** solicita una consulta nueva mediante
`GET /api/auth/github/start?intent=email`. Pide `user:email` y lee la
[lista de correos del usuario autenticado](https://docs.github.com/en/rest/users/emails#list-email-addresses-for-the-authenticated-user).

RenoP elige el principal verificado o el primer contacto verificado si no hay principal. Excluye correos sin respuesta,
comprueba la política local y guarda la dirección. Funciona sin emisor de correo configurado y no crea ni sustituye
un vínculo de acceso GitHub.

El retorno es de un solo uso, caduca en diez minutos y debe volver a la misma cuenta y sesión con credenciales
sin cambiar. El token externo se usa solo para esta consulta y no se retiene.

## Operación

RenoP retiene 2048 cambios pendientes como máximo. Elimina caducados antes de insertar y durante la limpieza.
Los códigos se guardan como resúmenes con clave; el mensaje en cola se cifra con la clave privada de correo.
Códigos y recibos no se incluyen en URL, registros ni almacenamiento del navegador.

Los cambios correctos generan actividad del perfil. El trabajador serial envía `email_changed` con rutas y límites
configurados. Aceptar la cola no equivale a entregar; el diálogo muestra progreso del proveedor y fallos.

Otros proveedores pueden ofrecer [Usar correo verificado](./oauth-login.md) en el editor. También pide autorización
nueva, preserva el vínculo actual y aplica políticas. Sin afirmación explícita de correo verificado, requiere
verificación de correo RenoP.

## Idioma de la cuenta

Acceder restaura el idioma guardado en cada dispositivo. Sin preferencia, la cuenta adopta el idioma de la interfaz;
los cambios posteriores se guardan automáticamente. Registrar guarda el idioma de la página. Si falla una escritura,
se conserva una elección pendiente y se reintenta al reconectar, volver a la página o recargar. Una elección de otra
cuenta nunca se aplica a esta.

La preferencia es privada, sobrevive cambios de nombre y reinicios y se elimina al retirar la cuenta. Cambiarla
no modifica credenciales ni invalida un segundo factor activo. El correo de fondo y recuperación usan la preferencia
del destinatario, incluso si un alias identifica la cuenta. Sin preferencia, se usa `Accept-Language` de la página
iniciadora y después `en-US`. Los mensajes conservan el idioma elegido al encolarse.

Los identificadores compatibles son `en-US`, `zh-Hans`, `zh-Hant`, `ko-KR`, `ja-JP`, `de-DE`, `fr-FR`, `ru-RU`,
`es-ES` y `pt-PT`.

| Método | Ruta                       | Solicitud o respuesta                                                                                              |
|--------|----------------------------|--------------------------------------------------------------------------------------------------------------------|
| GET    | `/api/auth/profile/locale` | `{"user_id":"00000000-0000-4000-8000-000000000001","locale":"fr-FR"}`; vacío indica ausencia de preferencia        |
| PUT    | `/api/auth/profile/locale` | `{"user_id":"00000000-0000-4000-8000-000000000001","locale":"fr-FR"}`; devuelve el identificador canónico guardado |

Ambas operaciones necesitan cookie y devuelven `Cache-Control: no-store`. Un token no consulta ni cambia esta
preferencia. Valores incompatibles devuelven `400 ACCOUNT_LOCALE_INVALID`.
La [configuración del correo](../configuration/mail.md)
ya no tiene selector global de idioma.

PUT debe repetir el `user_id` inmutable devuelto por GET; otra cuenta devuelve `403`. Las elecciones pendientes
locales también están vinculadas a ese identificador: renombrar o reutilizar un nombre no transfiere preferencias.
