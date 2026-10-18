---
title: Maven API de registo
order: 4
category: Referência API
description: Domínios de publicação verificados, equipas de domínio, catálogos de artefactos e acesso de cliente Maven
---

# Maven API de registo

Os repositórios RenoP Maven utilizam namespaces de domínio
inverso verificados. Um editor reserva um domínio uma vez no
menu da conta ligada antes de fazer o upload de um artefacto
para qualquer repositório Maven. Os caminhos padrão Maven 2, os
metadados, as assinaturas desanexadas e os add-ons de checksum
permanecem compatíveis com os clientes Maven e Gradle.

Os carregamentos validam o conteúdo ZIP para `.jar` , `.war` ,
`.ear` , `.aar` e `.zip` , incluindo cada checksum de membro e o
limite de ficheiro final. Os carregamentos TAR consomem o fluxo
simples, gzip, bzip2 ou XZ completo, incluindo a terminação de
ficheiros e a integridade da compressão. Os ficheiros
armazenados e o conteúdo total do ficheiro descodificado estão
limitados a 512 MiB; os ficheiros permitem no máximo entradas
`100000`. Os índices ZIP são verificados antes da alocação em
64 MiB, incluindo ZIP64 e ficheiros prefixados. Os diretórios
vazios comprimidos Java JAR válidos permanecem suportados e o
seu conteúdo comprimido é verificado. Os metadados do módulo
POM/XML e JSON/Gradle devem ser analisados ​​​​completamente
dentro de 16 MiB; O XML está limitado a 256 níveis de
aninhamento e tokens `1000000` , sem resolução de entidades
externas. O conteúdo malformado é rejeitado antes das quotas de
publicação, fila de assinaturas ou revisão. Estas verificações
não reescrevem bytes assinados; os companheiros de assinatura e
de checksum mantêm o seu tratamento separado.

## Verificação de domínio

Crie um domínio com `POST /api/maven/domains` . RenoP devolve um
código de verificação de alta entropia e um alvo de prova fixo:

- Os namespaces DNS utilizam um registo TXT na raiz registada. RenoP lê cada valor TXT e aceita uma correspondência
  exata.
  Os namespaces - `io.github.<account>` utilizam a biografia de um utilizador público GitHub ou a descrição de um
  utilizador público GitHub
  organização.
  Os namespaces - `io.gitlab.<account>` utilizam a biografia de um utilizador público GitLab ou a descrição de um grupo
  público GitLab.

Inicie uma verificação externa com
`POST /api/maven/domains/:domain/verify` . As verificações estão
limitadas a uma tentativa a cada cinco segundos para cada
domínio. Um administrador de sistema pode utilizar
`/verify/force` ; esse desvio é registado no registo de
auditoria.

Um domínio verificado e a sua equipa são globais para a
instância RenoP. O mesmo domínio pode publicar em todos os
repositórios Maven sem outra verificação, reserva de domínio ou
ciclo de convite.

Uma ligação GitLab.com recente também pode verificar um novo
namespace automaticamente: a conta deve possuir o namespace
pessoal ou um grupo de nível superior e a sua prova deve ter
menos de uma hora. A associação pública, a propriedade de
subgrupos e as instâncias auto-hospedadas são insuficientes.
Consulte [Login de terceiros](../security/oauth-login.md) .

## Permissões de domínio

As equipas Maven são anexadas globalmente a domínios, em vez de
repositórios ou artefactos individuais:

- L0: ler conteúdo público
- L1: publicar artefactos
- L2: gerir versões e descrições
- L3: convidar e gerir membros da equipa
- L4: possuir e transferir o domínio

A API membro aceita entre um e vinte nomes de utilizador num
pedido. As adições de não administradores criam convites para o
centro de mensagens. Exatamente um proprietário L4 é retido
durante as transferências; um proprietário não pode sair antes
de transferir a propriedade.

## Catálogo de artefactos

