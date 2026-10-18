---
title: API de autenticação
order: 2
category: Referência API
description: Sessões de browser, perfis, métodos de login, códigos de recuperação e revogação de sessão
---

# API de autenticação

A autenticação do browser utiliza o cookie HttpOnly
`renop_session` . Os segredos de sessão não são devolvidos pelas
APIs de perfil ou de lista de sessões e são rejeitados nos
cabeçalhos e URLs do pedido. Os endpoints de segurança privada
apenas aceitam uma sessão do browser, nunca uma palavra-passe ou
um token API.

A página de início de sessão do browser é `/account/login` . A
palavra-passe Passkey e o login de terceiros regressam ao nome
do caminho local no parâmetro de consulta opcional `return_to` ;
consultas e os fragmentos não são retidos. Os endereços
externos, os pontos finais de autenticação e os valores com mais
de 1.024 caracteres regressam a `/` . Uma sessão expirada abre o
login; uma negação de permissão autenticada regressa a casa sem
terminar a sessão.

[Verificação em dois passos](../security/two-step-verification.md)
abrange a configuração do autenticador, as chaves de acesso
secundárias, a resposta de início de sessão pendente e a
recuperação. Um Passkey secundário não conta como método de
início de sessão primário. A recuperação offline remove o
autenticador e desativa as chaves de acesso secundárias; a
recuperação da palavra-passe de e-mail preserva ambas as
definições.

## Password ou login por e-mail

- **Caminho**: `POST /api/auth/login`
- **Autenticação**: Não há.
- **Corpo**: protobuf `LoginRequest`; Os nomes dos campos JSON são apresentados abaixo. `name` aceita um nome de
  utilizador ou e-mail de login privado.

### Pedido

```json
{
  "name": "admin",
  "secret": "your_password"
}
```

### Resultado da sessão

Conjuntos de sucesso `renop_session` com `HttpOnly` ,
`SameSite=Lax` e `Secure` quando é detetado HTTPS. O corpo
protobuf `SessionDetails` contém permissões de conta e de rotas,
mas deixa `session_token` vazio.

## Passkey e GitHub iniciar sessão

- **Passkey início**: `POST /api/auth/fido/login/begin`
- **Passkey acabamento**: `POST /api/auth/fido/login/finish`
- **GitHub início**: `GET /api/auth/oauth/github/start` (`GET /api/auth/github/start`)
- **GitHub callback**: `GET /api/auth/github/callback`
- **GitHub disponibilidade**: `GET /api/auth/github/status`

O login GitHub aparece apenas depois de um administrador
configurar OAuth. RenoP solicita acesso de leitura do utilizador
e da organização, armazena os IDs de fornecedor imutáveis ​​e os
instantâneos principais atuais e retém a autorização do
fornecedor numa concessão de sessão encriptada para logout e
revogação. A concessão é autenticada em relação ao ID de sessão
pública e à configuração atual do fornecedor. As credenciais
OAuth nunca são devolvidas por perfis públicos ou listas de
sessões.

As identidades GitHub não vinculadas exigem agora
[registo de conta](../security/registration.md) e uma
palavra-passe. OAuth requests `read:user read:org user:email` ;
os retornos de chamada requerem o cookie do navegador que
iniciou a autorização.

Microsoft, Google, GitLab, Cloudflare, Stack Exchange e clientes
personalizados OAuth utilizam a
[API de login de terceiros](../security/oauth-login.md) .
Suportam a ligação de conta, a verificação obrigatória de e-mail
de registo, a importação opcional de perfis e a mesma política
de segundo fator.

## Conta atual e perfis públicos

- **Sessão atual**: `GET /api/auth/me`
- **Perfil privado**: `GET /api/auth/profile`
- **Atualizar nome de utilizador ou nickname**: `PUT /api/auth/profile`
- **Atualizar palavra-passe**: `PUT /api/auth/profile/password`
- **Sair**: `POST /api/auth/logout`
- **Perfil público**: `GET /api/users/:username/profile`
- **Associações ao pacote**: `GET /api/users/:username/memberships?format=cargo|docker|maven|npm`

Quando um segundo fator está ativado, a alteração de uma
palavra-passe requer um novo código TOTP configurado ou uma
asserção Passkey secundária; um código enviado para o e-mail
principal atual também estará disponível quando o e-mail estiver
ativado. `PUT /api/auth/profile/password` obtém o binário
`UpdatePasswordRequest` com `factor` (`totp`, `passkey` ,
`email` ) e a sua prova (`totp_code`, `challenge_id` mais
`passkey_credential` ou `email_code` ). Inicie uma prova Passkey
com `POST /api/auth/profile/password/passkey/begin` . A prova
está ligada à sessão atual do browser e ao estado da credencial,
consumida uma vez, e as outras sessões são revogadas após
sucesso.

