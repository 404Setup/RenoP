---
title: Seguridad de acceso y tokens
order: 23
category: Referencia de la API
description: Vinculación del entorno de sesión, confirmación de accesos inusuales y políticas de IP por token
---

# Seguridad de acceso y tokens

## Entorno de sesión del navegador

La sesión se vincula al idioma mostrado, lista de idiomas, User-Agent e IP del cliente extraída de fuentes de confianza.
Un cambio revoca la sesión y encola un correo de seguridad antes de devolver `401` con `SESSION_ENVIRONMENT_CHANGED`.
El navegador envía `X-Renop-Display-Language` y `X-Renop-Languages`; la cookie de entorno aporta las mismas preferencias
para redirecciones. Ni cabeceras ni geolocalización demuestran autenticidad de dispositivo o persona.

## Confirmación de acceso inusual

Tras verificar credenciales y MFA, una ubicación nueva o insegura puede bloquear el acceso con
`LOGIN_APPROVAL_REQUIRED`.
Un correo duradero incluye enlace cuyo fragmento lleva un desafío de 256 bits de un uso; abrir la página no lo aprueba.
El usuario debe elegir Permitir o Denegar. Si falla la cola, se deniega con `503 LOGIN_APPROVAL_DELIVERY_FAILED` y nunca
se concede sesión.

| Método y ruta                                        | Autoridad                           | Mensaje / resultado                                                                          |
|:-----------------------------------------------------|:------------------------------------|:---------------------------------------------------------------------------------------------|
| `POST /api/auth/login-approval`                      | Desafío de correo de un uso         | `LoginApprovalRequest`, hasta 4 KiB; `204` decisión, `400` inválido/caducado, `429` limitado |
| `GET /api/auth/profile/login-security`               | Sesión de cuenta del navegador      | `LoginSecurityStatus`; `200`, `401`, `503`                                                   |
| `GET /api/auth/profile/login-security?account=alice` | Sesión de administrador del sistema | Mismo mensaje; `403` para otras cuentas sin autoridad                                        |

```json Decoded protobuf approval request
{"account":"alice","challenge":"<43-character-base64url-secret>","allow":true}
```

Permitir confía solo en el entorno exacto de idioma/cliente/IP durante 30 días, sin omitir credenciales ni MFA.
Denegar bloquea ese entorno 24 horas. Los enlaces pendientes caducan en 30 minutos. Las ubicaciones habituales requieren
tres días de acceso correcto, admiten varias IP y caducan tras 90 días sin uso. Proveedores cercanos distintos siguen
siendo desconocidos. Marcas de proxy, VPN, alojamiento, abuso, honeypot, malware y phishing excluyen IP del aprendizaje.
Solo administradores ven coordenadas precisas y observaciones de proxy; la estimación no demuestra ubicación física.

## Lista de IP permitidas por token

`GET` y `PUT /api/auth/profile/api-tokens/:id/ip-policy` requieren sesión del propietario. Peticiones y respuestas usan
`APITokenIPPolicy`; PUT admite 32 KiB y valida hasta 128 reglas. `404` indica token propio ausente, `400` reglas
inválidas,
`403` falta de autoridad y `503` consulta o persistencia no disponible.

```http Request
PUT /api/auth/profile/api-tokens/<token-id>/ip-policy HTTP/1.1
Content-Type: application/x-protobuf
Accept: application/x-protobuf

<binary APITokenIPPolicy>
```

```json Decoded protobuf policy
{"enabled":true,"common_nearby":false,"rules":[{"kind":"range","value":"127.0.0.1-127.1.1.1"},{"kind":"cidr","value":"127.0.0.1/16"},{"kind":"country","value":"DE"},{"kind":"asn","value":"AS15169"},{"kind":"geo","latitude":48.14,"longitude":11.58,"radius_km":50}]}
```

Las reglas se combinan con OR. Tipos: `ip`, `cidr`, `range`, `country` (código ISO), `region`, `city`, `district`,
`asn`, `geo`. Los nombres geográficos deben coincidir con campos del proveedor; campos ausentes nunca conceden acceso.
`common_nearby` admite IP seguras a 100 km de ubicaciones aprendidas, o ciudad/región coincidentes sin coordenadas.
Una política activa y vacía deniega todas las IP. Las reglas de IP exacta funcionan sin proveedor geográfico.

Bearer, Basic de paquetes y credenciales derivadas Docker aplican la misma política. Docker revalida ámbitos actuales,
desactivación/caducidad, IP y vinculación a rotación. La denegación es `403 API_TOKEN_IP_DENIED`; una consulta necesaria
no disponible devuelve `503`. Solo proxies configurados como fiables aportan direcciones reenviadas.

## Retirada y limpieza de registros

`GET /api/auth/profile/retirement` devuelve `AccountRetirementPlan`; DELETE acepta `AccountRetirementRequest`, de hasta
1 KiB. Ambos requieren sesión del propietario. La confirmación debe igualar el nombre. Un DELETE bloqueado devuelve
`409` y el plan protobuf; el éxito, `204`. Clasificar una IP como europea provoca eliminación inmediata de propiedad
de correo retenida, estado privado de seguridad y auditoría relacionada. No elimina la marca pública ordinaria ni el
historial de artefactos. La clasificación no verifica residencia ni sustituye la revisión del operador sobre derechos de
borrado.

La limpieza administrativa incluye auditoría, actividad, sistema y deducciones de tráfico de más de 30 días, conserva
registros recientes y ventanas de retirada, e informa de errores parciales en vez de afirmar éxito silenciosamente.
Copias y retención de terceros siguen siendo responsabilidad del despliegue.

## Extensiones de proveedores

OAuth admite `perms` JSON acotado específico del proveedor, `logout_url` opcional entre servidores y
`reuse_authorization`. Solo proveedores explícitamente compatibles usan `perms` o cierre POST/Bearer; URL de cierre
del navegador no son intercambiables. OIDC intenta `prompt=none` y repite interactivamente como máximo una vez, con
estado/PKCE nuevos y la puerta de consentimiento breve original. No puede suprimir consentimiento exigido por el
proveedor.

`POST /api/auth/oauth/:provider/logout` solo admite cookie de sesión del proveedor correspondiente y devuelve
`LogoutResponse` protobuf como el cierre ordinario, o `204` sin prueba del proveedor. Revoca primero localmente.
`POST /api/auth/oauth/:provider/disconnect` y DELETE de vinculación conservan la protección del último método;
desvincular no revoca tokens en todo el proveedor. Los endpoints firmados y de canal posterior conservan sus
comprobaciones.
