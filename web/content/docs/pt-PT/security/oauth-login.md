---
title: Login de terceiros
order: 7
category: Segurança
description: Configurar Microsoft, Google, GitLab, Cloudflare, Stack Exchange e fornecedores personalizados OAuth
---

# Login de terceiros

## Configurar fornecedores

Nas definições do administrador, abra **Login de terceiros**
para configurar GitHub e outros fornecedores. GitHub é a entrada
integrada com o ID fixo `github` ; ative ou desative-o aí.
Adicione até 12 outros clientes com IDs únicos em letras
minúsculas até 32 caracteres, começando com uma letra e
utilizando letras, dígitos, sublinhados ou hífens. Os IDs
guardados identificam as ligações existentes e não podem ser
editados. Cada conta suporta uma ligação GitHub e até 12 outras
ligações de fornecedor.

GitHub retém `server.github_oauth` e o callback
`/api/auth/github/callback` para compatibilidade. As definições
e ligações existentes aparecem automaticamente na interface
unificada. O seu ID de cliente está limitado a 128 bytes e o seu
segredo a 512 bytes; um segredo em branco é retido apenas para o
mesmo ID de cliente. GitHub a autorização do utilizador e a
organização, o e-mail verificado e a sincronização manual do
avatar continuam disponíveis.

Os restantes detalhes de configuração e protocolo do fornecedor
abaixo descrevem os clientes OAuth adicionais; GitHub mantém o
seu fluxo de autorização existente e o retorno de chamada de
compatibilidade.

Registe uma aplicação web junto do fornecedor e permita o
retorno de chamada exato
`https://renop.example/api/auth/oauth/<provider-id>/callback` .
Os endpoints e os callbacks OAuth requerem HTTPS, exceto os
endereços de loopback HTTP utilizados para o desenvolvimento. As
novas autorizações usam configurações guardadas imediatamente;
alterações invalidam autorizações já em curso.

