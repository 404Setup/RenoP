---
title: Permissões da API de e-mail
order: 7
category: Configuração
description: Autorização do fornecedor, contratos API verificados e requisitos de integração de e-mail
---

# Permissões da API de e-mail

Este guia abrange os oito fornecedores de API em
[Entrega de e-mail](mail.md) , mais SMTP OAuth. Os endpoints e
os nomes das permissões foram verificados em relação às
referências oficiais ligadas em 08/09/2026. RenoP faz pedidos
HTTP diretamente; instalar um SDK de fornecedor é desnecessário.

## Matriz de permissões

Conceda permissão de envio à identidade configurada. Adicione as
permissões de consulta para os recursos que utiliza. Um envio
bem-sucedido não estabelece a entrega. As permissões de leitura
para o estado da caixa de correio podem expor o conteúdo da
caixa de correio ao titular da credencial.

| Fornecedor             | Enviando                                     | Estado                                                             | Cota/saldo                                                                                   |
|------------------------|----------------------------------------------|--------------------------------------------------------------------|----------------------------------------------------------------------------------------------|
| Cloudflare             | Envio de e-mail no âmbito da conta: Editar   | Resposta inicial                                                   | Nenhuma pesquisa suportada em RenoP                                                          |
| Microsoft Graph        | `Mail.Send`                                  | `Mail.Read` para consultas de propriedades alargadas               | Nenhuma pesquisa suportada                                                                   |
| Amazon SES v2          | `ses:SendEmail`                              | `ses:GetMessageInsights`                                           | `ses:GetAccount`; sem pesquisa de saldo                                                      |
| SendGrid               | `mail.send`                                  | `messages.read` e complemento do histórico de atividades de e-mail | `user.credits.read`; sem consulta de saldo de caixa                                          |
| Gmail                  | `https://www.googleapis.com/auth/gmail.send` | `https://www.googleapis.com/auth/gmail.metadata`                   | Sem subsídio de envio ou consulta de saldo                                                   |
| Mala direta do Alibaba | `dm:SingleSendMail`                          | —                                                                  | `dm:DescAccountSummary`; opcional `bss:DescribeAcccount`                                     |
| TencentSES             | `ses:SendEmail`                              | `ses:GetSendEmailStatus`                                           | Opcional `finance:DescribeAccountBalance`; nenhuma pesquisa de permissões de envio suportada |
| Feishu / Lark          | `mail:user_mailbox.message:send`             | `mail:user_mailbox.message:readonly`                               | Nenhuma pesquisa suportada                                                                   |

As contas OAuth necessitam também de uma autorização inicial de
utilizador e, para a renovação automática, de um token de
atualização. RenoP atualiza as credenciais armazenadas; as
definições de e-mail não fornecem um retorno de chamada
interativo OAuth. Utilize o fluxo do código de autorização da
sua aplicação registada e o URI de redireccionamento registado
exato e guarde o token de atualização resultante de forma
privada.

## Cloudflare E-mail

Ative o envio de e-mail para a conta e integre o domínio do
remetente com os registos DNS necessários. Crie um token com **Envio de Email: Editar**, restrito a essa conta;
introduza-o
como `api_key` e introduza o proprietário `account_id` . As
permissões de encaminhamento de e-mail por si só não concedem o
envio de saída. Os privilégios de configuração de domínio/DNS
são separados da permissão de envio em tempo de execução.

