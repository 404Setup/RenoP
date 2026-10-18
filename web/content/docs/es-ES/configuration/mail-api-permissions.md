---
title: Permisos API de correo
order: 7
category: Configuración
description: Autorización de proveedores, contratos API verificados y requisitos de integración
---

# Permisos API de correo

Esta guía abarca los ocho proveedores API de [Entrega de correo](mail.md) y SMTP OAuth.
Endpoints y permisos se contrastaron con las referencias oficiales enlazadas en 2026-09-08.
RenoP hace solicitudes HTTP directamente; no hace falta instalar SDK del proveedor.

## Matriz de permisos

Concede envío a la identidad configurada y consultas solo para capacidades usadas. Aceptar una solicitud no
acredita entrega. Permisos de lectura para estado pueden exponer contenido del buzón al titular de la credencial.

| Proveedor           | Envío                                        | Estado                                                    | Cuota o saldo                                                            |
|---------------------|----------------------------------------------|-----------------------------------------------------------|--------------------------------------------------------------------------|
| Cloudflare          | Email Sending: Edit de la cuenta             | Respuesta inicial                                         | Sin consulta compatible en RenoP                                         |
| Microsoft Graph     | `Mail.Send`                                  | `Mail.Read` para propiedades extendidas                   | Sin consulta compatible                                                  |
| Amazon SES v2       | `ses:SendEmail`                              | `ses:GetMessageInsights`                                  | `ses:GetAccount`; sin saldo                                              |
| SendGrid            | `mail.send`                                  | `messages.read` y complemento de historial Email Activity | `user.credits.read`; sin saldo monetario                                 |
| Gmail               | `https://www.googleapis.com/auth/gmail.send` | `https://www.googleapis.com/auth/gmail.metadata`          | Sin cupo de envío ni saldo                                               |
| Alibaba Direct Mail | `dm:SingleSendMail`                          | —                                                         | `dm:DescAccountSummary`; `bss:DescribeAcccount` opcional                 |
| Tencent SES         | `ses:SendEmail`                              | `ses:GetSendEmailStatus`                                  | `finance:DescribeAccountBalance` opcional; sin consulta de cupo de envío |
| Feishu / Lark       | `mail:user_mailbox.message:send`             | `mail:user_mailbox.message:readonly`                      | Sin consulta compatible                                                  |

OAuth exige autorización inicial del usuario y token de renovación para renovar automáticamente.
RenoP renueva credenciales guardadas; los ajustes de correo no ofrecen retorno OAuth interactivo.
Usa el flujo de código de tu aplicación con su URI exacta registrada y guarda el refresh token privadamente.

## Cloudflare Email

Habilita Email Sending e incorpora el dominio emisor con los registros DNS requeridos.
Crea token **Email Sending: Edit** limitado a esa cuenta, guárdalo en `api_key` y su cuenta en `account_id`.
Email Routing no concede envío saliente. Configurar dominio o DNS necesita privilegios distintos del envío operativo.

