---
title: Verificación de seguridad
order: 16
category: Seguridad
description: Configura proveedores CAPTCHA y acciones protegidas del navegador
---

# Verificación de seguridad

## Proveedor y ámbitos

Configura CAPTCHA en los ajustes de verificación de seguridad. Puedes desactivarlo o usar reCAPTCHA v2 con casilla,
reCAPTCHA v2 invisible, reCAPTCHA v3, Cloudflare Turnstile, hCaptcha o Friendly Captcha v2. Usa la clave del sitio
y el secreto o clave API correspondientes al proveedor.

Configura por separado acceso por contraseña, registro, correo manual, creación de equipos globales, dominios de
publicación y paquetes. Si está activada la verificación, iniciar acceso externo o Passkey exige superarla y aportar
una prueba válida. Solicitar correo de registro usa la verificación de correo manual si está activada; en otro caso,
la de registro. Completar el registro es otra acción protegida.

Solo acciones interactivas de navegador o anónimas exigen desafíos. Tokens de API y credenciales válidas de contraseña
para protocolos quedan exentos según credenciales verificadas por el servidor, nunca según User-Agent. Las cargas
Maven del navegador y la inicialización por fragmentos verifican paquetes nuevos del catálogo. Los existentes y
la publicación automatizada autorizada conservan sus permisos normales.

Los secretos son de solo escritura. Un secreto vacío conserva el anterior si no cambian proveedor ni clave del sitio;
cambiar cualquiera, incluso desactivar el proveedor, lo elimina. reCAPTCHA v3 usa puntuación mínima 0,5 por defecto.
Configura nombres de host permitidos tanto en dominios del servidor como en la consola externa. Friendly Captcha
admite endpoints globales y de la UE.

reCAPTCHA y Turnstile comprueban el nombre de host. hCaptcha valida la clave de sitio esperada porque el campo de
host es estadístico; Friendly Captcha verifica la clave y el origen cuando lo devuelve el proveedor.

```yaml
captcha:
  provider: turnstile
  site_key: YOUR_SITE_KEY
  secret_key: YOUR_SECRET_KEY
  min_score: 0.5
  friendly_region: global
  scopes:
    password_login: true
    registration: true
    manual_mail: true
    super_team_create: false
    domain_create: false
    package_create: false
```

## Verificación del navegador

El código externo carga en un marco aislado solo tras permitir servicios opcionales de verificación en las
preferencias de cookies. Cancelar, navegar o retirar consentimiento elimina el marco. El proveedor debe validar
el resultado: se rechazan errores, puntuaciones bajas, acciones o nombres de host incorrectos.

El navegador solo reintenta una vez tras una respuesta explícita de CAPTCHA requerido emitida antes de comenzar
la operación. Fallos de red, incertidumbre del envío de correo y otros errores no provocan repetición automática.

## Contrato de la API

`GET /api/captcha` devuelve ajustes públicos del proveedor y establece la cookie HttpOnly de nonce necesaria.
`POST /api/captcha/verify` acepta JSON `scope`, `provider`, `site_key` y `response`; la respuesta del proveedor se
limita a 16 KiB y la solicitud JSON a 32 KiB. El éxito devuelve `proof` de un solo uso válido durante 120 segundos.

Envía la prueba en `X-Renop-Captcha` o como parámetro de consulta (`captcha` o `proof`), con las mismas cookies al
reintentar la operación. Está vinculada al ámbito, sesión y configuración actual. Su ausencia devuelve `428` con
`X-Renop-Error-Code: captcha_required` y `X-Renop-Captcha-Scope`; una prueba inválida o reutilizada devuelve `400`.
Los fallos del proveedor devuelven `503`.

`GET /api/settings/captcha` y `PUT /api/settings/captcha` exigen autoridad sobre ajustes y usan JSON. Las respuestas
nunca devuelven el secreto. Los ajustes se aplican de inmediato y cambiar configuración privada invalida aprobaciones
pendientes.

[reCAPTCHA](https://developers.google.com/recaptcha/docs/verify) · [reCAPTCHA v3](https://developers.google.com/recaptcha/docs/v3) · [Turnstile](https://developers.cloudflare.com/turnstile/get-started/server-side-validation/) · [hCaptcha](https://docs.hcaptcha.com/) · [Friendly Captcha](https://developer.friendlycaptcha.com/docs/v2/getting-started/verify)