RenoP chama `POST /accounts/{account_id}/email/sending/send` em
`https://api.cloudflare.com/client/v4` . Envia endereços
estruturados mais texto/HTML e lê `message_id` , `delivered` ,
`permanent_bounces` , `queued` e `suppressed_recipients` . Após
um envio bem-sucedido sem um resultado de entrega inicial, RenoP
regista `accepted` e interrompe a pesquisa de estado para
conectores sem uma pesquisa por mensagem suportada. Isto inclui
Cloudflare e a mala direta do Alibaba; a aceitação não prova a
entrega. Os registos `queued_provider` existentes são
apresentados como `accepted` e não são efetuadas novas
tentativas. Consulte
[permissões de configuração e token](https://developers.cloudflare.com/email-service/get-started/send-emails/)
e o
[esquema de envio](https://developers.cloudflare.com/api/resources/email_sending/methods/send/)
.

## Microsoft Graph

Registar uma aplicação Entra na nuvem da caixa de correio. As
contas pessoais do Outlook.com utilizam a autorização delegada;
As organizações Microsoft 365 podem utilizar permissões
delegadas ou de aplicação. Para acesso delegado, autorize
`Mail.Send Mail.Read offline_access` , guarde `client_id` , os
`client_secret` e `refresh_token` aplicáveis ​​e utilize
`mailbox: me` . O locatário `common` trabalha para um registo de
aplicação global compatível; as políticas da organização podem
exigir a aprovação do administrador.

Para acesso à aplicação, conceda a aplicação `Mail.Send` e
`Mail.Read` com o consentimento do administrador. Defina o ID do
locatário real, o ID do cliente, o segredo do cliente e o ID ou
endereço do utilizador de destino `mailbox` . RenoP solicita
`client_credentials` com o âmbito `/.default` do recurso gráfico
selecionado. Os tokens de aplicação não podem utilizar `/me` .
Restrinja o acesso à caixa de correio da aplicação através dos
controlos de acesso de aplicações suportados pelo Exchange.

| Nuvem                                    | Base API                                       | Autoridade simbólica                |
|------------------------------------------|------------------------------------------------|-------------------------------------|
| Global / Outlook.com / Microsoft 365 GCC | `https://graph.microsoft.com/v1.0`             | `https://login.microsoftonline.com` |
| Governo dos EUA L4/GCC High              | `https://graph.microsoft.us/v1.0`              | `https://login.microsoftonline.us`  |
| Governo dos EUA L5/DoD                   | `https://dod-graph.microsoft.us/v1.0`          | `https://login.microsoftonline.us`  |
| China/21 Vianet                          | `https://microsoftgraph.chinacloudapi.cn/v1.0` | `https://login.chinacloudapi.cn`    |

O envio utiliza `POST /me/sendMail` ou
`POST /users/{mailbox}/sendMail` , com o endereço `from`
configurado e uma cópia guardada dos Itens Enviados. As
consultas de estado filtram os itens enviados pela propriedade
de rastreio alargado de RenoP; `Mail.ReadBasic` não cobre estas
propriedades. Para o envio delegado a partir de outra caixa de
correio, obtenha `Mail.Send.Shared` , a permissão de leitura
partilhada apropriada e a autoridade Enviar como/Enviar em nome
do Exchange; aceder diretamente a essa caixa de correio também
requer acesso total. HTTP 202 significa aceite; encontrar a
mensagem guardada significa `sent` . Consulte
[sendMail](https://learn.microsoft.com/en-us/graph/api/user-sendmail)
,
[permissões de propriedade alargada](https://learn.microsoft.com/en-us/graph/api/singlevaluelegacyextendedproperty-get?view=graph-rest-1.0)
,
[envio partilhado](https://learn.microsoft.com/en-us/graph/outlook-send-mail-from-other-user)
e
[endpoints de cloud](https://learn.microsoft.com/en-us/graph/deployments)
.

## Amazon SES

Verifique a identidade do remetente na região selecionada e
obtenha acesso de produção ao enviar fora da sandbox do SES.
Configure uma chave de acesso e segredo do IAM; as credenciais
temporárias também exigem o token de sessão e a renovação do
administrador antes da expiração. As credenciais SES SMTP não
são credenciais da API SES.

Conceda `ses:SendEmail` nos recursos de identidade permitidos.
Conceda `ses:GetAccount` e `ses:GetMessageInsights` com o
recurso `*` , uma vez que estas pesquisas não suportam
restrições de recursos ao nível da identidade. Os insights de
mensagens requerem a funcionalidade Virtual Deliverability
Manager aplicável; as suas cobranças são separadas do envio
normal. RenoP subscreve pedidos utilizando AWS SigV4 com o
serviço `ses` e a região configurada.

`POST /v2/email/outbound-emails` returns `MessageId` ;
`GET /v2/email/account` fornece `SendingEnabled` e a quota
contínua de envio de 24 horas.
`GET /v2/email/insights/{message_id}/` fornece eventos de
destinatário. Os limites de envio rígido do SES permanecem
vinculativos no modo de envio forçado. Consulte
[Ações do IAM](https://docs.aws.amazon.com/service-authorization/latest/reference/list_sesv2.html)
,
[pesquisa de conta](https://docs.aws.amazon.com/ses/latest/APIReference-V2/API_GetAccount.html)
,
[insights de mensagens](https://docs.aws.amazon.com/ses/latest/APIReference-V2/API_GetMessageInsights.html)
e
[endpoints regionais](https://docs.aws.amazon.com/general/latest/gr/ses.html)
.

## Twilio SendGrid

Autentique o remetente/domínio e crie uma chave API restrita com
`mail.send` , `messages.read` e `user.credits.read` conforme
necessário. O acesso à API Email Activity requer o produto de
histórico adicional; uma chave ou plano apenas de envio é
insuficiente para a sondagem. O envio para a UE requer um plano
Pro ou superior elegível, um subutilizador da UE e um IP da UE;
utilize a chave desse subutilizador com a predefinição EU.

RenoP chama `POST /mail/send` , `GET /messages` e
`GET /user/credits` abaixo da base escolhida `/v3` . O
`X-Message-Id` do envio é um prefixo dos IDs de atividade do
destinatário; a correspondência de estado também verifica o
destinatário exato. A consulta utiliza valores entre aspas
duplas, por exemplo `msg_id LIKE "submission-id%"` . Os créditos
são subsídios de mensagens, não um saldo de conta retirável.
Consulte
[escopos de chave API](https://www.twilio.com/docs/sendgrid/api-reference/api-key-permissions)
,
[acesso à atividade](https://www.twilio.com/docs/sendgrid/api-reference/email-activity/filter-all-messages)
,
[sintaxe de consulta](https://www.twilio.com/docs/sendgrid/for-developers/sending-email/getting-started-email-activity-api)
,
[créditos](https://www.twilio.com/docs/sendgrid/api-reference/users-api/retrieve-your-credit-balance)
e
[regional enviando](https://www.twilio.com/docs/sendgrid/api-reference/mail-send/mail-send)
.

## Google Gmail

Ative a API Gmail no projeto Google Cloud do cliente OAuth e
configure o seu ecrã de consentimento. Autorize o utilizador da
caixa de correio com
`https://www.googleapis.com/auth/gmail.send` e
`https://www.googleapis.com/auth/gmail.metadata` . Pedido
`access_type=offline` ; obter o consentimento renovado se a
Google não emitir o token de atualização inicial. Uma aplicação
externa deixada em teste pode receber tokens de atualização que
expiram após sete dias; os requisitos de publicação e
verificação de âmbito restrito dependem da aplicação.

Guarde o ID do cliente, o segredo do cliente e o token de
atualização. RenoP troca em
`https://oauth2.googleapis.com/token` . O remetente configurado
deve ser a caixa de correio autenticada ou um alias de envio
autorizado. As chaves JSON da conta de serviço e a geração de
JWT de delegação em todo o domínio não são implementadas por
este conector de correio eletrónico.

`POST /users/me/messages/send` em
`https://gmail.googleapis.com/gmail/v1` aceita MIME base64url e
devolve um ID de mensagem. RenoP consulta
`GET /users/me/messages/{message_id}` com `format=minimal` e
verifica o rótulo `SENT` . Isto confirma `sent` , não a entrega.
Gmail As quotas de pedido de API são distintas dos limites de
envio de caixa de correio. Consulte
[escopos de envio](https://developers.google.com/workspace/gmail/api/reference/rest/v1/users.messages/send)
,
[acesso a metadados](https://developers.google.com/workspace/gmail/api/reference/rest/v1/users.messages/get)
e
[OAuth configuração](https://developers.google.com/identity/protocols/oauth2/web-server)
.

## Mala direta na nuvem do Alibaba

Ative o Direct Mail, verifique o domínio e configure o endereço
do remetente na região selecionada. Utilize uma chave/segredo de
acesso à RAM com `dm:SingleSendMail` , `dm:DescAccountSummary` ;
estas ações utilizam o recurso `*` . Para a calibração opcional
da balança, conceda **`bss:DescribeAcccount`**: os três
caracteres `c` consecutivos são a grafia oficial da permissão. O
nome da ação de cobrança mantém-se `QueryAccountBalance` ,
versão `2017-12-14` ; não é uma permissão `dm:` .

RenoP utiliza pedidos RPC POST assinados com versão Direct Mail
`2015-11-23` . `SingleSendMail` returns `EnvId` ;
`DescAccountSummary` expõe licenças gratuitas e estado da conta.
Após um envio bem-sucedido sem um resultado de entrega inicial,
RenoP regista `accepted` e interrompe a pesquisa de estado para
conectores sem uma pesquisa por mensagem suportada. Isto inclui
Cloudflare e a mala direta do Alibaba; a aceitação não prova a
entrega. Os registos `queued_provider` existentes são
apresentados como `accepted` e não são efetuadas novas
tentativas. Utilize um alias de remetente com um máximo de 15
caracteres. Escolha o endpoint de faturação da região comercial
da conta, independentemente da região remetente; combine a moeda
do preço com a moeda devolvida.

Consulte
[envio e limites](https://www.alibabacloud.com/help/en/direct-mail/api-dm-2015-11-23-singlesendmail)
,
[permissão de quota](https://www.alibabacloud.com/help/en/direct-mail/api-dm-2015-11-23-descaccountsummary)
,
[estatísticas](https://www.alibabacloud.com/help/en/direct-mail/api-dm-2015-11-23-senderstatisticsdetailbyparam)
,
[autorização de saldo](https://www.alibabacloud.com/help/en/user-center/developer-reference/api-bssopenapi-2017-12-14-queryaccountbalance)
e
[pontos finais](https://www.alibabacloud.com/help/en/direct-mail/api-dm-2015-11-23-endpoint)
.

## Nuvem Tencent SES

Verifique o domínio/endereço de envio e conceda as ações CAM
`ses:SendEmail` e `ses:GetSendEmailStatus` . Ambas as operações
utilizam a funcionalidade `*` na política CAM documentada. O
acesso opcional ao saldo da conta utiliza
`finance:DescribeAccountBalance` , embora o serviço API
subscrito seja `billing` . Introduza o SecretId como `api_key` ,
o SecretKey como `api_secret` e o Token temporário como
`session_token` quando aplicável.

As contas comuns devem utilizar um modelo de fornecedor
aprovado. Defina `tencent_template_id` como o seu ID positivo.
Crie um modelo HTML com as seguintes substituições de texto,
envie-o para aprovação do fornecedor e utilize o seu ID:

```html
<div style="padding:24px;background:#f3f5f8;font-family:Arial,sans-serif">
  <div style="max-width:600px;margin:auto;padding:24px;background:white;border:1px solid #dfe5ef;border-radius:20px">
    <p style="color:#3158c9;font-weight:bold">RenoP</p>
    <h1>{{subject}}</h1>
    <div style="white-space:pre-wrap;overflow-wrap:anywhere">{{text}}</div>
  </div>
</div>
```

RenoP fornece o assunto e a notificação completa em texto
simples, escapando aos caracteres HTML antes da substituição. As
variáveis ​​devem aparecer no conteúdo do texto, nunca em
atributos ou scripts. Todo o JSON `TemplateData` está limitado a
800 bytes UTF-8; notificações maiores falham antes do envio e
não são truncadas. A aprovação do fornecedor é necessária e não
é garantida por este exemplo. No modo de modelo, o HTML do
fornecedor aprovado controla o estilo. Um ID zero retém `Simple`
para contas históricas com aprovação explícita de conteúdo
personalizado; ela não activa essa permissão para uma conta
comum.

`SendEmail` e `GetSendEmailStatus` utilizam a versão
`2020-10-02` e a assinatura TC3 com serviço `ses` . O estado
corresponde ao ID da mensagem e ao destinatário; a aceitação,
entrega, rejeição e adiamento temporário do fornecedor
permanecem distintas. `DescribeAccountBalance` utiliza a versão
`2018-07-09` ; RenoP converte o saldo disponível de cêntimos
para milionésimos da moeda. Os endpoints da China e
internacionais utilizam os seus respetivos sistemas de contas e
moedas. Consulte
[SendEmail](https://intl.cloud.tencent.com/document/product/1084/39408)
,
[campos de modelo e estado](https://intl.cloud.tencent.com/document/product/1084/39418)
,
[ações SES CAM](https://intl.cloud.tencent.com/document/product/598/57150)
,
[permissões de faturação](https://cloud.tencent.com/document/product/555/61542)
e [saldo API](https://cloud.tencent.com/document/api/555/20253)
.

## Feishu e Lark Correio

Crie e publique uma aplicação personalizada para uma organização
com uma caixa de correio Mail ativa. Conceda
`mail:user_mailbox.message:send` ,
`mail:user_mailbox.message:readonly` e `offline_access` .
Disponibilize a aplicação ao utilizador remetente, ative a
atualização do token se as definições de segurança da aplicação
exporem essa opção e obtenha o consentimento do utilizador.
Utilize um token de acesso/atualização de **utilizador**; um
token de locatário não autoriza as operações de envio e de
estado de entrega aqui utilizadas.

Configure o ID da aplicação, o segredo da aplicação, o token de
atualização e o endereço da caixa de correio ou `me` . Feishu e
Lark têm registos de aplicações, credenciais e bases de API
separadas: `https://open.feishu.cn/open-apis` e
`https://open.larksuite.com/open-apis` . RenoP é atualmente
atualizado através da interface `POST /authen/v2/oauth/token`
compatível e persiste cada token de atualização rodado antes do
envio.

`POST /mail/v1/user_mailboxes/{mailbox}/messages/send` aceita
MIME base64url preenchido e retorna `data.message_id` .
`GET /mail/v1/user_mailboxes/{mailbox}/messages/{message_id}/send_status`
devolve os dados do destinatário: 4 significa entregue; 3 e 6
significam falha; 0, 1, 2 e 5 continuam a pesquisa. Apenas os
resultados da entrega do destinatário estabelecem o estado de
entrega. Consulte
[envio](https://open.feishu.cn/document/server-docs/mail-v1/user_mailbox-message/send)
,
[estado de entrega](https://open.feishu.cn/document/uAjLw4CM/ukTMukTMukTM/reference/mail-v1/user_mailbox-message/send_status)
,
[Lark estado de entrega](https://open.larksuite.com/document/uAjLw4CM/ukTMukTMukTM/reference/mail-v1/user_mailbox-message/send_status)
e
[token renovação](https://open.feishu.cn/document/authentication-management/access-token/refresh-user-access-token)
.

## SMTP OAuth

Para Gmail SMTP, consentimento para `https://mail.google.com/` ;
o âmbito de envio apenas da API Gmail é insuficiente para SMTP.
Para Outlook.com/Microsoft 365 SMTP, concorde com
`https://outlook.office.com/SMTP.Send` mais `offline_access` .
SMTP O AUTH também deve ser activado onde a política de
organização/caixa de correio do Microsoft 365 o exigir. Defina o
nome de utilizador SMTP como o endereço da caixa de correio e
configure o cliente correspondente e atualize as credenciais.

A atualização automática SMTP de RenoP utiliza credenciais
delegadas. Não adquire SMTP tokens de aplicação utilizando
`SMTP.SendAsApp` . Um token de acesso gerido externamente pode
ser configurado, mas a sua renovação continua a ser da
responsabilidade do administrador. Consulte
[Google SASL OAuth](https://developers.google.com/workspace/gmail/imap/xoauth2-protocol)
e
[Microsoft SMTP OAuth](https://learn.microsoft.com/en-us/exchange/client-developer/legacy-protocols/how-to-authenticate-an-imap-pop-smtp-application-by-using-oauth)
.

## Verificação e operações

Guarde a conta, envie uma mensagem de teste da interface do
administrador e inspecione o estado final do trabalho e o
resultado da calibração. Verifique a receção numa caixa de
correio que você controla. Uma resposta de enfileiramento 202
testa apenas a aceitação da fila. A permissão de estado em falta
pode produzir `unknown` após um envio aceite; não reenvie apenas
porque a consulta de estado falhou. Verifique o código do
fornecedor nos registos globais e conceda apenas a capacidade em
falta.

A análise de documentos oficiais e os testes de contrato HTTP
local não provam que as suas credenciais, assinatura, domínio do
remetente ou conta regional funcionam. Esta análise não utilizou
credenciais de fornecedor ativas. As verificações de envio,
quota, saldo e entrega do fornecedor real devem ser concluídas
com as próprias contas da implementação. Os limites
desconhecidos utilizam o comportamento descrito em
[Entrega de email](mail.md) ; os limites conhecidos são mantidos
quando a calibração falha.