As rotas de perfil visíveis utilizam nomes de utilizador. Os IDs
de utilizador imutáveis ​​permanecem internos. As associações ao
repositório `HIDDEN` são omitidas; as assinaturas privadas são
devolvidas apenas a um visualizador autorizado.

## Segurança da conta

As rotas de segurança da conta requerem a sessão atual do
browser e devolvem `Cache-Control: no-store` .

### Política de login por e-mail e password

- **Estado de leitura**: `GET /api/auth/profile/security`
- **Definir e-mail**: `PUT /api/auth/profile/email`;
  consulte [Verificação de e-mail de segurança](../security/email-verification.md) para
  confirmação na fila e verificação GitHub.
- **Ativar ou desativar o login com password**: `PUT /api/auth/profile/password-login`
- O início de sessão com palavra-passe só pode ser desativado enquanto uma conta principal Passkey ou de terceiros
  permanecer ligada. Habilitando
  requer um configurado
  palavra-passe.

### Recuperação de palavra-passe de e-mail

A página independente `/account/forgot-password` verifica o
email privado registado na conta. Quando o correio é desativado,
esta página e as APIs de pedido/confirmação retornam `404` ; as
páginas de início de sessão e de recuperação ocultam os seus
links de recuperação de e-mail. A recuperação offline em
`/account/recovery` continua disponível.

- **Disponibilidade**: `GET /api/auth/password-reset/status` retorna `{"enabled":true}` ou `{"enabled":false}`.
- **Enviar código**: `POST /api/auth/password-reset/request` aceita `{"email":"admin@example.com"}`. Retorna `202` com
  `{id,status,ticket}` após inserção na fila durável, antes do envio.
- **Entrega**: `GET /api/auth/mail/:id` aceita o ticket privado em `X-Renop-Mail-Ticket`. A página vota a cada 3
  segundos durante um máximo de 10 minutos, pára quando sai e exibe falha na entrega ou entrega incerta. A aceitação do
  prestador faz
  não comprove a entrega do destinatário. Mantenha os tickets fora dos URLs e do armazenamento do browser.
- **Reset**: `POST /api/auth/password-reset/confirm` aceita o JSON abaixo. Ambos os organismos POST exigem
  `Content-Type: application/json` e estão limitados a 4.096 bytes; as passwords devem conter 6 a 72 bytes UTF-8.

```json
{"email":"admin@example.com","code":"01234567","new_password":"new_secure_password"}
```

O código de oito dígitos expira ao fim de 10 minutos e permite
cinco tentativas erradas. Cada endereço tem um cooldown de
emissão de 60 segundos, para além do limite de envio de IP
configurado. Uma substituição na fila com êxito invalida o
código anterior; a inserção falhada preserva-o. A inserção de
fila, o armazenamento de código e a contabilização de taxas são
confirmados em conjunto. São retidos no máximo 2.048
comprovativos de e-mail; as provas expiradas são removidas antes
da inserção e por limpeza periódica.

Cada endereço válido permitido pela política de destinatário
recebe o mesmo e-mail de verificação de propriedade, incluindo
endereços não registados, pelo que a pesquisa de estado não
revela se existe uma conta. A reposição exige que a identidade
da conta, o e-mail, a palavra-passe e a revisão de segurança
capturadas na emissão permaneçam válidas. Um registo posterior
não poderá utilizar um código emitido anteriormente; a reforma
invalida os códigos existentes.

O sucesso consome o código, redefine a palavra-passe, permite o
login com palavra-passe e revoga as sessões do browser
atomicamente. Retorna `{status:"success",username}` , limpa o
cookie do browser e devolve a página para login; outras
credenciais permanecem vinculadas e as proibições permanecem em
vigor. `ACCOUNT_EMAIL_CODE_INVALID` cobre provas inválidas,
expiradas, esgotadas, consumidas ou obsoletas. Retorno de
limites de taxa `429` ; retorno de falhas de fila ou de serviço
`503` . Todas as respostas utilizam `Cache-Control: no-store` .

### Códigos de recuperação

A página de recuperação autónoma é `/account/recovery` ,
disponível em **Recuperar conta** na página de início de sessão.
Funciona sem entrega de e-mail. Após a recuperação, o browser
limpa a sessão anterior, regressa ao login com o nome de
utilizador preenchido e preserva um destino local válido
`return_to` . Os códigos e palavras-passe de recuperação são
apagados ao sair da página e nunca são armazenados no histórico
do browser.

