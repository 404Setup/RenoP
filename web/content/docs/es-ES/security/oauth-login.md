---
title: Acceso mediante terceros
order: 7
category: Seguridad
description: Configura Microsoft, Google, GitLab, Cloudflare, Stack Exchange y proveedores OAuth personalizados
---

# Acceso mediante terceros

## Configurar proveedores

En los ajustes administrativos, abre **Acceso mediante terceros** para configurar GitHub y otros proveedores.
GitHub es la entrada integrada de identificador fijo `github`; se activa o desactiva allí. Añade hasta doce clientes
adicionales con identificadores únicos en minúsculas de hasta 32 caracteres, empezando por letra y usando letras,
dígitos, guiones bajos o guiones. Los identificadores guardados representan vínculos existentes y no se editan.
Cada cuenta admite un vínculo GitHub y hasta doce vínculos adicionales.

GitHub conserva `server.github_oauth` y `/api/auth/github/callback` por compatibilidad. Ajustes y vínculos existentes
aparecen automáticamente en la interfaz unificada. El identificador del cliente admite 128 bytes y el secreto,
512; solo se conserva un secreto vacío con el mismo identificador de cliente. Se mantienen autorización de usuarios
y organizaciones, correo verificado y sincronización manual de avatar GitHub.

Los demás ajustes y protocolos siguientes describen clientes OAuth adicionales; GitHub conserva su flujo de
autorización y ruta de retorno compatibles.

Registra una aplicación web en el proveedor y permite exactamente
`https://renop.example/api/auth/oauth/<provider-id>/callback`. Endpoints y retornos necesitan HTTPS, salvo HTTP
local de desarrollo. Nuevas autorizaciones usan de inmediato los ajustes guardados; los cambios invalidan las
pendientes.

