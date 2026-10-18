---
title: Entrega de correo
order: 6
category: Configuración
description: Proveedores, entrega duradera, cuotas, facturación, plantillas y API administrativa
---

# Entrega de correo

Configura el correo en **Ajustes → Servicio**. Añade una cuenta emisora, elige plantilla de proveedor,
introduce credenciales y guarda. Actívalo después de configurar la URL pública HTTPS. Los cambios afectan
operaciones posteriores de cola sin reiniciar RenoP.

## Configuración

```yaml
mail:
  enabled: false
  public_url: https://packages.example.com
  site_name: RenoP
  template_style: card
  delay: {value: 5, unit: second}
  manual_rate: {limit: 1, interval: {value: 2, unit: minute}}
  account_rate: {limit: 50, interval: {value: 1, unit: minute}}
  calibration: {value: 5, unit: minute}
  list_mode: blacklist
  use_disposable_blacklist: false
  addresses: []
  accounts:
    - id: primary
      name: Main mailbox
      enabled: true
      provider: smtp
      preset: smtp-custom
      scenes: ["*"]
      from: noreply@example.com
      from_name: RenoP
      smtp_host: smtp.example.com
      smtp_port: 587
      smtp_security: starttls
      username: noreply@example.com
      password: ""
      quota: {limit: 0, period: month}
      force_send: false
      overage: {limit: -1, period: month}
      balance_micros: null
      fetch_balance: false
      pricing:
        currency: USD
        rounding: proportional
        tiers:
          - {up_to: 0, amount_micros: 100000, batch_size: 1000}
```

Una sola cuenta activa atiende todas las escenas. Con varias, las asignaciones explícitas prevalecen sobre
la única alternativa `*`. Dos cuentas activas no pueden reclamar la misma escena. Una escena sin asignación
no tiene emisor: RenoP no elige otro silenciosamente.
Cada cuenta tiene `id` estable; cambiar el nombre visible conserva contadores. Eliminarla cancela mensajes
sin enviar cuando los procesa después el trabajador. Desactivar correo o cuenta pausa envíos, manteniendo caducidades.

`delay` admite segundos, minutos u horas; cero quita espera pero mantiene entrega serial.
`manual_rate` comparte cupo entre escenas por IP, IPv6 /64, cuenta inmutable y destinatario, incluidas pruebas.
Su intervalo admite minutos, horas o días. Las claves de destinatario son resúmenes con clave; el débito
se confirma atómicamente con el mensaje y se revierte al fallar.
`account_rate` incluye intentos manuales y automáticos por emisor; admite también segundos.
Límites e intervalos deben ser positivos. Por defecto hay una solicitud manual cada dos minutos y 50
intentos por emisor y minuto.

`list_mode` es `blacklist` o `whitelist`. Se comprueba antes de encolar e inmediatamente antes de enviar.
Dominios internacionalizados coinciden igual en Unicode y Punycode; se ignora el punto final del dominio.

| Regla                   | Coincidencia                                       |
|-------------------------|----------------------------------------------------|
| `person@example.com`    | Ese buzón completo                                 |
| `@example.com`          | Proveedor exacto, sin subdominios                  |
| `.com` o `.example.com` | Sufijo DNS completo con dominio base y subdominios |

