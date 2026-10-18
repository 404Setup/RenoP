---
title: Servidor de autorización OAuth
description: Registro, aprobación, consentimiento del navegador, PKCE y revocación de autorizaciones.
category: API
order: 90
---

# Servidor de autorización OAuth

## Configuración y aprobación

Esta función es independiente del inicio de sesión con proveedores externos. Los administradores la activan en
**Aplicaciones OAuth**
y configuran el origen público del emisor. HTTPS es obligatorio salvo para desarrollo local en bucle invertido. Está
desactivada por defecto.
Los usuarios registran nombre, descripción, sitio HTTPS y política de privacidad, retornos exactos y ámbitos
solicitados.
Los clientes públicos no tienen secreto. Los confidenciales lo reciben una sola vez y lo guardan únicamente en su
servidor.
El registro y los cambios de metadatos requieren aprobación administrativa. Los nuevos retornos y ámbitos propuestos no
se activan inmediatamente.
Editar, revisar, desactivar, eliminar o renovar un secreto invalida los códigos y tokens existentes de la aplicación.

| Operación del navegador     | Endpoint                                                           |
|-----------------------------|--------------------------------------------------------------------|
| Disponibilidad              | `GET /api/oauth/status`                                            |
| Aplicaciones propias        | `GET /api/oauth/applications`                                      |
| Registro                    | `POST /api/oauth/applications`                                     |
| Enviar metadatos            | `PUT /api/oauth/applications/{id}`                                 |
| Revisión o ciclo de vida    | `POST /api/oauth/applications/{id}/actions`                        |
| Preparar consentimiento     | `GET /api/oauth/authorization`                                     |
| Responder al consentimiento | `POST /api/oauth/consent`                                          |
| Autorizaciones propias      | `GET /api/oauth/grants`                                            |
| Revocar autorización        | `DELETE /api/oauth/grants/{id}`                                    |
| Ajustes administrativos     | `GET /api/settings/oauth-server`, `PUT /api/settings/oauth-server` |

Las operaciones del navegador usan `application/x-protobuf` binario y la cookie de sesión, no tokens API ni contraseñas.
Con MFA activo, los cambios de aplicaciones y ajustes usan la verificación de seguridad existente de un solo uso.
La revisión se vincula a la revisión actual de la aplicación y comprueba de nuevo los permisos vigentes del revisor.

## Protocolo y consentimiento

El descubrimiento usa `GET /.well-known/oauth-authorization-server`. Inicia `GET /oauth/authorize` con
`response_type=code`,
el `client_id` registrado, `redirect_uri` exacto, `scope`, un `state` impredecible y no vacío, `code_challenge` y
`code_challenge_method=S256`. Se rechazan fragmentos de retorno, comodines y parámetros duplicados.
Tras iniciar sesión localmente, el navegador muestra la aplicación aprobada, privacidad, destino exacto y datos
solicitados.
El consentimiento caduca tras cinco minutos, está vinculado a esa sesión y solo admite una respuesta. Denegarlo devuelve
`error=access_denied`. Verifica tanto `state` como `iss` en el retorno antes de aceptar el código.

Intercambia el código válido durante dos minutos en `POST /oauth/token`, con formato de formulario y el verificador PKCE
original:

```sh
curl --request POST "$RENOP_URL/oauth/token" \
  --data-urlencode "grant_type=authorization_code" \
  --data-urlencode "client_id=$CLIENT_ID" \
  --data-urlencode "code=$CODE" \
  --data-urlencode "redirect_uri=$REDIRECT_URI" \
  --data-urlencode "code_verifier=$CODE_VERIFIER"
```

Los clientes confidenciales se autentican también con `client_secret_basic` o `client_secret_post`, nunca ambos a la
vez.
Los tokens duran 15 minutos. `GET /oauth/userinfo` solo acepta su cabecera de autorización Bearer.
El `sub` por pareja es específico del cliente. `profile` comparte solo usuario y nombre visible; `email` comparte,
cuando está disponible,
el correo principal verificado. Nunca se comparten roles, permisos de repositorios, autorizaciones externas ni
credenciales.
Es un servicio de códigos OAuth, no OpenID Connect: no hay tokens de identidad, flujos implícitos o de contraseña ni
tokens de renovación.

## Revocación y límites

`POST /oauth/revoke` utiliza formulario, token y la misma autenticación del cliente. Los tokens desconocidos o ya
revocados
también devuelven éxito sin revelar su propietario. Reutilizar un código válido revoca el token de acceso emitido para
él.
Cambios de seguridad, bloqueos activos, baja, caducidad y suspensión del propietario de la aplicación invalidan el
acceso.
Desactivar o cambiar el emisor también invalida las autorizaciones antiguas. Reactivarlo no las restaura.
Los endpoints públicos permiten CORS sin credenciales del navegador; la gestión conserva la política de origen de la
instancia.
Cada cuenta puede registrar 32 aplicaciones y la instancia 2048. Consentimientos, códigos y tokens tienen límites
separados
por cuenta y globales, limpieza por caducidad y admisión de red acotada. No se registran credenciales en los logs.