Utilize `GET /api/maven/repositories/:repo/domains` para listar
os domínios que contêm artefactos num repositório e
`GET /api/maven/repositories/:repo/packages` para paginar ou
pesquisar o seu catálogo.
`GET /api/maven/repositories/:repo/package?group=...&artifact=...`
devolve detalhes e versões do artefacto. Os membros L2 podem
atualizar as descrições e eliminar versões completas através dos
endpoints JSON correspondentes.

A resposta detalhada resume os ficheiros primários indexados, os
tamanhos, os tempos de modificação, as somas de verificação
disponíveis e a cobertura de assinaturas separada. Retorna no
máximo 64 ficheiros primários por versão. Quando o POM indexado
mais recente não é superior a 2 MiB, RenoP também transmite e
analisa os seus metadados de projeto, organização, licença,
programador, controlo de origem, rastreador de problemas, pai e
dependência direta. As dependências diretas estão limitadas a
128 entradas; Os ficheiros de soma de verificação e de
assinatura complementares não são contabilizados como ficheiros
primários.

Um membro ou administrador do domínio L2-L4 pode manter um
README Markdown separado ao nível do pacote através do endpoint
de atualização do artefacto. O README está limitado a 512 KiB,
devolvido apenas pelo endpoint detalhado e renderizado através
do elemento partilhado e da lista de permissões de URL. O POM
curto ou descrição do catálogo permanece um campo distinto.

Os repositórios legados Maven são indexados no catálogo de
domínios durante a atualização. Os domínios importados são
verificados, mas não recebem membros automáticos da equipa; um
administrador deve atribuir o acesso explicitamente antes de uma
nova publicação. Os espelhos Maven configurados continuam a
resolver artefactos em falta.

## Layouts e repositórios de ficheiros

Os repositórios Maven estão normalizados para a UI do catálogo
de domínios. Um administrador pode alternar um repositório Maven
para o layout de árvore de ficheiros clássico e voltar mais
tarde. O layout clássico altera apenas a apresentação: os
caminhos arbitrários são rejeitados e a publicação ainda requer
um domínio verificado e um artefacto ou caminho de metadados
Maven válido.

O formato de repositório separado `files` destina-se a conteúdos
não estruturados. Suporta upload direto, substituição,
eliminação, armazenamento S3 e espelhos. Não gera
deliberadamente somas de verificação, ficheiros POM ou executa
processamento de assinaturas OpenPGP.

## Maven acesso do cliente

As leituras e publicações de artefactos utilizam
`/{repo}/{maven-path}` . Autenticar Maven ou Gradle com um token
API contendo `repository:read` e/ou `repository:publish` ; Basic
rejeita as passwords das contas. A visibilidade do repositório
controla as leituras, enquanto verifica a associação ao domínio
e a mutação de controlo ao nível do domínio L0-L4 da conta
proprietária. A lista completa de endpoints e esquemas está
disponível em `web/assets/openapi.yaml` .

## Bloqueios de recursos

Os administradores e moderadores deste repositório gerem
artefactos ou bloqueios de versão utilizando um cookie de sessão
do navegador ativo:

- `PUT /api/maven/repositories/{repo_name}/package/locks?group={group}&artifact={artifact}`
- `DELETE /api/maven/repositories/{repo_name}/package/locks?group={group}&artifact={artifact}`

```json
{"version":"1.2.3","mode":"read","reason":"trojan"}
```

Omita `version` ou utilize uma sequência vazia para direcionar o
artefacto. DELETE aceita `{"version":"1.2.3"}` e remove apenas
aquele bloqueio manual; os bloqueios do sistema permanecem
independentes. Os tokens API não podem gerir bloqueios. A IU
localiza os motivos públicos: `hold` , `prohibited` , `expired`
, `trojan` , `abuse` , `dmca` , `reup` , `squatting` e `quality`
.

Ambos os modos congelam as gravações. `write` preserva downloads
armazenados; `read` também restringe os metadados a
administradores, moderadores de repositórios,
proprietários/colaboradores de domínios (incluindo L0) e membros
de qualquer equipa global ligada. Os bytes de ficheiro, os
downloads de POM, as assinaturas e as somas de verificação não
estão disponíveis para todos os visualizadores. Os
visualizadores permitidos podem inspecionar os detalhes do
catálogo e analisar `maven-metadata.xml` ; outros visualizadores
não conseguem descobrir o artefacto ou a versão restrita através
de catálogos, pesquisas, listagens de diretórios, APIs de versão
ou estatísticas. Os metadados XML partilhados omitem as versões
ocultas e ajustam os valores mais recentes/lançamentos sem
alterar o ficheiro armazenado.

