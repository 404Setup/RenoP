---
title: API de autenticación
order: 2
category: Referencia de la API
description: Sesiones del navegador, perfiles, métodos de acceso, códigos de recuperación y revocación de sesiones
---

# API de autenticación

La autenticación del navegador usa la cookie HttpOnly `renop_session`. Las API de perfil y de listado de sesiones no
devuelven secretos de sesión; tampoco se aceptan en cabeceras ni URL. Los endpoints privados de seguridad solo admiten
sesiones del navegador, nunca contraseñas ni tokens de API.

La página de acceso es `/account/login`. El acceso con contraseña, Passkey o terceros vuelve a la ruta local indicada
por el parámetro opcional `return_to`; no se conservan consultas ni fragmentos. Las direcciones externas, endpoints de
autenticación y valores de más de 1024 caracteres vuelven a `/`. Una sesión caducada abre el acceso; la denegación de
permisos a un usuario autenticado vuelve al inicio sin cerrar la sesión.

La [verificación en dos pasos](../security/two-step-verification.md) explica la configuración del autenticador, las
Passkeys secundarias, la respuesta de acceso pendiente y la recuperación. Una Passkey secundaria no es un método
primario de acceso. La recuperación sin conexión elimina el autenticador y desactiva las Passkeys secundarias;
la recuperación de contraseña por correo conserva ambos ajustes.

## Acceso con contraseña o correo

- **Ruta**: `POST /api/auth/login`
- **Autenticación**: Ninguna.
- **Cuerpo**: protobuf `LoginRequest`; el ejemplo muestra nombres de campos JSON. `name` admite un nombre de usuario o
  correo privado de acceso.

### Petición

```json
{
  "name": "admin",
  "secret": "your_password"
}
```

### Resultado de sesión

El éxito establece `renop_session` con `HttpOnly`, `SameSite=Lax` y `Secure` si se detecta HTTPS. El cuerpo protobuf
`SessionDetails` contiene permisos y rutas de la cuenta, pero deja `session_token` vacío.

## Acceso con Passkey y GitHub

- **Iniciar Passkey**: `POST /api/auth/fido/login/begin`
- **Completar Passkey**: `POST /api/auth/fido/login/finish`
- **Iniciar GitHub**: `GET /api/auth/oauth/github/start` (`GET /api/auth/github/start`)
- **Retorno de GitHub**: `GET /api/auth/github/callback`
- **Disponibilidad de GitHub**: `GET /api/auth/github/status`

El acceso con GitHub aparece cuando un administrador configura OAuth. RenoP solicita lectura de usuarios y
organizaciones,
guarda identificadores inmutables del proveedor e instantáneas actuales del principal y conserva la autorización del
proveedor en una concesión de sesión cifrada para cierre y revocación. La concesión se autentica con el ID público de
sesión y la configuración actual del proveedor. Los perfiles públicos y listados de sesiones nunca devuelven
credenciales OAuth.

Las identidades GitHub sin vincular requieren [registrar una cuenta](../security/registration.md) y una contraseña.
OAuth solicita `read:user read:org user:email`; el retorno exige la cookie del navegador que inició la autorización.

Microsoft, Google, GitLab, Cloudflare, Stack Exchange y clientes OAuth personalizados usan la
[API de acceso de terceros](../security/oauth-login.md). Admiten vinculación de cuentas, verificación del correo de
registro cuando es obligatoria, importación opcional del perfil y la misma política de segundo factor.

## Cuenta actual y perfiles públicos

- **Sesión actual**: `GET /api/auth/me`
- **Perfil privado**: `GET /api/auth/profile`
- **Actualizar nombre de usuario o apodo**: `PUT /api/auth/profile`
- **Actualizar contraseña**: `PUT /api/auth/profile/password`
- **Cerrar sesión**: `POST /api/auth/logout`
- **Perfil público**: `GET /api/users/:username/profile`
- **Membresías de paquetes**: `GET /api/users/:username/memberships?format=cargo|docker|maven|npm`

Con segundo factor activo, cambiar la contraseña requiere un código TOTP nuevo del autenticador configurado o una
aserción de Passkey secundaria; si el correo está activo, también se puede usar un código enviado al correo principal.
`PUT /api/auth/profile/password` recibe `UpdatePasswordRequest` binario con `factor` (`totp`, `passkey`, `email`) y la
prueba correspondiente (`totp_code`, `challenge_id` junto con `passkey_credential`, o `email_code`). Inicia la prueba
Passkey con `POST /api/auth/profile/password/passkey/begin`. La prueba se vincula a la sesión actual y al estado de las
credenciales, se consume una sola vez y, tras el éxito, se revocan las demás sesiones.