RenoP llama `POST /accounts/{account_id}/email/sending/send` bajo `https://api.cloudflare.com/client/v4`.
Envía direcciones estructuradas y texto/HTML; lee `message_id`, `delivered`, `permanent_bounces`, `queued`
y `suppressed_recipients`.
Tras aceptar sin resultado inicial de entrega registra `accepted` y deja de consultar conectores sin búsqueda
individual compatible, incluidos Cloudflare y Alibaba Direct Mail. Aceptación no prueba entrega.
Los antiguos `queued_provider` se muestran como `accepted` y no se reintentan.
Consulta [configuración y permisos](https://developers.cloudflare.com/email-service/get-started/send-emails/)
y [esquema de envío](https://developers.cloudflare.com/api/resources/email_sending/methods/send/).

## Microsoft Graph

Registra una aplicación Entra en la nube del buzón. Outlook.com personal usa autorización delegada;
Microsoft 365 admite delegada o permisos de aplicación.
Para delegada autoriza `Mail.Send Mail.Read offline_access`, guarda `client_id`, `client_secret` cuando corresponda
y `refresh_token`, y usa `mailbox: me`. `common` sirve para registro global compatible;
las políticas organizativas pueden exigir aprobación administrativa.

Para aplicación concede `Mail.Send` y `Mail.Read` con consentimiento administrativo. Configura tenant real,
cliente, secreto y `mailbox` con ID o dirección de destino. Se solicita `client_credentials` con `/.default`
del recurso Graph elegido. Tokens de aplicación no usan `/me`. Limita buzones mediante controles de acceso
compatibles de Exchange.

| Nube                                     | Base API                                       | Autoridad de tokens                 |
|------------------------------------------|------------------------------------------------|-------------------------------------|
| Global / Outlook.com / Microsoft 365 GCC | `https://graph.microsoft.com/v1.0`             | `https://login.microsoftonline.com` |
| Gobierno estadounidense L4 / GCC High    | `https://graph.microsoft.us/v1.0`              | `https://login.microsoftonline.us`  |
| Gobierno estadounidense L5 / DoD         | `https://dod-graph.microsoft.us/v1.0`          | `https://login.microsoftonline.us`  |
| China / 21Vianet                         | `https://microsoftgraph.chinacloudapi.cn/v1.0` | `https://login.chinacloudapi.cn`    |

Se usa `POST /me/sendMail` o `POST /users/{mailbox}/sendMail`, con `from` configurado y copia en enviados.
Las consultas filtran por propiedad extendida de seguimiento RenoP; `Mail.ReadBasic` no cubre estas propiedades.
Para envío delegado desde otro buzón necesitas `Mail.Send.Shared`, lectura compartida y autoridad Exchange
Send As/Send on Behalf; acceso directo al buzón exige también Full Access.
HTTP 202 significa aceptado; encontrar la copia guardada significa `sent`.
Consulta [sendMail](https://learn.microsoft.com/en-us/graph/api/user-sendmail),
[permisos de propiedades extendidas](https://learn.microsoft.com/en-us/graph/api/singlevaluelegacyextendedproperty-get?view=graph-rest-1.0),
[envío compartido](https://learn.microsoft.com/en-us/graph/outlook-send-mail-from-other-user)
y [nubes](https://learn.microsoft.com/en-us/graph/deployments).

## Amazon SES

Verifica la identidad emisora en su región y solicita producción para salir del entorno de pruebas SES.
Configura clave y secreto IAM; credenciales temporales necesitan token de sesión y renovación administrativa
antes de caducar. Credenciales SMTP SES no son credenciales API SES.

Concede `ses:SendEmail` sobre identidades permitidas. `ses:GetAccount` y `ses:GetMessageInsights` usan `*`;
no permiten restringir estas consultas a identidades. Insights exige la función Virtual Deliverability Manager
correspondiente, con cargos distintos del envío. RenoP firma con AWS SigV4, servicio `ses` y región configurada.

`POST /v2/email/outbound-emails` devuelve `MessageId`; `GET /v2/email/account`, `SendingEnabled` y cuota móvil
24 horas. `GET /v2/email/insights/{message_id}/` devuelve eventos por destinatario.
Los límites duros permanecen con envío forzado.
Consulta [acciones IAM](https://docs.aws.amazon.com/service-authorization/latest/reference/list_sesv2.html),
[cuenta](https://docs.aws.amazon.com/ses/latest/APIReference-V2/API_GetAccount.html),
[insights](https://docs.aws.amazon.com/ses/latest/APIReference-V2/API_GetMessageInsights.html)
y [regiones](https://docs.aws.amazon.com/general/latest/gr/ses.html).

## Twilio SendGrid

Autentica emisor o dominio y crea clave restringida con `mail.send`, `messages.read` y `user.credits.read`
según necesidad. Email Activity exige producto adicional de historial; una clave o plan solo de envío
no permite consultas. UE requiere Pro o superior compatible, subusuario UE e IP UE;
usa la clave de ese subusuario con la plantilla UE.

RenoP llama `POST /mail/send`, `GET /messages` y `GET /user/credits` bajo `/v3` elegido.
`X-Message-Id` es prefijo de identificadores de actividad por destinatario; la coincidencia también valida
el destinatario exacto. Consultas usan comillas dobles, como `msg_id LIKE "submission-id%"`.
Los créditos son cupos de mensajes, no saldo retirable.
Consulta [ámbitos de claves](https://www.twilio.com/docs/sendgrid/api-reference/api-key-permissions),
[actividad](https://www.twilio.com/docs/sendgrid/api-reference/email-activity/filter-all-messages),
[sintaxis](https://www.twilio.com/docs/sendgrid/for-developers/sending-email/getting-started-email-activity-api),
[créditos](https://www.twilio.com/docs/sendgrid/api-reference/users-api/retrieve-your-credit-balance)
y [envío regional](https://www.twilio.com/docs/sendgrid/api-reference/mail-send/mail-send).

## Google Gmail

Habilita Gmail API en el proyecto y configura consentimiento OAuth. Autoriza al usuario con
`https://www.googleapis.com/auth/gmail.send` y `https://www.googleapis.com/auth/gmail.metadata`.
Pide `access_type=offline`; renueva consentimiento si no se emite el primer refresh token.
Una aplicación externa en Testing puede recibir tokens que caducan en siete días;
publicación y verificación de ámbitos restringidos dependen de la aplicación.

Guarda cliente, secreto y refresh token; RenoP lo intercambia en `https://oauth2.googleapis.com/token`.
El emisor debe ser buzón autenticado o alias autorizado. El conector no implementa claves JSON de cuentas
de servicio ni generación JWT de delegación de todo el dominio.

`POST /users/me/messages/send` bajo `https://gmail.googleapis.com/gmail/v1` acepta MIME base64url y devuelve ID.
RenoP consulta `GET /users/me/messages/{message_id}` con `format=minimal` y comprueba `SENT`.
Confirma `sent`, no entrega. Cuotas de solicitudes API son distintas de límites del buzón.
Consulta [envío](https://developers.google.com/workspace/gmail/api/reference/rest/v1/users.messages/send),
[metadatos](https://developers.google.com/workspace/gmail/api/reference/rest/v1/users.messages/get)
y [configuración OAuth](https://developers.google.com/identity/protocols/oauth2/web-server).

## Alibaba Cloud Direct Mail

Activa Direct Mail, verifica dominio y emisor en la región. Usa clave y secreto RAM con `dm:SingleSendMail`
y `dm:DescAccountSummary`, sobre `*`. Para saldo opcional concede **`bss:DescribeAcccount`**:
las tres `c` consecutivas son la escritura oficial. La acción de facturación sigue siendo
`QueryAccountBalance`, versión `2017-12-14`, no un permiso `dm:`.

RenoP usa RPC POST firmado de Direct Mail `2015-11-23`. `SingleSendMail` devuelve `EnvId` y
`DescAccountSummary` expone cuotas gratuitas y estado de cuenta.
Tras aceptar sin resultado inicial de entrega conserva `accepted` y deja de consultar conectores sin búsqueda
individual compatible, incluidos Cloudflare y Alibaba Direct Mail. Aceptar no demuestra entrega.
Los antiguos `queued_provider` se muestran `accepted` y no se reintentan.
El alias emisor admite 15 caracteres. El endpoint de facturación corresponde a la región comercial,
independientemente de envío; la moneda de precio debe coincidir con la devuelta.

Consulta [envío y límites](https://www.alibabacloud.com/help/en/direct-mail/api-dm-2015-11-23-singlesendmail),
[cuota](https://www.alibabacloud.com/help/en/direct-mail/api-dm-2015-11-23-descaccountsummary),
[estadísticas](https://www.alibabacloud.com/help/en/direct-mail/api-dm-2015-11-23-senderstatisticsdetailbyparam),
[autorización de saldo](https://www.alibabacloud.com/help/en/user-center/developer-reference/api-bssopenapi-2017-12-14-queryaccountbalance)
y [endpoints](https://www.alibabacloud.com/help/en/direct-mail/api-dm-2015-11-23-endpoint).

## Tencent Cloud SES

Verifica dominio y dirección y concede CAM `ses:SendEmail` y `ses:GetSendEmailStatus`; ambos usan `*`.
Saldo opcional usa `finance:DescribeAccountBalance`, aunque el servicio de firma es `billing`.
Guarda SecretId en `api_key`, SecretKey en `api_secret` y Token temporal en `session_token` cuando corresponda.

Cuentas normales necesitan plantilla aprobada. Configura su ID positivo en `tencent_template_id`.
Crea HTML con estas sustituciones, somételo a aprobación y usa su ID:

```html
<div style="padding:24px;background:#f3f5f8;font-family:Arial,sans-serif">
  <div style="max-width:600px;margin:auto;padding:24px;background:white;border:1px solid #dfe5ef;border-radius:20px">
    <p style="color:#3158c9;font-weight:bold">RenoP</p>
    <h1>{{subject}}</h1>
    <div style="white-space:pre-wrap;overflow-wrap:anywhere">{{text}}</div>
  </div>
</div>
```

RenoP aporta asunto y notificación de texto completa, escapando HTML antes de sustituir. Variables solo van
en texto, nunca atributos ni scripts. `TemplateData` completo tiene máximo 800 bytes UTF-8;
mensajes mayores fallan antes de enviar y no se recortan. El ejemplo no garantiza aprobación.
En modo plantilla, el HTML aprobado controla apariencia. ID cero conserva `Simple` para cuentas antiguas
con permiso explícito de contenido personalizado; no lo concede a cuentas normales.

`SendEmail` y `GetSendEmailStatus` usan `2020-10-02`, firma TC3 y servicio `ses`.
El estado coincide con ID y destinatario, distinguiendo aceptación, entrega, rechazo y aplazamiento.
`DescribeAccountBalance` usa `2018-07-09`; RenoP convierte céntimos a millonésimas de moneda.
China e internacional tienen sistemas de cuenta y monedas propios.
Consulta [SendEmail](https://intl.cloud.tencent.com/document/product/1084/39408),
[plantilla y estado](https://intl.cloud.tencent.com/document/product/1084/39418),
[acciones CAM](https://intl.cloud.tencent.com/document/product/598/57150),
[permisos de facturación](https://cloud.tencent.com/document/product/555/61542)
y [saldo](https://cloud.tencent.com/document/api/555/20253).

## Correo Feishu y Lark

Crea y publica una aplicación personalizada para una organización con buzón activo.
Concede `mail:user_mailbox.message:send`, `mail:user_mailbox.message:readonly` y `offline_access`.
Hazla accesible al usuario emisor, activa renovación si existe esa opción y obtén consentimiento.
Usa tokens de acceso y renovación de **usuario**; un token de tenant no autoriza estas operaciones.

Configura ID y secreto de aplicación, refresh token y buzón o `me`. Feishu y Lark tienen registros,
credenciales y bases propias: `https://open.feishu.cn/open-apis` y `https://open.larksuite.com/open-apis`.
RenoP renueva mediante `POST /authen/v2/oauth/token` compatible y persiste cada token rotado antes de enviar.

`POST /mail/v1/user_mailboxes/{mailbox}/messages/send` acepta MIME base64url con relleno y devuelve `data.message_id`.
`GET /mail/v1/user_mailboxes/{mailbox}/messages/{message_id}/send_status` devuelve detalles por destinatario:
4 significa entregado; 3 o 6, fallo; 0, 1, 2 o 5 mantienen consultas. Solo resultados del destinatario
acreditan entrega.
Consulta [envío](https://open.feishu.cn/document/server-docs/mail-v1/user_mailbox-message/send),
[estado Feishu](https://open.feishu.cn/document/uAjLw4CM/ukTMukTMukTM/reference/mail-v1/user_mailbox-message/send_status),
[estado Lark](https://open.larksuite.com/document/uAjLw4CM/ukTMukTMukTM/reference/mail-v1/user_mailbox-message/send_status)
y [renovación](https://open.feishu.cn/document/authentication-management/access-token/refresh-user-access-token).

## SMTP OAuth

Para Gmail SMTP autoriza `https://mail.google.com/`; envío exclusivo de Gmail API no basta para SMTP.
Outlook.com o Microsoft 365 requieren `https://outlook.office.com/SMTP.Send` y `offline_access`.
SMTP AUTH debe estar habilitado si lo exigen organización o buzón. El usuario SMTP es la dirección;
configura cliente y credenciales de renovación correspondientes.

RenoP renueva automáticamente mediante credenciales delegadas; no obtiene tokens de aplicación
`SMTP.SendAsApp`. Puedes configurar un token externo, pero el administrador debe renovarlo.
Consulta [Google SASL OAuth](https://developers.google.com/workspace/gmail/imap/xoauth2-protocol)
y [Microsoft SMTP OAuth](https://learn.microsoft.com/en-us/exchange/client-developer/legacy-protocols/how-to-authenticate-an-imap-pop-smtp-application-by-using-oauth).

## Verificación y operación

Guarda la cuenta, envía una prueba administrativa y revisa estado final y calibración. Verifica recepción
en un buzón bajo tu control. Un 202 solo prueba aceptación de cola. Permisos de estado ausentes pueden dejar
`unknown` tras aceptar: no reenvíes solo por fallar la consulta. Revisa código externo en registros globales
y concede únicamente la capacidad ausente.

Revisar documentación oficial y contratos HTTP locales no demuestra validez de credenciales, suscripción,
dominio o región. Esta revisión no usó credenciales reales. Debes comprobar envío, cuota, saldo y entrega
con cuentas del despliegue. Límites desconocidos siguen [Entrega de correo](mail.md);
los conocidos se conservan si falla calibración.