Os bloqueios cobrem companheiros arbitrários e ficheiros
SNAPSHOT com carimbo de data/hora. Os bytes congelados não
expiram nem são recarregados nos espelhos. Os metadados
partilhados não podem ser substituídos enquanto uma versão
estiver bloqueada; a descontinuação de todo o artefacto e a
reconfiguração/eliminação do repositório também são bloqueadas.
Os detalhes expõem o estado público `locks` , `moderator` ,
`member` e `version_locked` . Mutações negadas retornam `423`
com `X-Renop-Error-Code: resource_locked` ; leituras negadas
retornam `404` .

A eliminação da versão valida cada segmento de coordenadas antes
de alterar o armazenamento; separadores de caminho e aliases de
diretório de pontos são rejeitados.

Os bloqueios de equipa global são herdados por artefactos
ligados e domínios de publicação. As respostas do domínio
incluem public `locks` . Um domínio bloqueado congela a
verificação, a adesão, as transferências de propriedade, o
encerramento e as novas publicações, incluindo ficheiros e
metadados não catalogados. Os bloqueios de leitura preservam os
metadados dos colaboradores existentes e dos moderadores
autorizados, ao mesmo tempo que bloqueiam todos os bytes do
ficheiro. Um domínio filho verificado de forma independente
mantém a sua própria autoridade. A adesão à equipa e as
permissões de domínio são mantidas quando bloqueadas e
restauradas após a remoção de todas as restrições aplicáveis.

Os administradores de sistemas e os moderadores globais gerem um
domínio de publicação em cada repositório com uma sessão de
browser ativa:

- `PUT /api/maven/domains/{domain}/locks`
- `DELETE /api/maven/domains/{domain}/locks`

```json
{"mode":"write","reason":"hold"}
```

PUT aceita o corpo abaixo; DELETE aceita `{}` . Ambos retornam
`204` . Os tokens API e os moderadores com âmbito de repositório
não podem gerir um domínio global. A remoção de um bloqueio de
domínio manual deixa intactos os bloqueios de sistema e de
equipa herdados. Os detalhes do domínio expõem `moderator` para
o pedido atual; páginas de domínio público, de conta e de
repositório partilham o mesmo controlo. As alterações, migração
e eliminação do repositório também verificam os namespaces
bloqueados presentes apenas no disco ou no índice do ficheiro.

## Saúde e resgate do domínio