Las rutas visibles de perfil usan nombres de usuario; los ID inmutables permanecen internos. Se omiten las membresías
de repositorios `HIDDEN`; las privadas solo se devuelven a quien esté autorizado.

## Seguridad de la cuenta

Las rutas de seguridad requieren la sesión actual del navegador y devuelven `Cache-Control: no-store`.

### Política de correo y acceso con contraseña

- **Consultar estado**: `GET /api/auth/profile/security`
- **Establecer correo**: `PUT /api/auth/profile/email`; consulta
  la [verificación de correo de seguridad](../security/email-verification.md)
  para la confirmación en cola y la verificación GitHub.
- **Activar o desactivar acceso con contraseña**: `PUT /api/auth/profile/password-login`
- Solo se puede desactivar si queda una Passkey primaria o una cuenta de terceros vinculada. Para activarlo debe
  existir una contraseña configurada.

### Recuperación de contraseña por correo

La página independiente `/account/forgot-password` verifica el correo privado registrado en la cuenta. Si el correo
está desactivado, la página y las API de solicitud y confirmación devuelven `404`; las páginas de acceso y recuperación
ocultan sus enlaces de recuperación por correo. La recuperación sin conexión en `/account/recovery` sigue disponible.

- **Disponibilidad**: `GET /api/auth/password-reset/status` devuelve `{"enabled":true}` o `{"enabled":false}`.
- **Enviar código**: `POST /api/auth/password-reset/request` acepta `{"email":"admin@example.com"}`. Devuelve `202` con
  `{id,status,ticket}` después de insertar en la cola duradera y antes de enviar.
- **Entrega**: `GET /api/auth/mail/:id` acepta el ticket privado en `X-Renop-Mail-Ticket`. La página consulta cada 3
  segundos
  durante un máximo de 10 minutos, se detiene al salir y muestra fallos o entrega incierta. La aceptación del proveedor
  no demuestra recepción. No guardes tickets en URL ni almacenamiento del navegador.
- **Restablecer**: `POST /api/auth/password-reset/confirm` acepta el JSON siguiente. Ambos cuerpos POST requieren
  `Content-Type: application/json` y admiten 4096 bytes; las contraseñas deben tener 6–72 bytes UTF-8.

```json
{"email":"admin@example.com","code":"01234567","new_password":"new_secure_password"}
```

El código de ocho dígitos caduca tras 10 minutos y admite cinco intentos incorrectos. Cada dirección tiene una espera
de 60 segundos entre emisiones, además del límite configurado de envío por IP. Un reemplazo encolado correctamente
invalida el código anterior; si falla la inserción, se conserva. La inserción en cola, el almacenamiento del código y
la contabilización del límite se confirman juntos. Se conservan como máximo 2048 pruebas de correo; las caducadas se
eliminan antes de insertar y mediante limpieza periódica.

Toda dirección válida permitida por la política de destinatarios recibe el mismo correo de verificación, aunque no
esté registrada, para que la consulta de estado no revele cuentas existentes. El restablecimiento exige que sigan
siendo válidos la identidad, el correo, la contraseña y la revisión de seguridad capturados al emitir el código.
Un registro posterior no puede usar un código emitido antes; retirar una cuenta invalida sus códigos existentes.

El éxito consume el código, cambia la contraseña, activa el acceso con ella y revoca atómicamente las sesiones del
navegador. Devuelve `{status:"success",username}`, borra la cookie y vuelve al acceso; las demás credenciales siguen
vinculadas y las suspensiones siguen vigentes. `ACCOUNT_EMAIL_CODE_INVALID` incluye pruebas inválidas, caducadas,
agotadas, consumidas u obsoletas. Los límites devuelven `429`; los fallos de cola o servicio, `503`. Todas las
respuestas
usan `Cache-Control: no-store`.

### Códigos de recuperación

La página independiente `/account/recovery` se abre desde **Recuperar cuenta** en el acceso y no necesita entrega de
correo. Tras recuperar, el navegador borra la sesión anterior, vuelve al acceso con el nombre de usuario rellenado y
conserva un destino local `return_to` válido. Los códigos y contraseñas se borran al salir de la página y nunca se
guardan en el historial del navegador.