- **Gerar**: `POST /api/auth/profile/recovery-codes`
- **Repor palavra-passe**: `POST /api/auth/recovery/password`
- A geração devolve doze códigos únicos uma vez. RenoP armazena os verificadores Argon2id, não texto simples. A
  recuperação requer quatro
  códigos distintos não utilizados, consome-os atomicamente, revoga as sessões existentes e reativa o login por
  palavra-passe.

```json
{
  "identifier": "admin@example.com",
  "codes": ["CODE-ONE", "CODE-TWO", "CODE-THREE", "CODE-FOUR"],
  "new_password": "new_secure_password"
}
```

A recuperação de código offline aceita o e-mail principal atual
ou um e-mail principal anterior no prazo de 14 dias após a
substituição, além de quatro códigos não utilizados. A
recuperação através de um primário anterior restaura-o, remove o
primário substituído e limpa a janela de recuperação. Os nomes
de utilizador e aliases comuns não conseguem identificar pedidos
de recuperação. Uma alteração normal do e-mail principal
bloqueia a substituição de códigos de recuperação, a
adição/remoção de chaves de acesso e a alteração de segundos
fatores durante 14 dias (`ACCOUNT_SECURITY_HOLD`). Os fatores
existentes ainda funcionam; pode ser gerado um conjunto inicial
de códigos de recuperação. As primárias anteriores não podem ser
removidas durante esta janela. A resposta de segurança privada
inclui `security_hold_until` e `previous_primary_emails`
(`email`, `expires_at` ).

## Gestão do método de login

- **Listar passwords**: `GET /api/auth/profile/fido`
- **Registar Passkey**: `POST /api/auth/profile/fido/register/begin` então
  `POST /api/auth/profile/fido/register/finish`
- **Apagar Passkey**: `DELETE /api/auth/profile/fido/:device_id`
- **Ler a identidade GitHub ligada**: `GET /api/auth/profile/github`
- **Desligar GitHub**: `DELETE /api/auth/profile/oauth/github` (`DELETE /api/auth/profile/github`)

O último método de início de sessão funcional não pode ser
removido ou desativado.

## Sessões do browser

- **Lista**: `GET /api/auth/profile/sessions`
- **Revogar um**: `DELETE /api/auth/profile/sessions/:session_id`
- **Revogar sessões alternadas**: `POST /api/auth/profile/sessions/revoke-others`

As listas de sessões expõem um ID público, método de início de
sessão, carimbos de data/hora, IP e agente de utilizador. Nunca
expõem o segredo do cookie.

## Encerramento permanente da conta

`GET /api/auth/profile/retirement` devolve o plano de fecho da
conta à ordem. Tanto esta rota como a
`DELETE /api/auth/profile/retirement` requerem uma sessão do
browser. As respostas GET e DELETE bloqueadas utilizam protobuf
`AccountRetirementPlan` ; DELETE aceita protobuf
`AccountRetirementRequest` (máximo 1 KiB). Campos
descodificados:

```json
{"confirmation":"alice"}
```

A confirmação deve corresponder ao nome de utilizador atual. Um
fecho bem-sucedido retorna `204 No Content` ; uma confirmação
incorreta devolve `400` com `ACCOUNT_RETIREMENT_CONFIRMATION` .
Os requisitos não resolvidos devolvem `409` com
`ACCOUNT_RETIREMENT_BLOCKED` e o plano atual. O plano inclui
`eligible` , `protected_role` , `super_team_owner_count` ,
`maven_domain_owner_count` , `package_owner_count` e
`pending_review_count` .

Os administradores de sistemas e os moderadores de repositórios
não podem encerrar as suas contas. A conta já não deve ter
nenhuma função T4 de equipa global, possuir um domínio Maven
ativo, possuir um pacote não obsoleto em L4 ou ter um pedido de
revisão pendente. Transfira a propriedade, feche domínios de
publicação ou descontinuar pacotes permanentemente antes de
tentar novamente.

O encerramento bloqueia permanentemente a conta e o nome de
utilizador, remove todas as associações à equipa, liberta todas
as ligações de login de terceiros e remove chaves de acesso,
sessões, tokens API, fotografia de perfil, códigos de
recuperação e mensagens. O login retorna `ACCOUNT_DELETED` . O
email privado permanece reservado durante 14 dias; a atividade
mantém-se durante 30 dias. As libertações de limpeza programadas
limitadas expiraram. Os pacotes publicados continuam disponíveis
para download.

