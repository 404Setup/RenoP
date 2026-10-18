---
title: Verificación en dos pasos
order: 4
category: Seguridad
description: Segundos factores Passkey, configuración del autenticador, recuperación y API privadas
---

# Verificación en dos pasos

## Comportamiento de acceso

Configura la verificación en el panel de seguridad de la cuenta. Tras un acceso correcto por contraseña o proveedor
externo, RenoP exige el segundo factor configurado antes de emitir sesión. Si están activos autenticador y Passkey
secundaria, cualquiera completa el paso. Una Passkey destinada al segundo factor no inicia sesión por sí sola.
Una Passkey principal aún puede requerir después un código del autenticador.

Contraseña y Passkey principal devuelven `409` con `X-Renop-Error-Code: MFA_REQUIRED` si falta segundo factor.
GitHub y los demás proveedores OAuth vuelven a `/account/login?mfa=1` con el destino local `return_to`. La cookie
privada HttpOnly `renop_mfa` solo autoriza rutas de verificación pendiente; no es una sesión de navegador.
Los desafíos caducan en dos minutos, son de un solo uso y desaparecen al reiniciar. Se retienen como máximo
4096 desafíos y ocho por cuenta.

El botón iniciador muestra una cuenta atrás para acceso, segundo factor y registro Passkey. Cada diálogo nativo
dura como máximo 60 segundos o el plazo menor solicitado por el servidor. Al caducar se cancela y termina el
intento, incluido su segundo factor pendiente; se descartan credenciales tardías. Reinicia el acceso para reintentar.
Navegar también cancela diálogos incompletos. Cancelación, credenciales ausentes o denegadas, entornos incompatibles
o inseguros, registros duplicados y requisitos incumplidos muestran mensajes traducidos, no excepciones del navegador.

## Configurar un autenticador

Elige **Configurar** junto a **Aplicación de autenticación**. Escanea el QR o introduce la clave manualmente usando
códigos temporales, SHA-1, seis dígitos y períodos de 30 segundos. RenoP genera el QR sin enviar datos a un servicio
externo. Confirma con un código en dos minutos. Una configuración sin confirmar no cambia la política de acceso.

Los códigos siguen [RFC 6238](https://www.rfc-editor.org/info/rfc6238/) y admiten un período anterior o posterior
al reloj del servidor. Sincroniza los relojes. Un contador usado no se reutiliza, incluido el código de confirmación;
espera al siguiente cuando haga falta. Cinco rechazos en una ventana de cinco minutos bloquean más intentos
hasta terminarla. Nuevos desafíos de acceso no restablecen este límite.

## Passkey como segundo factor

Registra una Passkey antes de activar **Passkey como segundo factor**. Debe permanecer un método principal:
contraseña o cuenta externa conectada. RenoP impide desactivar el último método principal o borrar la última
Passkey secundaria con esta opción activa. Desactívala antes de quitar la última. Las respuestas secundarias
exigen verificación de usuario WebAuthn.

## API de verificación

Los cuerpos JSON de acceso y configuración siguientes exigen `Content-Type: application/json` y se limitan a
4096 bytes. Cambiar ajustes de seguridad exige cookie actual. Sin MFA, debes haber accedido en los últimos dos
minutos; sesiones anteriores reciben `MFA_REAUTH_REQUIRED`. Con MFA, verifica un segundo factor nuevo en cada
modificación. Los cambios correctos revocan otras sesiones. Se devuelven `totp_enabled` y `passkey_second_factor`,
nunca la clave del autenticador.

Cambios de tokens y eliminación de autenticadores, Passkeys, cuentas externas o claves de firma requieren una
prueba de un solo uso si MFA está activada. Envía `SecurityVerificationRequest` binario a
`POST /api/auth/profile/security/verify`, vinculando método, ruta y bytes exactos de la solicitud. Inicia una
Passkey secundaria con `POST /api/auth/profile/security/passkey/begin` o usa un TOTP actual sin utilizar.
Reintenta con `verification_id` en `X-Renop-Security-Verification`. La prueba se vincula a sesión e instantánea
de seguridad, caduca en un minuto y no se reutiliza. Su ausencia devuelve HTTP 428 con `SECURITY_VERIFICATION_REQUIRED`.

| Método | Ruta                                 | Cuerpo JSON o resultado                                                 |
|--------|--------------------------------------|-------------------------------------------------------------------------|
| GET    | `/api/auth/mfa`                      | `{totp,passkey,expires_at}`                                             |
| DELETE | `/api/auth/mfa`                      | `204`                                                                   |
| POST   | `/api/auth/mfa/totp`                 | `{"code":"012345"}`                                                     |
| POST   | `/api/auth/mfa/passkey/begin`        | `{}` → `{options}`                                                      |
| POST   | `/api/auth/mfa/passkey/finish`       | `{credential}` → sesión                                                 |
| POST   | `/api/auth/profile/mfa/totp/begin`   | `{}` → `{id,secret,uri,qr,expires_at}`                                  |
| POST   | `/api/auth/profile/mfa/totp/confirm` | `{"id":"setup-id","code":"012345"}` → seguridad                         |
| PUT    | `/api/auth/profile/mfa`              | `{"passkey_second_factor":true}` o `{"totp_enabled":false}` → seguridad |

```json
{"totp_enabled":true,"passkey_second_factor":true}
```

No guardes códigos, QR, claves ni cookies de desafíos en URL, registros o almacenamiento del navegador. Los errores
usan `MFA_INVALID`, fallos de servicio `MFA_UNAVAILABLE` y una Passkey secundaria por sí sola `MFA_PRIMARY_REQUIRED`.
Verificar correctamente devuelve protobuf binario `SessionDetails` (`application/x-protobuf`) y establece la cookie
HttpOnly normal. Los cuerpos JSON de solicitud no cambian el formato de la respuesta de sesión satisfactoria.

## Recuperación y operación

Cuatro códigos sin conexión no usados restablecen contraseña, eliminan autenticador, desactivan Passkeys secundarias
y revocan todas las sesiones en una transacción. Las Passkeys registradas permanecen y sirven como método principal.
La recuperación por correo conserva ajustes de segundo factor. Guarda códigos sin conexión de forma segura y
reconfigura la verificación después de recuperar la cuenta.

Las cuentas con segundo factor deben usar tokens para clientes y automatización; se rechazan contraseñas en las
rutas de protocolos. Los tokens limitados y migrados conservan sus permisos. Desactivar la verificación en dos
pasos restaura acceso por contraseña a protocolos si el acceso por contraseña está habilitado.

RenoP crea `mfa_encryption_key` privada de nivel superior al arrancar. Las claves de autenticador se cifran con
AES-GCM y vinculan a identificadores inmutables; la clave no aparece en respuestas de ajustes. Copia configuración
y base de datos juntas y conserva la clave al trasladar la instancia. Perderla impide verificar el autenticador;
recupera acceso con los códigos sin conexión.

Con segundo factor activo, cambiar contraseña exige TOTP nuevo o Passkey secundaria configurada; también hay
código al correo principal si está habilitado. `PUT /api/auth/profile/password` recibe `UpdatePasswordRequest`
binario con `factor` (`totp`, `passkey`, `email`) y prueba (`totp_code`, `challenge_id` y `passkey_credential`,
o `email_code`). Inicia una prueba Passkey con `POST /api/auth/profile/password/passkey/begin`. Se vincula a
sesión y estado de credenciales, se consume una vez y tras el éxito se revocan otras sesiones.