| Plantilla       | Configuración y opciones de la aplicación                                                                                                                                                                                                                                                                                                                              | Tratamiento del correo                                                                                                               |
|-----------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|--------------------------------------------------------------------------------------------------------------------------------------|
| `microsoft`     | [Plataforma de identidad Microsoft](https://learn.microsoft.com/en-us/entra/identity-platform/v2-protocols-oidc); `tenant` admite `common`, `organizations`, `consumers` o UUID de Entra. Haz coincidir tipos de cuenta de la aplicación. Ámbitos predeterminados: `openid profile email`.                                                                             | [UserInfo](https://learn.microsoft.com/en-us/entra/identity-platform/userinfo) no acredita correo verificado; requiere código RenoP. |
| `google`        | [Google OpenID Connect](https://developers.google.com/identity/openid-connect/openid-connect); ámbitos predeterminados: `openid profile email`.                                                                                                                                                                                                                        | Solo considera verificada la dirección cuando `email_verified` es booleano `true`.                                                   |
| `gitlab`        | [GitLab OpenID Connect](https://docs.gitlab.com/integration/openid_connect_provider/); `base_url` usa `https://gitlab.com` por defecto o una instancia autoalojada. Ámbitos: `openid profile email`.                                                                                                                                                                   | Requiere código si no devuelve contacto verificado.                                                                                  |
| `cloudflare`    | [Crea un cliente OAuth](https://developers.cloudflare.com/fundamentals/oauth/create-an-oauth-client/) e [intégralo](https://developers.cloudflare.com/fundamentals/oauth/integrate-with-cloudflare/). `/oauth2/userinfo` aporta el sujeto estable `sub`. Clientes privados se limitan a miembros de la cuenta Cloudflare; los públicos necesitan verificar el dominio. | Recupera correo verificado con `user-details.read`; si no, exige código RenoP.                                                       |
| `stackexchange` | Registra una [aplicación Stack Apps](https://stackapps.com/help/api-authentication), configura credenciales y clave API y elige `site` (`stackoverflow` por defecto). RenoP sigue el [flujo de código de autorización](https://api.stackexchange.com/docs/authentication) con PKCE y usa `account_id` de la red.                                                       | No aporta correo de contacto; exige código RenoP.                                                                                    |
| `custom`        | Configura URL de autorización, token e información del usuario y rutas JSON. Añade emisor y JWKS para OpenID Connect.                                                                                                                                                                                                                                                  | Solo confía en correo mapeado si su verificación mapeada es booleano `true`; si no, necesita código.                                 |

Microsoft admite cuentas personales y Entra ID según tenant y registro. Cloudflare y Stack Exchange no necesitan
inventar un mapeo de correo. Si sus usuarios deben registrarse, activa primero
el [envío de correo](../configuration/mail.md).

## Guías de configuración

### GitHub

En GitHub abre **Settings** -> **Developer settings** -> **OAuth Apps** y elige **New OAuth App**, o entra en
los ajustes de desarrollo de tu organización.

Configura la aplicación:

- **Application name**: Nombre visible, por ejemplo `RenoP`.
- **Homepage URL**: URL raíz de la instancia, por ejemplo `https://renop.example`.
- **Authorization callback URL**: Ruta GitHub específica `https://renop.example/api/auth/github/callback`.
  GitHub usa esta ruta fija, no una subruta dinámica de proveedor.

Registra la aplicación, genera **Client Secret** y guarda **Client ID** y **Client Secret**. En los ajustes RenoP
abre **Acceso mediante terceros**, selecciona **GitHub**, introduce las credenciales y activa el proveedor.

### Microsoft Entra ID

Accede al centro administrativo Entra o Azure. Abre **Identity** -> **Applications** -> **App registrations**
y elige **New registration**.

Configura el registro:

- **Name**: Nombre de la aplicación, por ejemplo `RenoP`.
- **Supported account types**:
    - Cuentas personales y cualquier directorio: selecciona "Accounts in any organizational directory and personal
      Microsoft accounts" y configura `tenant: common`.
    - Cuentas de trabajo o estudio entre organizaciones: "Accounts in any organizational directory" y
      `tenant: organizations`.
    - Solo cuentas personales: "Personal Microsoft accounts only" y `tenant: consumers`.
    - Solo tu tenant: "Accounts in this organizational directory only" y su GUID Directory (tenant) ID como `tenant`.
- **Redirect URI**: Plataforma "Web" y `https://renop.example/api/auth/oauth/microsoft/callback`.

En **Certificates & secrets**, crea un secreto y copia inmediatamente **Value**. En **API permissions**, confirma
el permiso delegado `User.Read` y ámbitos `openid`, `profile` y `email`. Añade en RenoP un proveedor `microsoft`
con identificador, secreto y tenant.

### Google Cloud

Abre Google Cloud Console y **APIs & Services** -> **Credentials**.

Si aún no configuraste **OAuth consent screen**:

- Elige usuario **External**, o Internal para Google Workspace, rellena la aplicación y añade ámbitos `openid`,
  `.../auth/userinfo.email` y `.../auth/userinfo.profile`.

En **Credentials**, elige **Create Credentials** -> **OAuth client ID**:

- **Application type**: Web application.
- **Authorized redirect URIs**: `https://renop.example/api/auth/oauth/google/callback`.

Guarda y copia **Client ID** y **Client Secret**. En RenoP añade tipo `google` e introduce ambas credenciales;
los ámbitos predeterminados son `openid profile email`.

### GitLab

Crea una aplicación OAuth en GitLab.com o tu instancia:

- Para toda la instancia: **Admin Area** -> **Applications**.
- Para tu perfil: **User Settings** -> **Applications**.
- Para un grupo: **Settings** -> **Applications** del grupo.

Configura:

- **Name**: Nombre de la aplicación.
- **Redirect URI**: `https://renop.example/api/auth/oauth/gitlab/callback`.
- **Confidential**: Mantén activado.
- **Scopes**: `openid`, `profile`, `email` y `read_user`.

Guarda **Application ID** y **Secret**. Añade tipo `gitlab` en RenoP. Para una instancia autoalojada, establece
`base_url` con su dominio, por ejemplo `https://gitlab.example.com`.

### Cloudflare

En el panel Cloudflare abre **Manage Account** -> **OAuth clients**.

Elige **Create client** y configura aplicación y protocolo:

- **Client name**: Nombre del cliente, por ejemplo `RenoP`.
- **Response type**: Permite Token, ID Token y Code, con selección múltiple. **Selecciona `Code`**, ya que RenoP
  usa código de autorización.
- **Grant type**: Permite Authorization Code y Refresh Token. **Selecciona `Authorization Code`**.
- **Redirect URLs**: Ruta completa, por ejemplo `https://renop.example/api/auth/oauth/cloudflare/callback`;
  sustituye `cloudflare` si tu identificador es otro.
- **Client URL**, opcional: Inicio de RenoP, por ejemplo `https://renop.example`. Es obligatorio si después haces
  público el cliente y verificas dominio mediante TXT DNS; es opcional para clientes privados de tu cuenta.
- **Token authentication method**: Debe coincidir con RenoP:
    - **Client Secret POST**, predeterminado y recomendado: Se envía secreto en el cuerpo de intercambio;
      RenoP usa `client_secret_post` por defecto.
    - **Client Secret Basic**: Se envía por cabecera HTTP Basic. Configura `client_secret_basic`; RenoP también
      negocia automáticamente tras HTTP 401.
    - **PKCE**: Cliente público sin secreto; usa `none` y no se exige secreto.
- **Post-logout redirect URLs**, opcional: Destino tras cerrar sesión, por ejemplo `https://renop.example`.
- **Allowed CORS origins**, opcional: Puede quedar vacío; RenoP intercambia tokens entre servidores.

Elige **Continue** y configura los ámbitos:

- Selecciona permisos API necesarios, al menos uno como `User Details: Read`.
- **Scopes Configuration**: Deja vacío en RenoP para valores predeterminados o introduce ámbitos concedidos separados
  por espacios o comas, por ejemplo `memberships.read, user-details.read, offline_access, openid`.
- **Sincronización de correo y perfil**: Con `user-details.read`, RenoP consulta `/client/v4/user` durante acceso
  y registro para recuperar usuario y correo verificado, omitiendo verificación manual. Sin ese permiso, usuarios
  nuevos se identifican por `sub` de `/oauth2/userinfo` y verifican correo mediante código RenoP.

Guarda el cliente y copia **Client ID** y **Client Secret** de la ventana, mostrado una sola vez. Debe ser el secreto
OAuth, no un token API ni Global API Key de Cloudflare. Añade tipo `cloudflare`, identificador, secreto cuando
corresponda
y método de autenticación coincidente (`client_secret_post` por defecto). Se recortan espacios al inicio y final.

### Stack Exchange

Registra la aplicación en `https://stackapps.com/apps/oauth/register`.

Introduce:

- **Application Name**: Nombre de la aplicación.
- **OAuth Domain**: Host RenoP sin esquema ni puerto, por ejemplo `renop.example`.
- **Enable Client Side Flow**: Desactivado.

Envía el formulario y guarda **Client Id**, **Client Secret** y **Key**, necesaria para autenticar solicitudes API
y cuotas. Añade tipo `stackexchange` en RenoP con esos valores. `site` usa `stackoverflow` por defecto.

### Proveedores personalizados

Para OpenID Connect u OAuth 2.0 como Keycloak, Authentik, Authelia, Casdoor o Dex, elige `custom`.

Configura endpoints:

- **Authorize URL**: Redirección de autorización.
- **Token URL**: Intercambio de tokens.
- **UserInfo URL**: Información del perfil.
- **Issuer** y **JWKS URL**: Obligatorios para verificar firmas OIDC.
- **Scopes**: Separados por espacios, incluidos `openid profile email` para OIDC.
- **Token Auth**: `client_secret_post` o `client_secret_basic`, según el proveedor.

Configura mapeos:

- `subject`: Ruta al identificador único estable, como `sub` o `id`.
- `username` y `name`: Rutas al usuario y nombre visible.
- `email` y `email_verified`: Rutas a dirección y verificación booleana.

## Configuración y credenciales

Los proveedores adicionales se guardan en `server.oauth_providers`. Este ejemplo los mantiene desactivados hasta
sustituir sus credenciales:

```yaml
server:
  oauth_providers:
    - id: microsoft
      type: microsoft
      name: Microsoft
      enabled: false
      client_id: ""
      client_secret: ""
      callback_url: https://renop.example/api/auth/oauth/microsoft/callback
      tenant: common
    - id: example
      type: custom
      name: Example Identity
      enabled: false
      client_id: ""
      client_secret: ""
      callback_url: https://renop.example/api/auth/oauth/example/callback
      authorize_url: https://identity.example/authorize
      token_url: https://identity.example/token
      userinfo_url: https://identity.example/userinfo
      scopes: ""
      token_auth: client_secret_post
      disable_pkce: false
      claims:
        subject: user.id
        username: user.username
        name: user.name
        email: user.email
        email_verified: user.email_verified
        avatar: user.picture
```

`name` admite 80 bytes UTF-8; `client_id`, 512; secretos y claves API, 4096. `scopes` es una cadena separada por
espacios de hasta 1024 bytes; las URL, 2048. Las plantillas integradas aportan endpoints y mapeos oficiales;
usa `custom` para estructuras distintas.

Los `claims` personalizados eligen escalares mediante rutas JSON con puntos e índices numéricos, como `user.id`
o `items.0.id`, de hasta 128 caracteres. `subject` debe ser estable: nombres y correos no son identidad de cuenta.
Los identificadores numéricos conservan precisión; campos opcionales pueden omitirse. La cadena `"true"` no verifica
correo.

`token_auth` admite `client_secret_post`, `client_secret_basic` o `none`. PKCE S256 está activo por defecto.
`disable_pkce: true` solo se permite en proveedores personalizados con secreto. Para OpenID Connect establece
`issuer` y `jwks_url` e incluye `openid` en ámbitos; se exige y verifica ID token. Los clientes solo OAuth
usan la respuesta autenticada de información del usuario.

Los personalizados solo OAuth incluyen la ruta del sujeto en la autoridad de identidad. Cambiarla obliga a
reconectar vínculos. Si activaste uno desde el commit `26a1c1a`, reconéctalo tras actualizar a esta regla de
aislamiento.
OIDC sigue usando el sujeto verificado del ID token. Cloudflare usa `sub`; su plantilla no ofrece importar foto
ni importar correo desde el perfil. Si `user-details.read` permite consultar correctamente correo verificado,
el registro lo usa sin código RenoP. Si no, exige datos manuales y código RenoP.

Leer ajustes expone `client_secret_configured` y `api_key_configured` con secretos vacíos. Escribir vacío solo
conserva la credencial con igual identificador, tipo, identificador de cliente y endpoint de token.
`clear_client_secret` y `clear_api_key` las eliminan explícitamente. Cambiar cliente o endpoint exige introducirlas
otra vez. Eliminar un proveedor impide autorizaciones nuevas, pero conserva vínculos para que puedan desconectarse.

## Registro y controles de cuenta

Acceder con un proveedor sin vínculo inicia el [registro](./registration.md). No existe cuenta ni sesión hasta
confirmar y establecer contraseña. Todos usan confirmación de diez minutos, espera del proveedor, cupo IP,
política de correo, límites de nombres y cuotas de avatar. Nunca se seleccionan ni fusionan cuentas por correo
coincidente.

La respuesta pendiente incluye `provider`, `provider_name`, `email_required`, `mail_enabled` y `avatar_available`.
Si `email_required` es true, hay que introducir y verificar dirección aunque exista una sugerencia no verificada.
Envía `provider` y `email` a la ruta de códigos de registro; conserva el identificador al confirmar y añade `code`.
Sustituir el código no amplía el plazo original ni restablece intentos fallidos. Sin envío de correo, un proveedor
que exija verificación no puede completar el registro.

Un correo verificado queda fijo durante confirmación y no necesita código. Importar usuario, apodo o avatar es
opcional; fotos ausentes o excesivas no cancelan el registro. Los nombres respetan límites locales y duplicados
requieren sustitución manual.

Desde el editor puedes conectar o actualizar proveedor, importar foto, usar su correo verificado reciente o
quitarlo. Verificar correo exige autorización nueva y no cambia el vínculo de acceso. Sin afirmación de correo
verificado no aparece esa acción. Importar foto exige identidad vinculada a la cuenta actual. Antes de desconectar,
el servidor conserva otro método principal. La [verificación en dos pasos](./two-step-verification.md), bloqueos
y cierre permanente también se aplican al acceso externo.

## API

| Método | Ruta                                 | Contrato                                                                           |
|--------|--------------------------------------|------------------------------------------------------------------------------------|
| GET    | `/api/auth/oauth/providers`          | Lista pública de identificadores y nombres configurados                            |
| GET    | `/api/auth/oauth/:provider/start`    | `intent=login`, `register`, `link`, `email` o `avatar`; `return_to` local opcional |
| GET    | `/api/auth/oauth/:provider/callback` | Código de un solo uso y estado vinculado al navegador                              |
| GET    | `/api/auth/profile/oauth`            | Estados privados, acceso visible, fecha de autorización y acciones permitidas      |
| DELETE | `/api/auth/profile/oauth/:provider`  | Desconectar: `204`, o `409 oauth_last_login_method`                                |
| GET    | `/api/settings/oauth-providers`      | Vista administrativa de `providers` y `presets`, sin secretos                      |
| PUT    | `/api/settings/oauth-providers`      | Protobuf binario `OAuthSettings`: `providers`, `replace_providers: true`; 128 KiB  |

El perfil exige sesión actual. El retorno incluye marcador estable en `oauth` e identificador en `provider`;
la interfaz los traduce y elimina. No muestra respuestas externas crudas en errores. Las sesiones identifican
el método `oauth:<provider-id>` con posible sufijo `+totp` o `+passkey`.

## Autorización Maven de GitLab

Una autorización GitLab.com de la última hora puede verificar automáticamente un dominio nuevo `io.gitlab.<namespace>`.
RenoP acepta el espacio propio y grupos superiores de la afirmación de propietario de grupos. Membresías públicas,
subgrupos e identidades autoalojadas no autorizan el padre ni el espacio GitLab.com. Actualiza la conexión para
renovar la prueba. Cada identidad conserva como máximo 1001 espacios. Sigue disponible verificar biografía o descripción
pública.

## Seguridad y operación

Los retornos OAuth usan cookie HttpOnly de diez minutos, estado único del servidor y PKCE. Se retienen como máximo
2048 estados externos. Cambios de configuración invalidan retornos y registros pendientes. OIDC verifica firma,
emisor, audiencia, sujeto, nonce, tiempos y resumen del token cuando exista; admite RS256 y ES256. Las respuestas
externas se limitan a 1 MiB, con tiempos de espera acotados y proxy configurado.

El sujeto estable se vincula a tipo, cliente, endpoints y emisor verificado. Cambiar esta autoridad no transfiere
vínculos existentes. Los tokens de acceso y renovación de acceso del navegador se cifran por sesión con
`mfa_encryption_key` privada y se eliminan con ella. No aparecen en sesiones públicas, API ni registros.
Conserva la clave tras reiniciar. Los avatares protegidos del registro conservan su token temporal cifrado
hasta confirmar o caducar.

Retirar cuentas libera todos los vínculos atómicamente. Otra cuenta activa puede vincular la identidad liberada,
pero el nombre retirado queda reservado permanentemente, correos durante 14 días y actividad durante 30.
Un retorno o renovación tardíos no recrean vínculos de una cuenta retirada.

Identidad externa y cada correo obtenido deben estar disponibles conjuntamente antes de confirmar un vínculo.
Liberar una identidad no evita la propiedad de correo retenida por otra cuenta. Consulta
[alias de correo de acceso](./email-verification.md) para verificación, eliminación y retención.

## Cierre de sesión y revocación externa

La revocación al cerrar sesión está integrada para tokens de aplicación GitHub, Google, GitLab también autoalojado,
Cloudflare y Stack Exchange. Para personalizados o Microsoft configura `revocation_url` solo si el servicio publica
un endpoint RFC 7009. No se adivinan rutas ni se usa cierre administrativo global del proveedor. Algunos revocan
toda la concesión aunque se aporte un token. Sesiones anteriores a la retención deben acceder de nuevo para obtener
una concesión revocable.

`logout_url` opcional admite un endpoint POST/Bearer entre servidores explícitamente compatible; no es URL de
cierre del navegador. Primero se revocan sesiones locales; fallar el cierre externo no omite intentos de revocación.
`perms` es JSON acotado específico del proveedor, no sustituye `scopes` ni garantiza compatibilidad.
`reuse_authorization` pide acceso silencioso OIDC y permite una alternativa interactiva nueva; el proveedor
sigue decidiendo si hace falta consentimiento.

El descubrimiento público y el estado privado usan protobuf binario. Los ajustes usan `OAuthSettings` y escrituras
con `replace_providers: true`. Consulta la [API de autenticación](../api/authentication.md) para formatos de retorno
firmado.
