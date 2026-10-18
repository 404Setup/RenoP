---
title: Entrega de e-mail
order: 6
category: Configuração
description: Fornecedores de e-mail, entrega durável, quotas, faturação, modelos e APIs de administrador
---

# Entrega de e-mail

Configure o e-mail em **Definições → Serviço**. Adicione uma
conta de envio, escolha uma predefinição de fornecedor,
introduza as suas credenciais e guarde. Ative o e-mail após
definir o URL HTTPS público. As alterações aplicam-se às
operações de fila subsequentes sem reiniciar RenoP.

## Configuração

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

Uma conta ativada trata de cada cena. Com várias contas
ativadas, as atribuições de cena explícitas têm prioridade sobre
o único fallback `*` . Duas contas ativadas não podem
reivindicar a mesma cena. Uma cena não atribuída não tem
remetente; RenoP não escolhe outra conta silenciosamente. Cada
conta tem um `id` estável; editar o seu nome de utilizador
preserva os contadores. A remoção de uma conta cancela as suas
mensagens não enviadas na próxima vez que o trabalhador as
processar. Desativar o e-mail ou uma conta pausa o envio. As
mensagens existentes mantêm os seus prazos de validade.

`delay` aceita segundos, minutos ou horas; zero remove o atraso
enquanto preserva a entrega em série. `manual_rate` partilha a
permissão configurada entre cenas por IP, IPv6/64, conta
imutável e destinatário, incluindo e-mails de teste. O seu
intervalo aceita minutos, horas ou dias. As chaves do
destinatário são hashes codificados; os débitos de permissão são
confirmados atomicamente com a mensagem na fila e revertidos em
caso de falha. `account_rate` inclui tentativas manuais e
automáticas por conta de envio; o seu intervalo também aceita
segundos. Os limites de taxa e os seus valores de intervalo
devem ser positivos. Os padrões são um pedido manual a cada dois
minutos e 50 tentativas por conta por minuto.

`list_mode` é `blacklist` ou `whitelist` . A política é
verificada antes da fila e imediatamente antes do envio. Os
domínios internacionalizados utilizam a mesma correspondência
para as grafias Unicode e Punycode; um ponto de domínio final é
ignorado.

| Regra                    | Partidas                                                          |
|--------------------------|-------------------------------------------------------------------|
| `person@example.com`     | Aquela caixa de correio completa                                  |
| `@example.com`           | Este domínio exato do fornecedor, sem subdomínios                 |
| `.com` ou `.example.com` | O sufixo DNS completo, incluindo o seu domínio base e subdomínios |