`use_disposable_blacklist: true` amplía el bloqueo con la lista integrada de correo temporal.
Está desactivada por defecto y se ignora en modo permitido. La instantánea reúne 75 627 dominios de
[disposable/disposable-email-domains](https://github.com/disposable/disposable-email-domains) y
[disposable-email-domains/disposable-email-domains](https://github.com/disposable-email-domains/disposable-email-domains),
sin restricciones por país o propietario. Se bloquean dominios y subdominios sin consultar servicios externos.

Es una instantánea de distribución, no un catálogo exhaustivo de proveedores nuevos. Puedes añadir reglas propias.
Las compilaciones generan `internal/mail/data/` ignorado desde revisiones y sumas fijadas en
`scripts/update-disposable-domains.ps1`; datos locales verificados se reutilizan sin conexión.
Las licencias de origen están en `licenses/` generado.

## Proveedores y endpoints

| Proveedor                 | Plantillas y credenciales                                                                  | Capacidades remotas                                             |
|---------------------------|--------------------------------------------------------------------------------------------|-----------------------------------------------------------------|
| SMTP                      | SMTP simple, TLS implícito o STARTTLS obligatorio; usuario y contraseña u OAuth compatible | Estimaciones locales; respuesta de aceptación SMTP              |
| Cloudflare Email          | ID de cuenta y token API; REST global                                                      | Resultado inicial entregado, rechazado o en cola                |
| Microsoft Graph           | Outlook.com y Microsoft 365/Entra; global, gobierno estadounidense L4/L5 y China           | Estado en enviados                                              |
| Amazon SES                | IPv4 regional, doble pila y FIPS disponibles; clave, secreto y token temporal opcional     | Cuota e información de mensajes                                 |
| Twilio SendGrid           | Global y UE; clave API                                                                     | Créditos y estado Email Activity                                |
| Google Gmail              | Gmail y Workspace; OAuth delegado                                                          | Etiqueta de enviados                                            |
| Alibaba Cloud Direct Mail | Hangzhou, Singapur, Virginia y Fráncfort; público y VPC; clave y secreto                   | Cuota gratuita, saldo y estadísticas sin correlación individual |
| Tencent Cloud SES         | API y facturación China e internacional; clave y secreto                                   | Saldo y estado por destinatario                                 |
| Feishu / Lark Mail        | Endpoints propios; OAuth delegado de usuario                                               | Estado por destinatario                                         |

Los catálogos de [SES](https://docs.aws.amazon.com/general/latest/gr/ses.html) y
[Direct Mail](https://www.alibabacloud.com/help/en/direct-mail/api-dm-2015-11-23-endpoint) definen disponibilidad
regional.
VPC Direct Mail requiere conectividad de su región. Se excluyen endpoints retirados de Sídney.
Las plantillas SMTP incluyen Gmail, Outlook.com, Microsoft 365, QQ, NetEase 163/126, Cloudflare, SendGrid,
SES, Direct Mail, Tencent y Feishu.
Endpoints y precios son editables. Elegir plantilla carga sus valores; cambiar proveedor no reutiliza
credenciales de otro.

Cuotas y límites manuales de exceso permanecen configurados. Cambiar moneda de plantilla limpia saldo manual,
no reinterpreta sus unidades.

## Credenciales y permisos

Consulta [Permisos API de correo](mail-api-permissions.md) para ámbitos, acciones IAM/CAM/RAM, tokens,
requisitos y contratos comprobados. Tencent normalmente exige una plantilla aprobada en `tencent_template_id`;
contenido `Simple` personalizado es una capacidad antigua restringida.

`smtp_security` admite `plain`, `tls` o `starttls`; el puerto es 465 para TLS implícito y 587 en otros casos.
TLS verifica certificado y host. STARTTLS es obligatorio al seleccionarlo; SMTP simple debe elegirse explícitamente.
Usa contraseña de aplicación si lo exige el proveedor. SMTP OAuth admite renovación Gmail y Microsoft;
configurar solo token de acceso deja su renovación al administrador.

Graph delegado usa `client_id`, `client_secret` opcional y `refresh_token`; personales pueden usar `common`.
Acceso de aplicación usa tenant Entra y credenciales de cliente; `mailbox` es ID o correo del usuario,
mientras delegado admite `me`. Concede `Mail.Send` y `Mail.Read` necesario para consultar enviados;
permisos de aplicación requieren consentimiento administrativo.
Consulta [Graph sendMail](https://learn.microsoft.com/en-us/graph/api/user-sendmail) y
[nubes nacionales](https://learn.microsoft.com/en-us/graph/deployments).

Gmail exige envío delegado y acceso a metadatos. Feishu/Lark necesita token de usuario con envío y lectura.
RenoP renueva tokens compatibles serialmente y persiste los nuevos refresh tokens antes de enviar.
Los campos API incluyen `api_key`, `api_secret`, `session_token` opcional, `account_id`, `region`, `endpoint`
y `billing_endpoint` opcional. El emisor debe estar autorizado; ID de cuenta y buzón no son claves API.

## Cuotas y facturación

`quota.limit` es cupo local: negativo significa ilimitado; cero u omitido, detección automática;
positivo, cupo manual. Sin cuota remota, automático comienza sin límite. Fallar calibración conserva
límites conocidos y no concede créditos nuevos.
Períodos manuales siguen calendario UTC: horas, días, semanas desde lunes o meses.
Se conserva uso independiente de los cuatro períodos.

`force_send` permite usar exceso tras agotar cuota. `overage.limit` negativo es ilimitado y cero lo prohíbe;
el período admite `hour`, `day`, `week` o `month`. Siguen vigentes límites duros externos.
SES tiene límites técnicos que no se eluden pagando exceso. Sin API de cuota, introduce el cupo de tu plan.

`pricing.tiers` usa límites acumulados `up_to` ascendentes. Solo el último puede ser cero, para volumen ilimitado.
Cada tramo cobra `amount_micros` por `batch_size` mensajes; usa uno para precio individual.
`rounding: proportional` reparte precio y `batch` cobra lote completo al usar su primer mensaje.
Precios y saldos usan millonésimas de `currency` de tres letras: 1000000 representa una unidad.
La interfaz muestra importes monetarios ordinarios.

Las plantillas están fechadas en
2026-09-08: [Cloudflare](https://developers.cloudflare.com/email-service/platform/pricing/)
usa 0,35 USD por 1000 mensajes de exceso y [SES](https://aws.amazon.com/ses/pricing/), 0,10 USD por 1000 salientes.
[Planes SendGrid](https://sendgrid.com/content/dam/sendgrid/global/en/other/sendgrid-pricing/twi121--sendgrid-pricing-pdf-st1.pdf)
aportan valores editables Essentials 50K y Pro 100K; UE exige plan compatible.
[Direct Mail](https://www.alibabacloud.com/help/en/direct-mail/billing-methods) usa 0,29 USD por 1000;
[Tencent China](https://cloud.tencent.com/document/product/1288/47930), 0,0019 CNY por mensaje;
[Tencent internacional](https://www-sg.tencentcloud.com/document/product/1084/39335), 0,00028 USD.
Graph, Gmail y Feishu/Lark estiman exceso marginal cero, manteniendo límites del plan.
No incluyen suscripciones, impuestos, adjuntos ni funciones opcionales. Ajusta el modelo a tu contrato real.

`balance_micros` vacío significa desconocido. Un saldo conocido cero o negativo pausa envíos, igual que
saldo insuficiente para el siguiente coste estimado. `fetch_balance` calibra saldos compatibles en la moneda
configurada; ausencia de saldo no crea cero.
Se reservan cuota y coste antes de enviar. Credenciales o emisor inválidos y conexiones que fallan antes
de someter la solicitud no consumen cuota. Otros intentos sí, incluido rechazo del destinatario y resultado
indeterminado. Fallos conocidos no cobrables se reembolsan una vez, conservando cómputo de frecuencia.
Comprobaciones posteriores no añaden otra vez créditos ya incluidos en una calibración más reciente.

`calibration` usa cinco minutos por defecto y admite minutos, horas o días. Vacío, cero o negativo desactiva
consultas remotas. RenoP descuenta localmente entre calibraciones; activarlas consulta antes del primer envío.
No se inventan API públicas de saldo o cuota para proveedores que no las ofrecen.

## Cola y estado de entrega

Envío, renovación OAuth, calibración y consultas comparten un trabajador serial. Por defecto espera cinco
segundos entre intentos terminados. Cola y contadores sobreviven reinicios; un arrendamiento en base de datos
impide trabajadores competidores simultáneos. Una solicitud interrumpida antes de persistir su resultado
queda `unknown` y nunca se reenvía automáticamente.

`accepted` significa aceptación del proveedor; `sent`, comprobación de carpeta o estado de mensaje;
`delivered` necesita resultado explícito. Cola, pausa, comprobación, fallo, caducidad, cancelación y desconocido
permanecen distintos. SES y SendGrid necesitan función y permisos de consulta correspondientes.
Enviados Graph o Gmail no demuestra entrega. Feishu/Lark usa `send_status` por destinatario para distinguir
entrega, rechazo y procesamiento pendiente.
Estadísticas públicas Direct Mail carecen de ID de mensaje; RenoP no las consulta por mensaje y conserva
`accepted` sin atribuir el resultado de otro. Cloudflare devuelve resultado inicial directamente y no se
supone un endpoint individual de consulta inexistente.

Las consultas posteriores usan espera progresiva acotada. Fallos repetidos o caducidad dejan resultado
desconocido y registro global. Se conservan códigos externos en registros administrativos;
el estado público omite destinatarios, contenido, credenciales y diagnósticos crudos.

## Plantillas y notificaciones

`template_style` elige `card`, `compact` o `notice`: superficies neutras, tarjetas redondeadas, botones y
paleta clara u oscura. Se usa idioma de cuenta destinataria; registros y destinatarios sin preferencia
usan `Accept-Language` de la página y después `en-US`. Se admiten los diez idiomas de la interfaz.
El idioma se captura al encolar; `locale` global antiguo se ignora y no aparece en ajustes.
Todos incluyen texto alternativo, sustituciones escapadas y acciones HTTPS limitadas a la instancia.

```text
registration_verify, registration_success, password_reset, password_changed,
email_verify, email_changed, account_banned, account_unbanned,
collaboration_invitation, super_team_invitation, unusual_login,
security_changed, account_retired, test
```

Cambios de contraseña y Passkey, permisos, bloqueos, cuotas de usuario, revisiones, invitaciones y mensajes
usan eventos duraderos. Se deduplican notificaciones; activar correo no reproduce auditoría antigua.
Los avisos de red nueva comparan IPv4 /24 o IPv6 /56 del acceso anterior: señalan cambio de red, no ubicación.
Mensajes dependientes de cuenta revalidan cuenta activa y correo de seguridad al enviar.
Retirarla elimina sus mensajes en cola.

## API administrativa

```http
GET /api/settings/mail
PUT /api/settings/mail
GET /api/settings/mail/presets
POST /api/settings/mail/test
GET /api/settings/mail/accounts/:id
GET /api/settings/mail/jobs?limit=20&offset=0&status=failed
GET /api/settings/mail/templates/:scene?style=card
GET /api/auth/mail/:id
```

Los ajustes exigen administración. JSON sustituye configuración con límite de 1 MiB.
GET y PUT correctos omiten credenciales y devuelven `secrets_configured`, mapeando ID de cuenta a campos
configurados. Con el mismo proveedor, cadenas vacías conservan valores; usa
`clear_secrets: {"primary":["password"]}` para eliminarlos.
Los siete campos de solo escritura son `password`, `api_key`, `api_secret`, `session_token`,
`client_secret`, `access_token` y `refresh_token`. La clave duradera nunca se acepta ni devuelve aquí.

La prueba usa ajustes guardados y este JSON:

```json
{"account_id": "primary", "to": "receiver@example.com"}
```

Encolar correctamente devuelve HTTP 202, no acredita entrega:

```json
{"id": "opaque-job-id", "status": "queued", "ticket": "private-status-capability"}
```

Consulta estado de autenticación con `X-Renop-Mail-Ticket` devuelto o sesión de la cuenta propietaria.
Mantén recibo privado y fuera de URL. Propiedad o recibo inválidos devuelven 404; almacenamiento no disponible, 503.
El estado de cuenta incluye uso, intentos, cuotas, saldo, coste estimado y última calibración.
Trabajos admiten `limit` 1–50, `offset` 0–10000 y filtro `status` exacto opcional.
Las vistas previas devuelven asunto, HTML y texto.

SMTP solo conserva credenciales si no cambian host ni usuario.

## Almacenamiento y límites

Se admiten 64 cuentas, 1000 reglas de destinatario y 20 tramos de precio por cuenta.
Intervalos tienen máximo un año; cuotas y volúmenes, mil millones de mensajes.
Texto más HTML renderizados y cada respuesta externa se limitan a 128 KiB; un trabajo tiene un destinatario
y dura como máximo 24 horas. La cola permite 2048 activos y 12 048 registros totales.
Mantenimiento reduce historial completo hacia 8000 filas y elimina registros de más de siete días.
Caducan contadores IP sin uso y estados de emisor eliminado se limpian tras 24 horas.

Contenido y credenciales rotatorias se cifran con `mail.encryption_key` persistente de `renop-settings.db` privada.
Copia clave y base de datos juntas; perderla o sustituirla impide descifrar pendientes y estados de cuenta.
Trabajos finalizados descartan HTML y texto; solicitudes interrumpidas los retienen cifrados hasta limpiar historial.
Registros y API no exponen cuerpos ni direcciones.

Tras aceptación sin resultado inicial de entrega, RenoP registra `accepted` y deja de consultar conectores
sin búsqueda individual compatible, incluidos Cloudflare y Alibaba Direct Mail. Aceptar no demuestra entrega.
Los antiguos `queued_provider` se muestran como `accepted` y no se reintentan.