| Predefinido     | Configuração e opções da aplicação                                                                                                                                                                                                                                                                                                                                                                                | Tratamento de e-mail                                                                                                                           |
|-----------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|------------------------------------------------------------------------------------------------------------------------------------------------|
| `microsoft`     | [Plataforma de identidade Microsoft](https://learn.microsoft.com/en-us/entra/identity-platform/v2-protocols-oidc); `tenant` é `common`, `organizations`, `consumers` ou um UUID de tenant do Entra. Combine os tipos de conta suportados pela aplicação. Escopos standard: `openid profile email`.                                                                                                                | [UserInfo](https://learn.microsoft.com/en-us/entra/identity-platform/userinfo) não afirma verificação de e-mail; é necessário um código RenoP. |
| `google`        | [Google OpenID Connect](https://developers.google.com/identity/openid-connect/openid-connect); escopos padrão: `openid profile email`.                                                                                                                                                                                                                                                                            | Aceita um endereço apenas verificado quando `email_verified` é booleano `true`.                                                                |
| `gitlab`        | [GitLab Ligação OpenID](https://docs.gitlab.com/integration/openid_connect_provider/); `base_url` é padronizado como `https://gitlab.com` e pode selecionar uma instância auto-hospedada. Escopos padrão: `openid profile email`.                                                                                                                                                                                 | Requer um código se não for devolvido um e-mail de contacto verificado.                                                                        |
| `cloudflare`    | [Crie um cliente OAuth](https://developers.cloudflare.com/fundamentals/oauth/create-an-oauth-client/) e [integre-o](https://developers.cloudflare.com/fundamentals/oauth/integrate-with-cloudflare/). O endpoint `/oauth2/userinfo` fornece o assunto estável (`sub`). Os clientes particulares estão restritos aos membros da conta Cloudflare; clientes públicos exigem a verificação de domínio de Cloudflare. | Recupera automaticamente o e-mail verificado se `user-details.read` for concedido; caso contrário, será necessário um código RenoP.            |
| `stackexchange` | Registe uma [aplicação Stack Apps](https://stackapps.com/help/api-authentication), defina as suas credenciais de cliente e a chave API e escolha `site` (padrão `stackoverflow`). RenoP segue o [fluxo do código de autorização](https://api.stackexchange.com/docs/authentication) com PKCE e utiliza a rede `account_id`.                                                                                       | Nenhum e-mail de contacto é fornecido; é necessário um código RenoP.                                                                           |
| `custom`        | Configure URLs de autorização, token e informações do utilizador, bem como caminhos de campo JSON. Adicione as definições de emissor e JWKS para o OpenID Connect.                                                                                                                                                                                                                                                | Um e-mail mapeado é fiável apenas com um campo de verificação booleano mapeado `true`; caso contrário, será necessário um código.              |

A Microsoft suporta contas pessoais e contas Entra ID de acordo
com o locatário e o registo da aplicação. Cloudflare e o Stack
Exchange não requerem um mapeamento de e-mail fabricado. Se os
seus utilizadores precisarem de se registar, ative primeiro
[entrega de e-mail](../configuration/mail.md) .

## Guias de configuração do fornecedor

### GitHub

Navegue até GitHub **Definições** -> **Definições do
programador** -> **OAuth Aplicações** e selecione **Novo OAuth
Aplicação** (ou abra as Definições do programador na sua
organização).

Defina os parâmetros da aplicação:

- **Nome da aplicação**: o nome de apresentação da sua aplicação (por exemplo, `RenoP`).
- **URL da página inicial**: o URL raiz da sua instância RenoP (por exemplo, `https://renop.example`).
- **URL de retorno de chamada de autorização**: o URL de retorno de chamada dedicado GitHub
  `https://renop.example/api/auth/github/callback`.
  Note que GitHub utiliza esta rota fixa em vez de um subcaminho de fornecedor dinâmico.

Registe a aplicação, gere um **Segredo do Cliente** e registe o **ID do Cliente** e o **Segredo do Cliente**. Nas
definições do
administrador RenoP em **Login de terceiros**, abra a entrada
integrada **GitHub**, forneça as credenciais e ative o
fornecedor.

### ID de entrada Microsoft

Entre no centro de administração do Microsoft Entra ou no portal
do Azure. Aceda a **Identidade** -> **Aplicações** -> **Registos
de aplicações** e clique em **Novo registo**.

Configure o registo:

- **Nome**: Nome da aplicação (por exemplo, `RenoP`).
- **Tipos de conta suportados**:
    - Para contas pessoais da Microsoft e qualquer diretório organizacional: selecione "Contas em qualquer diretório
      organizacional
      e contas pessoais da Microsoft" e defina `tenant: common` em RenoP.
    - Para contas empresariais e escolares em organizações: selecione "Contas em qualquer diretório organizacional" e
      defina
      `tenant: organizations` em RenoP.
    - Apenas para contas pessoais: selecione "Apenas contas pessoais da Microsoft" e defina `tenant: consumers` em
      RenoP.
    - Apenas para o seu locatário único: selecione "Contas apenas neste diretório organizacional" e defina `tenant` como
      o seu
      GUID de ID do diretório (locatário).
- **URI de redireccionamento**: Selecione a plataforma "Web" e introduza
  `https://renop.example/api/auth/oauth/microsoft/callback`.

Em **Certificados e segredos**, adicione um novo segredo do
cliente e copie o seu **Valor** imediatamente. Verifique em **Permissões API** se a permissão delegada `User.Read` está
presente com os escopos `openid` , `profile` e `email` . Em
RenoP, adicione um fornecedor do tipo `microsoft` e introduza o
ID do cliente, o segredo do cliente e o tenant.

### Google Cloud

Abra a Consola Google Cloud e navegue até **APIs e serviços** ->
**Credenciais**.

Se ainda não configurou o **OAuth ecrã de consentimento**:

- Escolha o tipo de utilizador **Externo** (ou Interno para utilizadores do Google Workspace), forneça os detalhes da
  aplicação e adicione o
  escopos `openid`, `.../auth/userinfo.email` e `.../auth/userinfo.profile`.

Em **Credenciais**, clique em **Criar credenciais** -> **OAuth
ID do cliente**:

- **Tipo de aplicação**: Aplicação Web.
- **URIs de redireccionamento autorizados**: Adicionar `https://renop.example/api/auth/oauth/google/callback`.

Guarde e copie o **ID do cliente** e o **Segredo do cliente**.
Em RenoP, adicione um fornecedor com o tipo `google` e introduza
o ID do cliente e o segredo do cliente (escopos padrão:
`openid profile email` ).

### GitLab

Em GitLab.com ou na sua instância auto-hospedada GitLab, crie
uma aplicação OAuth:

- Para acesso em toda a instância: **Área administrativa** -> **Aplicações**.
- Para o seu perfil de utilizador: **Definições de utilizador** -> **Aplicações**.
- Para um grupo: Grupo **Definições** -> **Aplicações**.

Defina os parâmetros:

- **Nome**: Nome da aplicação.
- **URI de redireccionamento**: `https://renop.example/api/auth/oauth/gitlab/callback`.
- **Confidencial**: Manter ativado.
- **Escopos**: Verificar `openid`, `profile`, `email` e `read_user`.

Guarde e registe o **ID da aplicação** (ID do cliente) e o **Segredo**. Em RenoP, adicione um fornecedor com o tipo
`gitlab` . Se estiver a ligar a uma instância auto-hospedada,
defina `base_url` como o domínio da sua instância (por exemplo,
`https://gitlab.example.com` ).

### Cloudflare

No painel Cloudflare, navegue até **Gerir conta** -> **OAuth
clientes**.

Clique em **Criar cliente** e defina as definições da aplicação
e do protocolo:

- **Nome do cliente**: Introduza um nome para o cliente (por exemplo, `RenoP`).
- **Tipo de resposta**: Suporta Token, ID e Code Token (seleção múltipla). **Deve selecionar `Code`** (RenoP utiliza
  fluxo de código de autorização).
- **Tipo de concessão**: Suporta código de autorização e token de atualização (seleção múltipla). **Deve selecionar
  `Authorization Code`**.
- **URLs de redireccionamento**: introduza o URL de retorno de chamada RenoP completo, como
  `https://renop.example/api/auth/oauth/cloudflare/callback` (substitua `cloudflare` pelo seu ID de fornecedor
  personalizado se
  aplicável).
- **URL do cliente** (opcional): página inicial da instância RenoP (por exemplo, `https://renop.example`). Obrigatório
  se planeia promover o
  cliente para um cliente público posteriormente (exigindo a verificação de domínio através do registo DNS TXT);
  opcional para clientes particulares usados
  exclusivamente na sua conta Cloudflare.
- **Método de autenticação de tokens** (selecione um dos três, correspondente à configuração RenoP):
    - **Segredo do cliente POST** (padrão e recomendado): o cliente envia o segredo no corpo do pedido de troca de
      tokens. Em
      RenoP, o método de autenticação por token está padronizado como `client_secret_post`.
    - **Segredo do cliente Basic**: O cliente envia o segredo através do cabeçalho de autorização HTTP Basic. Se
      selecionado em
      Cloudflare, defina o método de autenticação de tokens de RenoP como `client_secret_basic`. RenoP inclui também
      negociação se for devolvido HTTP 401.
    - **PKCE**: Modo cliente público sem segredo do cliente. Defina o método de autenticação de tokens de RenoP para
      `none` (nenhum cliente
      segredo necessário).
- **URLs de redireccionamento pós-logout** (opcional): destino pós-logout, como `https://renop.example`.
- **Origens CORS permitidas** (opcional): origens cruzadas permitidas; pode ser deixado em branco enquanto a troca de
  tokens é realizada
  servidor para servidor por RenoP.

Clique em **Continuar** e configure os escopos de permissão:

- Selecione as permissões de API necessárias para o cliente (pelo menos uma permissão como `User Details: Read`).
- **Configuração dos escopos**: Nas definições do fornecedor de RenoP, deixe o campo Escopos vazio (padrão) ou introduza
  os escopos
  concedido em Cloudflare (suporta listas separadas por espaço ou vírgula, por ex.
  `memberships.read, user-details.read, offline_access, openid`).
- **Sincronização de e-mail e perfil**: se `user-details.read` for concedido, RenoP chamará automaticamente a API de
  Cloudflare (`/client/v4/user`) durante o login e registo para recuperar o e-mail e o nome de utilizador da conta
  verificada, ignorando
  verificação manual de e-mail. Se não for concedido, os novos utilizadores iniciam sessão com o assunto (`sub`)
  fornecido por `/oauth2/userinfo`
  e verifique o seu e-mail através de um código de e-mail RenoP.

Guarde o cliente e copie o **ID do cliente**, bem como o **Segredo do cliente** apresentado no pop-up (mostrado apenas
uma vez; note que este deve ser o segredo do cliente OAuth, e
não um token API Cloudflare ou chave API global). Em RenoP,
adicione um fornecedor com o tipo `cloudflare` , introduzindo o
ID do cliente, o segredo do cliente (se aplicável) e o método de
autenticação de token correspondente (o predefinido é
`client_secret_post` ). Os espaços em branco à esquerda e à
direita são automaticamente cortados.

### Troca de pilha

Registe uma aplicação no Stack Apps em
`https://stackapps.com/apps/oauth/register` .

Introduza os detalhes:

- **Nome da Aplicação**: Nome da sua aplicação.
- **OAuth Domínio**: O domínio host de RenoP sem esquema ou porta (por exemplo, `renop.example`).
- **Ativar fluxo do lado do cliente**: deixar desativado.

Submeta o formulário e registe o **ID do cliente**, o **Segredo
do cliente** e a **Chave** (a chave API necessária para
autenticar os pedidos e as quotas da API). Em RenoP, adicione um
fornecedor com o tipo `stackexchange` , fornecendo o ID do
cliente, o segredo do cliente e a chave API. A opção `site` está
padronizada como `stackoverflow` .

### Fornecedores personalizados

Para servidores OpenID Connect ou OAuth 2.0, como Keycloak,
Authentik, Authelia, Casdoor ou Dex, selecione o tipo de
fornecedor `custom` .

Configure os terminais:

- **URL de autorização**: endpoint de redireccionamento de autorização.
- **URL do token**: endpoint de troca de tokens.
- **UserInfo URL**: endpoint da informação do perfil do utilizador.
- **Emissor** e **URL JWKS**: obrigatório para verificação de assinaturas OIDC.
- **Escopos**: escopos delimitados por espaço, incluindo `openid profile email` para OIDC.
- **Token Auth**: Escolha `client_secret_post` ou `client_secret_basic` conforme exigido pelo seu fornecedor.

Configure os mapeamentos de campos:

- `subject`: Caminho para o identificador estável único (por exemplo, `sub` ou `id`).
- `username` e `name`: caminhos para os identificadores de utilizador e nomes de visualização.
- `email` e `email_verified`: caminhos para o endereço de e-mail e o seu sinalizador de verificação booleano.

## Configuração e credenciais

Os fornecedores adicionais são armazenados em
`server.oauth_providers` . O exemplo seguinte mantém os clientes
desativados até que as suas credenciais sejam substituídas:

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

`name` permite 80 bytes UTF-8; `client_id` permite 512 bytes;
segredos e chaves API permitem 4.096 bytes. `scopes` é uma
sequência separada por espaços de, no máximo, 1.024 bytes. Os
URLs dos endpoints permitem 2.048 bytes. As predefinições
integradas fornecem os seus endpoints oficiais e mapeamentos de
declarações; utilize `custom` para outros layouts.

Personalizado `claims` selecione valores escalares utilizando
caminhos JSON pontilhados e índices de matriz numérica, por
exemplo `user.id` ou `items.0.id` . Os caminhos permitem 128
caracteres. `subject` deve ser um identificador de fornecedor
estável; nomes e e-mails não devem servir como identidade da
conta. Os identificadores numéricos mantêm a sua precisão. Os
campos de perfil opcionais podem ser omitidos. Uma string como
`"true"` não verifica um e-mail.

O `token_auth` personalizado aceita `client_secret_post` ,
`client_secret_basic` ou `none` . PKCE O S256 está ativado por
defeito. `disable_pkce: true` é permitido apenas para
fornecedores personalizados com segredo de cliente. Para o
OpenID Connect, defina `issuer` e `jwks_url` e inclua `openid`
em `scopes` ; RenoP requer então e verifica um token de ID.
Apenas os clientes personalizados OAuth utilizam a resposta de
informação do utilizador autenticada.

Os clientes personalizados apenas OAuth incluem o caminho do
campo de assunto na sua autoridade de identidade. A alteração
deste campo requer a reconexão da ligação da conta. Se tiver
ativado um cliente personalizado OAuth apenas a partir do commit
`26a1c1a` , volte a ligá-lo após atualizar para esta regra de
isolamento. Os clientes OIDC continuam a utilizar o assunto do
token de ID verificado. Cloudflare utiliza `sub` como
identidade; a sua predefinição não expõe a importação de
fotografias ou uma ação de importação de e-mail de perfil.
Quando `user-details.read` permite uma pesquisa de e-mail
verificado com sucesso, o registo pode utilizar esse endereço
sem um código RenoP. Caso contrário, o registo requer os
detalhes manuais da conta e um código de e-mail RenoP.

As leituras das definições expõem `client_secret_configured` e
`api_key_configured` , com valores secretos em branco. Uma
gravação em branco preserva uma credencial guardada apenas para
o mesmo ID, tipo de fornecedor, ID de cliente e ponto final de
token. `clear_client_secret` e `clear_api_key` removem-nos
explicitamente. As alterações num cliente ou endpoint requerem a
reinserção de credenciais. A remoção de um fornecedor desativa
as autorizações futuras, mas mantém as ligações de contas para
que os utilizadores possam desligá-las.

## Registo e controlos de conta

Um login de fornecedor não ligado inicia
[registo de conta](./registration.md) . Nenhuma conta ou sessão
de login existe até que o utilizador confirme e defina uma
palavra-passe. O período de confirmação de dez minutos, o
período de espera do fornecedor, a permissão de IP, a política
de destinatário, os limites locais de nome de
utilizador/nickname e as quotas de avatar aplicam-se a todos os
fornecedores. As contas existentes nunca são selecionadas ou
fundidas por um endereço de e-mail correspondente.

A resposta pendente fornece `provider` , `provider_name` ,
`email_required` , `mail_enabled` e `avatar_available` . Quando
`email_required` for verdadeiro, o utilizador deverá introduzir
e verificar um endereço mesmo que o fornecedor tenha devolvido
uma sugestão não verificada. Envie `provider` juntamente com
`email` para o terminal do código de registo. Mantenha o mesmo
ID do fornecedor na confirmação final e inclua o `code`
recebido. A substituição do código não prolonga o prazo de
confirmação original nem reinicia as tentativas falhadas. Se o
correio não estiver disponível, um fornecedor que exija a
verificação de e-mail não poderá concluir o registo.

Se o fornecedor devolver um endereço verificado, este será
corrigido durante a confirmação e não será necessário qualquer
código. A importação do nome de utilizador, nickname e avatar é
opcional; fotos indisponíveis ou grandes não cancelam o registo.
Os nomes devem ainda satisfazer os limites de instância e os
nomes de utilizador duplicados requerem substituição manual.

No seu editor de perfil, ligue ou atualize um fornecedor,
importe a sua fotografia, utilize o seu último e-mail verificado
ou desligue-o. A verificação de e-mail requer uma nova
autorização do fornecedor e não altera a ligação de início de
sessão. Os fornecedores sem reivindicação de e-mail verificado
não mostram esta ação. A importação de fotografias requer que a
identidade do fornecedor selecionado esteja ligada à conta à
ordem. O servidor preserva outro método de início de sessão
primário antes de se desligar.
[Verificação em dois passos](./two-step-verification.md) ,
banimentos e encerramento permanente da conta aplicam-se ao
login do fornecedor.

## API

| Método  | Caminho                              | Contrato                                                                                                  |
|---------|--------------------------------------|-----------------------------------------------------------------------------------------------------------|
| OBTER   | `/api/auth/oauth/providers`          | Lista pública de IDs e nomes de fornecedores configurados                                                 |
| OBTER   | `/api/auth/oauth/:provider/start`    | `intent=login`, `register`, `link`, `email` ou `avatar`; local opcional `return_to`                       |
| OBTER   | `/api/auth/oauth/:provider/callback` | Código de autorização de utilização única e estado ligado ao navegador                                    |
| OBTER   | `/api/auth/profile/oauth`            | Estados de ligação privada, login de visualização, carimbo de data/hora de autorização e ações permitidas |
| APAGAR  | `/api/auth/profile/oauth/:provider`  | Desconectar; `204` ou `409` com `oauth_last_login_method`                                                 |
| OBTER   | `/api/settings/oauth-providers`      | Visualização do administrador: `providers` e `presets`, sem segredos                                      |
| COLOCAR | `/api/settings/oauth-providers`      | Binário protobuf `OAuthSettings`: `providers`, `replace_providers: true`; 128 KiB                         |

As operações de perfil requerem a sessão atual do browser. Um
callback do fornecedor devolve um marcador de resultado estável
em `oauth` e o seu ID em `provider` ; o SPA traduz e remove os
marcadores. As falhas nunca exibem respostas brutas do
fornecedor. As sessões identificam o método como
`oauth:<provider-id>` , opcionalmente seguido de `+totp` ou
`+passkey` .

## GitLab Maven autorização

Uma autorização GitLab.com da última hora pode verificar
automaticamente um domínio `io.gitlab.<namespace>` recém-criado.
RenoP aceita o próprio namespace e grupos de nível superior da
conta listados na reivindicação de proprietário do grupo GitLab.
A associação a grupos públicos, a propriedade de um subgrupo e
as identidades auto-hospedadas GitLab não autorizam um namespace
pai ou GitLab.com. Atualize a ligação para atualizar a prova de
propriedade. Cada identidade retém um máximo de 1.001
namespaces. A verificação da biografia/descrição pública
existente continua disponível.

## Segurança e funcionamento

Os callbacks OAuth utilizam um cookie HttpOnly de dez minutos,
estado de servidor de utilização única e PKCE. São retidos no
máximo 2.048 estados de autorização externa. As alterações na
configuração invalidam as chamadas de retorno e os registos
pendentes. OIDC verifica a assinatura, o emissor, o público, o
assunto, o nonce, os limites de tempo e o hash do token, quando
fornecido; algoritmos de assinatura suportados são o RS256 e o
​​ES256. As respostas do fornecedor estão limitadas a 1 MiB e os
pedidos têm tempos limites limitados. O proxy de saída
configurado aplica-se.

RenoP liga um assunto estável ao seu tipo de fornecedor,
cliente, endpoints e emissor verificado. A alteração desta
autoridade não transfere as ligações existentes. Os tokens de
acesso e de atualização utilizados para o login do browser são
encriptados para aquela sessão específica com o privado
`mfa_encryption_key` e são eliminados com a sessão. Nunca
aparecem em sessões públicas, respostas de API ou registos.
Mantenha essa chave durante as reinicializações. Os avatares de
registo protegidos retêm o seu token encriptado temporário
existente até à confirmação ou expiração.

A retirada da conta liberta todas as chamadas de terceiros
atomicamente. Outra conta ativa pode ligar a identidade
libertada, enquanto o nome de utilizador retirado permanece
reservado permanentemente, o e-mail permanece retido durante 14
dias e a retenção de atividades permanece durante 30 dias. As
contas descontinuadas não podem recriar as suas ligações através
de um retorno de chamada ou de uma atualização tardia.

As identidades do fornecedor e todos os emails de contacto
capturados devem estar disponíveis em conjunto antes que uma
nova chamada possa ser confirmada. Uma identidade libertada não
pode ignorar a propriedade de e-mail retida de outra conta.
Consulte
[aliases de e-mail de início de sessão](./email-verification.md)
para obter as regras de verificação, remoção e retenção.

## Logout e revogação do fornecedor

A revogação de logout está integrada para os tokens de aplicação
GitHub, Google, GitLab (incluindo a instância configurada),
Cloudflare e Stack Exchange. Para um cliente personalizado ou
Microsoft, defina `revocation_url` apenas se este serviço de
autorização publicar um terminal RFC 7009. Não é adivinhado
qualquer endpoint e a saída administrativa de todo o fornecedor
não é utilizada. Alguns fornecedores revogam toda a concessão
mesmo quando é fornecido um token. As sessões criadas antes da
retenção de tokens estar disponível devem entrar novamente para
obter uma concessão revogável.

Um `logout_url` opcional suporta um terminal de logout
POST/Bearer servidor a servidor explicitamente compatível; não é
um URL de fim de sessão do browser. As sessões locais são
revogadas antes dos pedidos do fornecedor e as falhas de logout
não ignoram as tentativas de revogação do token. `perms` é um
objeto JSON limitado e específico do fornecedor, não um
substituto para `scopes` ou uma garantia de que todos os
fornecedores o aceitam. `reuse_authorization` solicita o login
silencioso do OpenID Connect e permite um novo substituto
interativo; o prestador decide ainda se o consentimento é
necessário.

A descoberta do fornecedor público e o estado da ligação privada
utilizam o binário protobuf. A API de configurações unificadas
utiliza `OAuthSettings` ; as gravações requerem
`replace_providers: true` . Consulte
[API de autenticação](../api/authentication.md) para obter os
formatos de retorno de chamada assinados.