Defina `use_disposable_blacklist: true` para complementar as
regras da lista negra com a lista de e-mail temporária
integrada. Está desativado por defeito e ignorado no modo de
lista de permissões. O snapshot incluído combina 75.627 domínios
de
[domínios de e-mail descartáveis/descartáveis](https://github.com/disposable/disposable-email-domains)
e
[domínios de e-mail descartáveis/domínios de e-mail descartáveis](https://github.com/disposable-email-domains/disposable-email-domains)
, sem restrições de país ou proprietário. Os domínios listados e
os seus subdomínios são bloqueados; os inquéritos não entram em
contacto com um serviço externo.

A lista é um instantâneo da versão, não um diretório completo de
cada fornecedor recém-criado. As regras personalizadas podem
complementá-lo. As compilações geram automaticamente o
`internal/mail/data/` ignorado a partir de revisões e checksums
fixados em `scripts/update-disposable-domains.ps1` ; os dados
locais verificados são reutilizados offline. As licenças de
origem estão no diretório `licenses/` gerado.

## Fornecedores e endpoints

| Fornecedor                      | Predefinições e credenciais                                                                                   | Capacidades remotas                                                        |
|---------------------------------|---------------------------------------------------------------------------------------------------------------|----------------------------------------------------------------------------|
| SMTP                            | Simples SMTP, SSL/TLS implícito ou obrigatório STARTTLS; nome de utilizador/palavra-passe ou compatível OAuth | Estimativas locais; SMTP resposta de aceitação                             |
| Cloudflare E-mail               | ID da conta e token da API; ponto final REST global                                                           | Resultado inicial entregue, rejeitado ou em fila                           |
| Microsoft Graph                 | Outlook.com e Microsoft 365/Entra; endpoints globais, L4/L5 do governo dos EUA e China                        | Estado da pasta enviada                                                    |
| Amazon SES                      | Endpoints regionais IPv4, pilha dupla e FIPS disponíveis; chave de acesso, segredo, token de sessão opcional  | Envio de quotas e insights de mensagens                                    |
| Twilio SendGrid                 | Pontos finais globais e da UE; Chave API                                                                      | Créditos e estado da atividade de e-mail                                   |
| Google Gmail                    | Gmail e Espaço de Trabalho; credenciais delegadas OAuth                                                       | Estado do rótulo enviado                                                   |
| Mala direta em nuvem do Alibaba | Hangzhou, Singapura, Virgínia, Frankfurt; endpoints públicos e VPC; chave de acesso e segredo                 | Cota gratuita, saldo da conta, estatísticas de entrega não correlacionadas |
| Cloud Tencent SES               | Endpoints de API/faturação na China e internacionais; chave de acesso e segredo                               | Saldo da conta e estado de entrega do destinatário                         |
| Feishu / Lark Correio           | Extremidades Feishu e Lark; credenciais de utilizador delegado OAuth                                          | Estado de entrega do destinatário                                          |

O
[catálogo de endpoints SES](https://docs.aws.amazon.com/general/latest/gr/ses.html)
e o
[catálogo de endpoints de direct mail](https://www.alibabacloud.com/help/en/direct-mail/api-dm-2015-11-23-endpoint)
definem a disponibilidade regional. Os endpoints VPC de
correspondência em série requerem conectividade na região
correspondente. Os endpoints de Sydney desativados estão
eliminados. As predefinições SMTP incluem Gmail, Outlook.com,
Microsoft 365, QQ, NetEase 163/126, Cloudflare, SendGrid, SES,
Direct Mail, Tencent e Feishu. Os campos de endpoint e de preços
permanecem editáveis. Alterar uma predefinição carrega o seu
ponto final e padrões de preço; mudar de fornecedor não
reutiliza as credenciais armazenadas de outro fornecedor.

A cota manual e os limites excedentes permanecem configurados.
Uma alteração de moeda predefinida limpa o saldo manual em vez
de reinterpretar as suas unidades.

## Credenciais e permissões

Consulte [Permissões da API de e-mail](mail-api-permissions.md)
para obter os escopos exatos, as ações IAM/CAM/RAM, a
configuração de tokens, os pré-requisitos do fornecedor e os
contratos de pedido verificados. As contas API Tencent requerem
normalmente um modelo aprovado configurado com
`tencent_template_id` ; o conteúdo personalizado `Simple` é um
recurso legado restrito.

SMTP `smtp_security` é `plain` , `tls` ou `starttls` ;
`smtp_port` o predefinido é 465 para TLS implícito e 587 caso
contrário. O TLS valida o certificado e o nome do servidor.
STARTTLS é obrigatório quando selecionado. Simples SMTP deve ser
explicitamente selecionado. Utilize uma palavra-passe de
aplicação quando exigido pelo fornecedor de caixa de correio.
OAuth SMTP suporta Gmail e credenciais de atualização da
Microsoft; as definições apenas de token de acesso exigem a
renovação do token pelo administrador.

As contas delegadas do gráfico utilizam `client_id` , opcional
`client_secret` e `refresh_token` ; contas pessoais podem usar
inquilino `common` . O acesso à aplicação utiliza um ID de
locatário e credenciais de cliente do Entra. Defina `mailbox`
como ID de utilizador ou endereço de e-mail para acesso à
aplicação; o acesso delegado pode utilizar `me` . Conceda
`Mail.Send` para envio e a permissão necessária `Mail.Read` para
consultas de pastas enviadas; as permissões da aplicação
requerem consentimento do administrador. Consulte
[Gráfico sendMail](https://learn.microsoft.com/en-us/graph/api/user-sendmail)
e
[implementações na nuvem nacional](https://learn.microsoft.com/en-us/graph/deployments)
.

Gmail requer o envio delegado e o acesso aos metadados das
mensagens. Feishu/Lark requer um token de acesso do utilizador,
com permissões de envio e leitura de mensagens. RenoP atualiza
os tokens OAuth suportados em série e persiste os tokens de
atualização rotacionados antes do envio. Os campos específicos
da API incluem `api_key` , `api_secret` , opcional
`session_token` , `account_id` , `region` , `endpoint` e
opcional `billing_endpoint` . O remetente configurado deve ser
autorizado pelo fornecedor. Os IDs de conta e os IDs de caixa de
correio não são intercambiáveis ​​com as chaves API.

## Cotas e faturação

`quota.limit` é a permissão de envio local: negativo significa
ilimitado, zero ou omitido significa descoberta automática e um
valor positivo seleciona uma permissão manual. Se não estiver
disponível nenhuma quota remota, o modo automático será iniciado
sem limite de quota. A calibração falhada mantém os limites
previamente conhecidos em vez de conceder novos créditos. Os
períodos de quota manual são horas do calendário UTC, dias,
semanas a partir de segunda-feira ou meses. A utilização é
mantida de forma independente durante todos os quatro períodos.

Ative o `force_send` para utilizar o subsídio excedente após o
esgotamento da quota regular. `overage.limit` é negativo para o
excedente ilimitado e zero para o proibir; seu período também
aceita `hour` , `day` , `week` ou `month` . Limites rígidos do
fornecedor ainda se aplicam. Os limites de envio do SES são
limites técnicos e não podem ser contornados através do
pagamento de um excedente. Quando as APIs de quota não estiverem
disponíveis, introduza manualmente a franquia incluída no plano
adquirido.

`pricing.tiers` contém limites cumulativos ascendentes `up_to` .
Apenas o limite final pode ser zero, o que significa volume
ilimitado. Cada nível cobra `amount_micros` por mensagens
`batch_size` . Utilize um tamanho de lote de um para os preços
de mensagens individuais. `rounding: proportional` rateia o
preço do lote; `batch` cobra um lote completo quando a sua
primeira mensagem é utilizada. Os preços e os saldos utilizam
milionésimos de três letras `currency` : 1000000 significa uma
unidade monetária. A interface apresenta os valores em moeda
comum.

As predefinições têm a data de 08/09/2026:
[Cloudflare](https://developers.cloudflare.com/email-service/platform/pricing/)
utiliza 0,35 dólares por 1.000 mensagens excedentes;
[SES](https://aws.amazon.com/ses/pricing/) utiliza 0,10 dólares
por 1.000 mensagens enviadas.
[SendGridplanos publicados](https://sendgrid.com/content/dam/sendgrid/global/en/other/sendgrid-pricing/twi121--sendgrid-pricing-pdf-st1.pdf)
fornecem padrões de excesso de utilização editáveis ​​do
Essentials 50K e Pro 100K; O envio para a UE requer um plano
elegível.
[Mala Direta](https://www.alibabacloud.com/help/en/direct-mail/billing-methods)
utiliza 0,29 dólares por 1.000;
[Tencent China](https://cloud.tencent.com/document/product/1288/47930)
utiliza CNY 0,0019 por mensagem e
[Tencent internacional](https://www-sg.tencentcloud.com/document/product/1084/39335)
utiliza 0,00028 USD por mensagem. As predefinições Graph, Gmail
e Feishu/Lark têm zero estimativas de excesso marginal; os
limites do seu plano continuam aplicáveis. Estas estimativas
excluem assinaturas, impostos, dados de anexos e serviços
opcionais de fornecedores. Combine o modelo editável com o seu
contrato real.

Um `balance_micros` vazio significa desconhecido. Um saldo
conhecido igual ou inferior a zero pausa o envio, assim como o
saldo insuficiente para a próxima cobrança excedente estimada.
Opcional `fetch_balance` calibra os saldos dos fornecedores
suportados na moeda configurada. Um saldo indisponível não cria
um saldo zero. A quota e o custo excedente são reservados antes
do envio. Credenciais inválidas, configuração de remetente
inválida e ligações que falham antes do envio não consomem
quota. Outras tentativas de envio consomem quota, incluindo
rejeição de destinatários e envios indeterminados. As falhas não
cobráveis ​​conhecidas são reembolsadas uma vez; os limites da
taxa de tentativas ainda os contam. As verificações de entrega
posteriores não voltam a adicionar créditos remotos após uma
calibração mais recente já ter incluído o ajuste do fornecedor.

`calibration` normaliza cinco minutos e aceita minutos, horas ou
dias. Vazio, zero ou negativo desativa os pedidos remotos de
quota/saldo. RenoP deduz localmente entre calibrações. A
ativação da calibração remota realiza uma pesquisa inicial antes
do primeiro envio da conta. Nenhuma API de quota ou saldo
público compatível foi inventada para fornecedores que não
expõem nenhum dos dois.

## Fila e estado de entrega

Envio, atualização OAuth, calibração remota e pesquisas de
entrega partilham um trabalhador em série. O atraso predefinido
é de cinco segundos entre tentativas de envio concluídas. A fila
e os seus contadores de conta sobrevivem a um reinício. Uma
concessão de base de dados impede que os trabalhadores
concorrentes enviem dados simultaneamente. Uma submissão
interrompida antes de o seu resultado final ser persistido passa
a ser `unknown` ; nunca é reenviado automaticamente.

`accepted` significa que o fornecedor aceitou o pedido. `sent`
significa que uma verificação da pasta enviada ou do estado da
mensagem foi bem-sucedida. `delivered` requer um resultado de
entrega explícito. Os resultados em fila, em pausa, em
verificação, com falha, expirados, cancelados e desconhecidos
permanecem distintos. A pesquisa de estado SES e SendGrid requer
o recurso e as permissões do fornecedor correspondente. Gráfico
e estado enviado Gmail não comprovam a entrega do destinatário.
Feishu/Lark utiliza a API específica do destinatário
`send_status` para distinguir a entrega, a rejeição e o
processamento pendente. A resposta de estatísticas públicas do
Direct Mail não tem IDs de mensagens; RenoP não pesquisa
mensagens individuais e mantém os envios aceites como `accepted`
em vez de atribuir o resultado de outra mensagem. Cloudflare
devolve o seu resultado inicial diretamente; não é assumido
nenhum endpoint de pesquisa por mensagem não suportado.

As pesquisas são executadas após o envio com espera limitada. A
falha ou expiração repetida da pesquisa produz um resultado
desconhecido e uma entrada de registo global. Os códigos de
falha do fornecedor são retidos nos registos do administrador. O
estado do trabalho público omite os destinatários, o conteúdo
das mensagens, as credenciais e os diagnósticos brutos.

## Modelos e notificações

`template_style` seleciona `card` , `compact` ou `notice` . Os
modelos utilizam superfícies neutras do serviço, cartões
arredondados, botões de comprimidos e paleta claro/escuro. O
Mail segue o idioma da conta guardada do destinatário; novos
registos e destinatários sem preferência utilizam a página
inicial `Accept-Language` , voltando a `en-US` . Os 10 idiomas
do frontend são suportados. O idioma é capturado quando uma
mensagem é colocada na fila. A antiga configuração global
`locale` é ignorada e já não é mostrada nas definições. Todos os
estilos incluem texto simples correspondente, substituições com
escape e ligações de ação HTTPS restritas à instância
configurada.

```text
registration_verify, registration_success, password_reset, password_changed,
email_verify, email_changed, account_banned, account_unbanned,
collaboration_invitation, super_team_invitation, unusual_login,
security_changed, account_retired, test
```

Alterações de palavra-passe e Passkey, atualizações de
permissões, banimentos/cancelamentos de banimentos,
substituições de quotas de utilizadores, eventos de revisão,
convites e notificações de caixa de entrada utilizam eventos
duráveis. As notificações são desduplicadas e não reproduzem o
histórico de auditoria antigo quando o email é ativado pela
primeira vez. As notificações de início de sessão de nova rede
comparam a rede IPv4 /24 ou IPv6 /56 do início de sessão
anterior; este é um sinal de mudança de rede, não de localização
geográfica. As mensagens dependentes da conta verificam
novamente a conta ativa e o e-mail de segurança atual antes de
enviar. A descontinuação remove as mensagens colocadas em fila
dessa conta.

## API de administração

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

Os pontos finais das definições exigem autoridade de
administrador. O JSON substitui a configuração de email; o corpo
do pedido está limitado a 1 MiB. O GET e o PUT bem-sucedido
omitem os valores das credenciais e devolvem
`secrets_configured` , mapeando os IDs de conta para os nomes
dos campos de credenciais configurados. Para o mesmo fornecedor,
as cadeias de credenciais vazias preservam os valores
armazenados. Utilize `clear_secrets: {"primary":["password"]}`
para limpar explicitamente uma credencial armazenada. Os sete
campos de gravação apenas são `password` , `api_key` ,
`api_secret` , `session_token` , `client_secret` ,
`access_token` e `refresh_token` . A chave de encriptação
durável nunca é aceite ou devolvida através desta API.

O endpoint de teste utiliza as definições guardadas e aceita o
seguinte JSON:

```json
{"account_id": "primary", "to": "receiver@example.com"}
```

Um enfileiramento bem-sucedido devolve HTTP 202, que não
estabelece a entrega:

```json
{"id": "opaque-job-id", "status": "queued", "ticket": "private-status-capability"}
```

Pesquise o endpoint de estado de autenticação com o cabeçalho
`X-Renop-Mail-Ticket` devolvido ou utilize a sessão autenticada
da conta proprietária. Mantenha o ticket privado e fora dos
URLs. Os bilhetes de propriedade ou inválidos retornam 404;
armazenamento indisponível retorna 503. O estado da conta inclui
a utilização do período, contagens de tentativas, estimativas de
quota, saldo, custo excedente estimado e o resultado de
calibração mais recente. Os trabalhos suportam `limit` 1–50 e
`offset` 0–10000, com um filtro exato opcional `status` . As
visualizações do modelo devolvem assunto, HTML e texto.

Para SMTP, as credenciais armazenadas são preservadas apenas
enquanto o host e o nome de utilizador permanecerem inalterados.

## Armazenamento e Limites

São aceites um máximo de 64 contas, 1.000 entradas na lista de
destinatários e 20 níveis de preços por conta. Os intervalos são
limitados a um ano; quotas e volumes de níveis estão limitados a
mil milhões de mensagens. O texto renderizado mais HTML e cada
resposta do fornecedor estão limitados a 128 KiB; cada trabalho
tem um destinatário e dura no máximo 24 horas. A fila permite
2.048 trabalhos ativos e um máximo de 12.048 registos no total.
A manutenção reduz o histórico completo para 8.000 linhas e
remove os registos com mais de sete dias. Os contadores de IP
não utilizados expiram e o estado da conta de envio removida é
limpo após 24 horas.

As cargas úteis da fila e as credenciais rotativas são
encriptadas com o `mail.encryption_key` persistente armazenado
na base de dados de definições privada `renop-settings.db` .
Faça backup dessa chave juntamente com a base de dados. Perdê-lo
ou substituí-lo impede a desencriptação de mensagens pendentes e
do estado da conta. Os trabalhos finalizados pelo trabalhador
descartam o conteúdo HTML/texto. Os envios interrompidos retêm a
sua carga encriptada até à limpeza do histórico. Os registos e
as APIs de estado não expõem o corpo das mensagens nem os
endereços dos destinatários.

Após um envio bem-sucedido sem um resultado de entrega inicial,
RenoP regista `accepted` e interrompe a pesquisa de estado para
conectores sem uma pesquisa por mensagem suportada. Isto inclui
Cloudflare e a mala direta do Alibaba; a aceitação não prova a
entrega. Os registos `queued_provider` existentes são
apresentados como `accepted` e não são efetuadas novas
tentativas.