- **Generar**: `POST /api/auth/profile/recovery-codes`
- **Restablecer contraseña**: `POST /api/auth/recovery/password`
- La generación devuelve una sola vez doce códigos de un uso. RenoP guarda verificadores Argon2id, no texto sin cifrar.
  Recuperar exige cuatro códigos distintos sin usar, los consume atómicamente, revoca sesiones y reactiva el acceso con
  contraseña.

```json
{
  "identifier": "admin@example.com",
  "codes": ["CODE-ONE", "CODE-TWO", "CODE-THREE", "CODE-FOUR"],
  "new_password": "new_secure_password"
}
```

La recuperación sin conexión admite el correo principal actual, o uno anterior durante los 14 días posteriores a su
sustitución, junto con cuatro códigos sin usar. Usar el principal anterior lo restaura, elimina el reemplazo y cierra
la ventana de recuperación. Los nombres de usuario y alias ordinarios no identifican estas solicitudes. Un cambio
normal del correo principal impide reemplazar códigos, añadir o quitar Passkeys y cambiar segundos factores durante
14 días (`ACCOUNT_SECURITY_HOLD`). Los factores existentes siguen funcionando y se permite generar el primer juego
de códigos. No se pueden quitar los correos principales anteriores durante esa ventana. La respuesta privada de
seguridad incluye `security_hold_until` y `previous_primary_emails` (`email`, `expires_at`).

## Gestión de métodos de acceso

- **Listar Passkeys**: `GET /api/auth/profile/fido`
- **Registrar Passkey**: `POST /api/auth/profile/fido/register/begin`, seguido de
  `POST /api/auth/profile/fido/register/finish`
- **Eliminar Passkey**: `DELETE /api/auth/profile/fido/:device_id`
- **Consultar identidad GitHub vinculada**: `GET /api/auth/profile/github`
- **Desconectar GitHub**: `DELETE /api/auth/profile/oauth/github` (`DELETE /api/auth/profile/github`)

No se puede eliminar ni desactivar el último método de acceso funcional.

## Sesiones del navegador

- **Listar**: `GET /api/auth/profile/sessions`
- **Revocar una**: `DELETE /api/auth/profile/sessions/:session_id`
- **Revocar todas las demás**: `POST /api/auth/profile/sessions/revoke-others`

Los listados muestran un ID público, método de acceso, marcas de tiempo, IP y agente de usuario. Nunca muestran el
secreto de la cookie.

## Cierre permanente de cuenta

`GET /api/auth/profile/retirement` devuelve el plan de cierre de la cuenta actual. Tanto esta ruta como
`DELETE /api/auth/profile/retirement` requieren una sesión del navegador. GET y DELETE bloqueado responden con protobuf
`AccountRetirementPlan`; DELETE acepta `AccountRetirementRequest` protobuf, de hasta 1 KiB. Campos decodificados:

```json
{"confirmation":"alice"}
```

La confirmación debe coincidir con el nombre actual. El cierre correcto devuelve `204 No Content`; una confirmación
incorrecta, `400` con `ACCOUNT_RETIREMENT_CONFIRMATION`. Los requisitos pendientes devuelven `409` con
`ACCOUNT_RETIREMENT_BLOCKED` y el plan actual. El plan incluye `eligible`, `protected_role`, `super_team_owner_count`,
`maven_domain_owner_count`, `package_owner_count` y `pending_review_count`.

Los administradores del sistema y moderadores de repositorios no pueden cerrar sus cuentas. La cuenta ya no debe
poseer ningún rol T4 de equipo global, dominio Maven activo, paquete no obsoleto con nivel L4 ni solicitud de revisión
pendiente. Transfiere la propiedad, cierra los dominios de publicación o marca los paquetes como obsoletos de forma
permanente antes de reintentarlo.

El cierre bloquea definitivamente la cuenta y el nombre, elimina todas las membresías y vinculaciones de terceros,
y borra Passkeys, sesiones, tokens de API, foto, códigos de recuperación y mensajes. El acceso devuelve
`ACCOUNT_DELETED`.
El correo privado permanece reservado 14 días y la actividad se conserva 30 días. La limpieza programada y acotada
libera reservas vencidas. Los paquetes publicados siguen disponibles para descargar.