Uma identidade de terceiros divulgada pode ser imediatamente
associada a outra conta ativa. Isto não liberta o nome de
utilizador retirado, não reduz a retenção de e-mail nem restaura
a propriedade dos recursos retirados.

Os administradores de sistemas podem ler os prazos com
`GET /api/tokens/:name/retention` , libertar os e-mails
antecipadamente com `DELETE /api/tokens/:name/retention/email` e
limpar as atividades antecipadamente com
`DELETE /api/tokens/:name/retention/audit` . Os campos de prazo
e de conclusão utilizam os milissegundos Unix: `deleted_at` ,
`email_release_at` , `email_released_at` , `audit_purge_at` e
`audit_purged_at` . O administrador `DELETE /api/tokens/:name`
segue os mesmos requisitos de fecho permanente.

[Documentos legais e opções de cookies](../configuration/legal.md)

[Verificação de segurança](../security/captcha.md)

## Ligações de perfis públicos

`PUT /api/auth/profile/links` aceita binário protobuf
`UserProfileLinks` (máximo 10 KiB) e devolve o mesmo esquema. O
exemplo JSON descodificado abaixo mostra o site, o Discord e
links personalizados, bem como `visibility.github` e
`visibility.gitlab` . Ambos os sinalizadores são padronizados
como falsos. Os URLs GitHub e `providers` são de leitura apenas:
os links provêm de identidades ligadas atuais e as ligações
GitLab devem corresponder à autoridade de serviço configurada.
As preferências de visibilidade são exclusivas do proprietário.
Os URLs da equipa global GitHub permanecem editáveis.

```json
{"website":"https://example.com","visibility":{"github":true,"gitlab":false}}
```

## Logout e revogação do fornecedor

`POST /api/auth/logout` remove a sessão do browser local antes
de contactar o fornecedor de login. Retorna `204` para sessões
sem autorização do fornecedor; caso contrário, devolve binário
protobuf `LogoutResponse` com `local_revoked` , `provider` e
`provider_status` (`revoked`, `failed` , `unavailable` ou
`unsupported` ). As falhas do fornecedor não restauram a sessão
local. `POST /api/auth/oauth/:provider/revoke` executa a mesma
operação após verificar se a sessão atual autenticada por cookie
pertence a esse fornecedor. Os tokens API não o podem invocar.

`POST /api/auth/oauth/:provider/backchannel-logout` aceita o
campo de formulário padrão `logout_token` . O JWT OIDC assinado
deve ter o emissor e o público configurados, `iat` , `exp` ,
`jti` e o evento de logout do canal traseiro. Deve identificar
`sub` , `sid` , ou ambos, e não deve conter `nonce` . Os eventos
com mais de dez minutos são rejeitados.

`POST /api/auth/oauth/:provider/revoked` aceita binário protobuf
`ProviderRevocationRequest` . Configure um `revocation_secret`
de escrita apenas de pelo menos 32 bytes e envie
`X-Renop-Signature-256: sha256=<hex HMAC-SHA256 of the exact request bytes>`
. A mensagem contém `event_id` , `subject` , `session_id` ,
milissegundo Unix `issued_at` e o `issuer` verificado para OIDC
clientes. Os clientes apenas OAuth deixam `issuer` vazio. Os
fornecedores com um formato de webhook diferente precisam de um
adaptador fiável; os seus corpos nativos não são aqui aceites.

Os callbacks devolvem `200` para eventos válidos e repetidos,
`400` para declarações inválidas ou obsoletas, `401` para um
HMAC inválido e `429` /`503` quando a admissão ou persistência
não está disponível. Apenas revogam sessões correspondentes mais
antigas dentro da autoridade configurada. As ligações de
identidade e os tokens API são retidos. Uma repetição ou prova
de MFA diferida não pode recriar sessões revogadas.

## Suspensões de conta

Os administradores podem suspender ou restaurar uma conta
diretamente a partir da sua página pública de utilizador.
`GET /api/tokens/:name/ban` lê proteção/estado ativo;
`PUT /api/tokens/:name/ban` aceita JSON `reason_code` ,
personalizado `reason` , milissegundo Unix opcional `expires_at`
e `ban_ip` ; `DELETE /api/tokens/:name/ban` restaura o acesso.
Os administradores e moderadores devem perder as funções
protegidas antes da suspensão. Os motivos predefinidos utilizam
os códigos abaixo e são traduzidos na IU. Um `reason_code` vazio
utiliza texto personalizado, que nunca é traduzido.

`harassment_abuse` , `spam_misleading` , `automation` ,
`alternate_accounts` , `security_rules` , `harmful_content` ,
`terms_violation` , `impersonation` , `copyright` .