RenoP verifica os domínios de registo através de RDAP,
utilizando o
[inicialização IANA](https://data.iana.org/rdap/dns.json) .
Verifica até 16 domínios ganhos a cada minuto; as verificações
bem-sucedidas são agendadas com seis horas de intervalo e as
verificações indisponíveis são repetidas após 15 minutos.

| Estado do registo                                                                                   | Motivo de bloqueio público |
|-----------------------------------------------------------------------------------------------------|----------------------------|
| `serverHold`, `clientHold`                                                                          | `hold`                     |
| `pendingDelete`, `restorable`, `redemptionPeriod`, `pendingRestore` ou uma data de validade passada | `expired`                  |
| `clientRenewProhibited`, `serverRenewProhibited`, `renew prohibited`                                | `prohibited`               |

São aceites equivalentes separados por espaço RDAP. Uma
interrupção do fornecedor não remove uma restrição nem prolonga
uma expiração conhecida. Um registo indisponível não pode
concluir uma nova verificação de integridade. A verificação do
comprovativo e a aprovação da reclamação do administrador exigem
um resultado íntegro.

Para `io.github.<account>` e `io.gitlab.<account>` , RenoP
verifica a conta pública em vez da expiração do registo. A
verificação regista o seu ID numérico imutável e se é um
utilizador ou organização/grupo. Uma conta perdida congela a
publicação; uma ID ou tipo de conta alterado é uma disputa,
mesmo que o nome de início de sessão permaneça inalterado. Os
namespaces de fornecedores verificados herdados sem um ID
requerem novas provas antes que as suas permissões possam ser
restauradas.

Um bloqueio de integridade congela o domínio e o seu conteúdo,
mantendo os downloads e registos de membros. O primeiro bloqueio
roda o código de verificação. Após restaurar a conta/domínio
externo, o seu atual proprietário L4 deve publicar a nova prova
e selecionar **Solicitar resgate**, que chama
`POST /api/maven/domains/{domain}/redeem` com o cookie
`renop_session` ativo. As verificações estão limitadas a uma
tentativa a cada cinco segundos. Uma verificação de antecedentes
saudável por si só nunca restaura o controlo. A redenção apenas
remove o bloqueio de saúde; as restrições independentes de
manual, sistema e pessoal mantêm-se. As respostas do domínio
expõem `health` , incluindo o estado, os tempos de
verificação/expiração, a identidade do fornecedor, o tempo de
bloqueio e o tempo de libertação.

## Artefactos de domínio libertados

Os bloqueios de segurança reservam o nome por dois anos civis
por defeito. [As definições de domínio](settings.md) configuram
um período de 1 a 100 meses ou anos; alterá-lo afeta futuros
bloqueios. O encerramento voluntário mantém a sua reserva
separada de 31 dias. Após a libertação, um novo requerente deve
provar a propriedade e obter a aprovação do administrador,
incluindo um novo exame de saúde.

Os artefactos históricos, incluindo ficheiros indexados
anteriormente não catalogados, retêm os downloads, mas
permanecem bloqueados para gravação após a recuperação. Novos
nomes de artefactos poderão ser publicados após a aprovação da
reivindicação de domínio. O proprietário atual do domínio
solicita o acesso de publicação da página do artefacto antigo
através de `POST /api/tickets/maven-restorations` . Um moderador
do repositório ou administrador do sistema deve aprová-lo. A
aprovação verifica novamente a reivindicação e o proprietário
atuais, restaura apenas esse artefacto e liga-o à equipa atual
do domínio. Os artefactos espelhados e permanentemente obsoletos
não podem ser restaurados. Consulte
[API de tickets e avaliações](tickets.md) .

A preparação de reclamações transmite metadados de disco ou S3
com um prazo de um minuto. Um erro de armazenamento ou de tempo
limite deixa a declaração atual inalterada. As publicações
pendentes permanecem no fluxo de trabalho de revisão existente e
são excluídas da importação do catálogo público.

As páginas do pacote disponibilizam uma ação Gerir equipa de
domínio para administradores e colaboradores L3/L4. Abre a
página da equipa do domínio de publicação existente; as
alterações de associação aplicam-se a todos os pacotes nesse
domínio, incluindo os pacotes legados importados. As coordenadas
longas são agrupadas separadamente dos botões de ação. As
informações do artefacto e do POM mais recente utilizam toda a
largura do conteúdo; formatos de dependência suportam a
comutação animada e a navegação por teclado.

A caixa de diálogo de bloqueio fornece uma ação direta Remover
bloqueio manual para um bloqueio no recurso selecionado. As
restrições herdadas devem ser alteradas no domínio de publicação
ou na equipa global; os bloqueios de segurança do sistema mantêm
os seus fluxos de trabalho de resgate e restauração existentes.

O catálogo Maven e as respostas detalhadas incluem o estado de
bloqueio do pacote, incluindo restrições herdadas. A interface
mostra um emblema de bloqueio e uma ação de desbloqueio
explícita para o bloqueio manual da funcionalidade selecionada.
Desbloqueado significa remover o bloqueio manual; não remove
restrições pai ou do sistema.

Cada API de bloqueio também aceita `reason: custom` com
`reason_text` não vazio até 256 caracteres. O texto é visível
para os visualizadores de recursos autorizados, é renderizado
como texto simples e não pode conter caracteres de controlo.
Omita `reason_text` por motivos predefinidos.

```json
{"mode":"write","reason":"custom","reason_text":"Awaiting source verification"}
```