Una identidad de terceros liberada puede vincularse inmediatamente a otra cuenta activa. Esto no libera el nombre
retirado, no acorta la reserva del correo ni restaura la propiedad de recursos retirados.

Los administradores consultan los plazos con `GET /api/tokens/:name/retention`, liberan el correo anticipadamente con
`DELETE /api/tokens/:name/retention/email` y borran actividad anticipadamente con
`DELETE /api/tokens/:name/retention/audit`.
Los campos de plazo y finalización usan milisegundos Unix: `deleted_at`, `email_release_at`, `email_released_at`,
`audit_purge_at` y `audit_purged_at`. El `DELETE /api/tokens/:name` de administración sigue los mismos requisitos de
cierre permanente.

[Documentos legales y preferencias de cookies](../configuration/legal.md)

[Verificación de seguridad](../security/captcha.md)

## Enlaces del perfil público

`PUT /api/auth/profile/links` acepta `UserProfileLinks` protobuf binario, de hasta 10 KiB, y devuelve el mismo esquema.
El ejemplo JSON decodificado muestra sitio web, Discord y enlaces personalizados, junto con `visibility.github` y
`visibility.gitlab`. Ambos indicadores valen false por defecto. Las URL GitHub y `providers` son de solo lectura:
los enlaces proceden de las identidades actualmente vinculadas, y las de GitLab deben coincidir con la autoridad del
servicio configurado. Solo el propietario controla la visibilidad. Las URL GitHub de equipos globales siguen editables.

```json
{"website":"https://example.com","visibility":{"github":true,"gitlab":false}}
```

## Cierre de sesión y revocación del proveedor

`POST /api/auth/logout` elimina la sesión local antes de contactar con el proveedor. Devuelve `204` para sesiones sin
autorización de proveedor; en otro caso, `LogoutResponse` protobuf binario con `local_revoked`, `provider` y
`provider_status` (`revoked`, `failed`, `unavailable` o `unsupported`). Los fallos del proveedor no restauran la sesión
local. `POST /api/auth/oauth/:provider/revoke` realiza lo mismo tras verificar que la sesión actual autenticada por
cookie pertenezca a ese proveedor. No admite tokens de API.

`POST /api/auth/oauth/:provider/backchannel-logout` acepta el campo estándar de formulario `logout_token`. El JWT OIDC
firmado debe incluir emisor y audiencia configurados, `iat`, `exp`, `jti` y el evento de cierre por canal posterior.
Debe identificar `sub`, `sid` o ambos, y no contener `nonce`. Se rechazan eventos de más de diez minutos.

`POST /api/auth/oauth/:provider/revoked` acepta `ProviderRevocationRequest` protobuf binario. Configura un
`revocation_secret` de solo escritura de al menos 32 bytes y envía
`X-Renop-Signature-256: sha256=<hex HMAC-SHA256 of the exact request bytes>`. El mensaje incluye `event_id`, `subject`,
`session_id`, `issued_at` en milisegundos Unix y, para clientes OIDC, el `issuer` verificado. Los clientes solo OAuth
dejan `issuer` vacío. Los proveedores con otro formato de webhook requieren un adaptador de confianza; aquí no se
aceptan sus cuerpos nativos.

Los retornos devuelven `200` para eventos válidos o repetidos, `400` para declaraciones inválidas u obsoletas, `401`
para
un HMAC inválido y `429`/`503` si la admisión o persistencia no está disponible. Solo revocan sesiones coincidentes más
antiguas dentro de la autoridad configurada. Se conservan las vinculaciones de identidad y los tokens de API. Una
repetición o prueba MFA tardía no puede recrear sesiones revocadas.

## Suspensiones de cuentas

Los administradores pueden suspender o restaurar una cuenta desde su página pública. `GET /api/tokens/:name/ban`
consulta protección y estado actuales; `PUT /api/tokens/:name/ban` acepta JSON `reason_code`, `reason` personalizado,
`expires_at` opcional en milisegundos Unix y `ban_ip`; `DELETE /api/tokens/:name/ban` restaura el acceso.
Administradores
y moderadores deben perder sus roles protegidos antes de suspenderse. Los motivos predefinidos usan los códigos
siguientes y se traducen en la interfaz. Un `reason_code` vacío usa texto personalizado, que nunca se traduce.

`harassment_abuse`, `spam_misleading`, `automation`, `alternate_accounts`, `security_rules`, `harmful_content`,
`terms_violation`, `impersonation`, `copyright`.
