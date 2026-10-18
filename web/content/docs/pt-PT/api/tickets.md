---
title: API de tickets
order: 13
category: Referência API
description: Os tickets combinam feedback, sugestões, relatórios, transferências de propriedade e aprovação de publicações num fluxo de trabalho durável. A central de tickets substitui a antiga central de avaliações; os IDs de fluxo de trabalho existentes e as publicações pendentes são preservados.
---

# API de tickets

Os tickets combinam feedback, sugestões, relatórios,
transferências de propriedade e aprovação de publicações num
fluxo de trabalho durável. A central de tickets substitui a
antiga central de avaliações; os IDs de fluxo de trabalho
existentes e as publicações pendentes são preservados.

## Âmbito e credenciais

Cada rota requer um cookie de navegador ativo `renop_session` .
As credenciais Basic, Bearer tokens de API e tokens de sessão
sem este cookie são rejeitados. Open `/account/tickets` ; links
antigos `/account/reviews` redirecionam para lá.

Os moderadores do repositório podem inspecionar cada estado de
ticket no seu âmbito, incluindo o estágio da equipa. Os
administradores de sistemas podem inspecionar todos os escopos.
Os membros da equipa T3/T4 apenas tratam da propriedade
atribuída e dos fluxos de trabalho de criação. A aprovação da
equipa ainda precede a aprovação do repositório. O histórico do
requerente segue a identidade da conta imutável.

A equipa de gestão pode ver as identidades dos colegas dentro
dos tickets autorizados. Os requerentes nunca recebem `assignee`
, `escalated_by` ou `decided_by` . Uma conta denunciada não pode
ler ou processar o seu relatório, mesmo que seja um
administrador. O alvo denunciado nunca recebe a identidade do
repórter nem o acesso ao ticket.

Os avisos pendentes seguem o atual estágio de aprovação. Os
resultados finais notificam o requerente através de mensagens e,
quando ativado, do e-mail no idioma da conta. Um destino
reportado recebe um aviso separado apenas quando um relatório é
concluído com `upheld` ; contém o recurso e o resultado, sem o
ID do ticket, repórter, equipa ou texto privado. A demissão e a
retirada não notificam o alvo. Os identificadores de cena de
e-mail existentes continuam compatíveis.

Os eventos de auditoria de relatórios omitem a conta, o
operador, a sessão e a identidade IP; a atribuição da equipa
mantém-se dentro dos tickets autorizados.

## Enviar comentários, sugestões ou relatórios

`POST /api/tickets`  aceita `kind` (`feedback`, `suggestion` ou
`report` ), `title` (1–160 caracteres), `body` (1–8.000
caracteres) e opcional `repository` . O corpo JSON está limitado
a 48 KiB. Os pedidos de suporte permitem um máximo de 16 pedidos
pendentes e 24 novos pedidos por conta a cada 24 horas; todos os
fluxos de trabalho partilham um limite global de 4.096
pendências.

Um relatório requer também `target` : `format` , `repository` ,
`name` e opcional `version` . Os formatos são `user` ,
`superteam` , `maven-domain` , `maven` , `cargo` , `npm` e
`docker` . Os recursos globais omitem o repositório. Os
relatórios de pacotes devem corresponder ao formato do
repositório e ao acesso de leitura atual. Reportar a conta de
outro utilizador, pacote/versão visível, domínio de publicação
ou equipa; reportar o seu próprio recurso, recursos ocultos e
relatórios pendentes duplicados é rejeitado.

A criação retorna `201` , o ticket e `Location` . Um relatório
regista os proprietários-alvo por IDs de conta imutáveis. A
gravação `upheld` não bane automaticamente uma conta nem
bloqueia um pacote: aplique a ação de moderação existente
adequada antes de registar um resultado de penalização.

```json
{"kind":"report","title":"Package report","body":"Please investigate this version.","target":{"format":"npm","repository":"npm","name":"@platform/tool","version":"1.0.0"}}
```

## Reivindicar, escalar e resolver

`POST /api/tickets/{id}/action`  aceita `action` : `claim` ,
`release` , `escalate` , `process` , `complete` ou `close` . A
equipa deve reivindicar um ticket antes de o processar ou
decidir. A afirmação é atómica; outros funcionários mantêm
acesso de leitura, mas não o podem processar. Um administrador
de sistemas pode reclamar junto de `force: true` a posse do
ticket de um moderador, mas não pode substituir outro
administrador que não o tenha libertado.

A escalada liberta o ticket e restringe a próxima reclamação aos
administradores do sistema. Um administrador pode escalar para
um administrador diferente. Cada bilhete permite três
alinhamentos. Após o terceiro, o próximo responsável deve
terminar: a libertação, o escalonamento adicional e a aquisição
forçada são desativados. A aprovação da equipa liberta a
atribuição para o próximo estágio do repositório.

Para tickets de suporte, `process` regista um estado tratado sem
notificação final; `complete` termina e `close` fecha. Estas
ações requerem um `response` não vazio de um máximo de 4.096
caracteres. Os comentários/sugestões utilizam
`outcome: resolved` ; os relatórios utilizam `upheld` ou
`dismissed` ; fecho de registos `closed` . A ação JSON está
limitada a 24 KiB. As decisões de publicação e propriedade
utilizam o caminho de decisão abaixo após a reivindicação.

A elegibilidade para aquisição segue a função atual do
responsável: a promoção protege um administrador imediatamente,
enquanto a remoção da autoridade do administrador permite uma
aquisição antes do limite de escalonamento.

`GET /api/tickets/{id}`  devolve os detalhes autorizados e uma
matriz `actions` derivada das permissões e atribuições atuais.
Utilize estas ações para apresentar controlos. Os conflitos de
atribuição devolvem `409` com `ticket_claim_required` ,
`ticket_occupied` ou `ticket_escalation_limit` .

## Regras de transferência

O requerente deve possuir a propriedade L4 efetiva do projeto ou
domínio de publicação, ou autoridade atual de administração do
repositório/sistema. Uma transferência para uma equipa global
também exige a adesão a essa equipa. Um gestor T3 ou T4 da
equipa de revisão ou um administrador do sistema deve aprovar ou
rejeitar o pedido. Um requerente com autoridade de revisor pode
decidir a sua própria tarefa.

As transferências movem apenas a vinculação de propriedade. Os
membros ao nível do pacote não são copiados nem removidos. As
transferências diretas entre duas equipas não são aceites:
primeiro devolva um projeto elegível à propriedade pessoal e
depois envie uma transferência separada.

As imagens com namespace Docker e os pacotes npm com âmbito não
podem regressar à propriedade pessoal porque os seus nomes
reservam o prefixo imutável da equipa. Os recursos espelhados
não podem ser transferidos.

## Regras de publicação

Um repositório Maven pode manter a revisão desativada, rever
apenas a primeira versão de um novo artefacto ou rever todas as
versões. Ativar a revisão desativa a reimplantação. Os ficheiros
de pacotes locais são confirmados, mas removidos do índice
público até que um moderador do repositório ou administrador do
sistema decida a tarefa. Os downloads de espelho nunca entram
neste fluxo de trabalho.

Quando são necessárias assinaturas GPG desanexadas, a validação
da assinatura é concluída em primeiro lugar. Uma versão
bem-sucedida entra então na revisão da publicação. Os ficheiros
carregados para a mesma versão são anexados a uma tarefa,
incluindo o checksum, a assinatura e os add-ons de metadados
Maven. Uma janela de resolução de cinco segundos após o ficheiro
mais recente impede que um revisor decida uma versão enquanto o
cliente ainda o está a enviar. Uma versão aprovada é vedada
contra adições posteriores de ficheiros.

Para o npm, ambas as políticas de revisão mantêm o pedido de
criação explícito sem reservar o nome. Um membro da equipa T2
começa sempre com a aprovação da equipa T3/T4. Se a revisão de
criação do repositório estiver ativada, esta aprovação avança a
mesma tarefa para um moderador do repositório; caso contrário,
cria o pacote atomicamente. A aprovação final verifica novamente
a permissão do repositório e a participação ativa na equipa
antes de atribuir o L4 ao requerente. Em `new_packages` , as
versões posteriores são publicadas normalmente. Em
`every_version` , RenoP também oculta cada tarball e retém uma
carga útil de manifesto/tag dist limitada até à aprovação e, em
seguida, regista a versão imutável e as tags em conjunto. O
conteúdo upstream nunca cria tarefas.

Uma publicação Cargo armazena e oculta o ficheiro crate sem
alterar o índice esparso ou o catálogo público. A aprovação
adiciona a versão imutável a ambos os armazenamentos de
metadados antes de expor o ficheiro. A rejeição remove o
ficheiro oculto. Com `new_packages` , a caixa permanece nova até
que a sua primeira versão visível seja aprovada. Revisão de
bypass de caixas espelhadas.

Para Docker, a criação do T2 segue a mesma equipa ordenada e
fases de repositório opcionais do npm. A aprovação final
verifica novamente os nomes locais e a montante, além da
autoridade do repositório e da equipa ativa antes de reservar a
imagem. Em `new_packages` , os manifestos posteriores são
publicados normalmente. Em `every_version` , cada manifesto
exato permanece um ficheiro virtual limitado até à aprovação; a
sua referência e etiqueta não entram nas tabelas de
armazenamento ou de catálogo, pelo que uma nova etiqueta não
pode ocultar uma etiqueta existente para o mesmo resumo. A
aprovação regista atomicamente o manifesto, as ligações do blob,
a etiqueta e a decisão da tarefa. As importações espelhadas
ignoram a revisão.

## Listar tarefas

`GET /api/tickets`  devolve uma página limitada. `view` aceita
`reviewer` ou `requested` ; `status` aceita `unprocessed` ,
`in_progress` , `processed` , `closed` , `completed` ou `all` .
`limit` é 1–100 e `offset` não é negativo. O filtro `types`
separado por vírgulas aceita tipos de recursos de workflow mais
`support` , `user` , `superteam` , `maven-domain` , `maven` ,
`cargo` , `npm` e `docker` .

`ticket_status` é o ciclo de vida partilhado. O campo `status`
existente retém o resultado do workflow (`pending`, `approved` ,
`rejected` ou `cancelled` ). Os registos existentes adquirem o
estado do ticket quando são reclamados pela primeira vez.

A resposta contém `tasks` , `total` , `limit` , `offset` e o
resolvido `view` . Uma tarefa preserva os seus prefixos de
equipa de origem e de destino, equipa de revisão atual, nome de
visualização do requerente, carimbos de data/hora, estado e
metadados de decisão concluídos. Um `review_team_prefix` não
vazio atribui a tarefa aos membros T3/T4 dessa equipa. A
aprovação da equipa para a criação de um pacote T2 limpa este
campo, preservando o estado `target_team_prefix` e `pending`
para revisão do repositório. As tarefas de publicação incluem
também `resource_version` , `file_count` , `total_size` e a hora
do ficheiro mais recente. A criação explícita de npm/Docker
utiliza o valor reservado `resource_version` `@create` e expõe o
seu pedido JSON limitado através da mesma API de ficheiros.

## Solicitar transferência

`POST /api/tickets/super-team-transfers`  aceita `resource_type` ,
`repository` , `resource_key` e `target_team_prefix` . Maven
domínios de publicação omitem `repository` . Os artefactos Maven
utilizam uma chave de recurso `groupId:artifactId` . Um alvo
vazio solicita um regresso à propriedade pessoal.

Apenas uma transferência de propriedade pode estar pendente para
um recurso, independentemente do seu destino solicitado. A
criação retorna `201 Created` , o corpo da tarefa e a sua
localização da API.

## Revisar ficheiros

`GET /api/tickets/{id}/files`  devolve um máximo de 256 ficheiros
relativos ao repositório com um identificador de ficheiro
estável, tamanho, tempo de carregamento e marcador de ficheiro
crítico. `GET /api/tickets/{id}/files/{file_id}`  transmite um
ficheiro oculto. Estas rotas estão apenas disponíveis para o
requerente, um membro T3/T4 da equipa atualmente atribuída, um
moderador de repositório no âmbito ou um administrador do
sistema que utilize uma sessão do browser.

O centro de revisão da web descarrega ficheiros com um máximo de
quatro trabalhadores adaptativos e tenta cada falha duas vezes.
Quando cada ficheiro é bem-sucedido, cria um ficheiro ZIP no
browser utilizando os caminhos de repositório padrão. Se algum
ficheiro ainda falhar, abre os ficheiros críticos
individualmente em vez de apresentar um ficheiro incompleto.

## Decidir ou cancelar

O ator atual deve possuir a pretensão de ingresso para esta
etapa. `POST /api/tickets/{id}/decision`  aceita `approved` ou
`rejected` . A aprovação de uma tarefa de criação de pacotes T2
conclui a criação ou devolve a mesma tarefa que `pending` com um
`review_team_prefix` vazio quando é necessária a revisão do
repositório. A rejeição da transferência de propriedade requer
um motivo não vazio de um máximo de 512 caracteres. A rejeição
da publicação requer `reason_code` ; os valores suportados são
`invalid_metadata` , `quality` , `policy_violation` ,
`copyright` , `malware` e `custom` . Um motivo personalizado
está limitado a 505 caracteres. A aprovação regista os metadados
da versão do motor antes de expor os seus ficheiros; a rejeição
exclui os ficheiros ocultos. Ambos os caminhos mantêm a
comparação e definição durável da decisão da tarefa.

`DELETE /api/tickets/{id}`  permite ao requerente retirar um pedido
pendente de suporte, transferência de propriedade ou
Maven-restauração. Fecha o ticket e evita decisões posteriores.
As tarefas de publicação não podem ser canceladas por esta via.
As decisões finais simultâneas não podem modificar o recurso
duas vezes.

## Tratamento de erros

As falhas expõem um `X-Renop-Error-Code` estável. Uma resposta
`400` identifica filtros, identidades de recursos ou decisões
malformadas. `403` indica a propriedade em falta, a associação à
equipa alvo ou a autoridade do revisor. `404` significa que a
tarefa ou ficheiro de revisão não existe. `409` abrange pedidos
pendentes duplicados, uma tarefa concluída, alteração de
propriedade, uma transferência restrita ou uma publicação que
ainda está a receber ficheiros.

Os clientes devem localizar o código registado e não devem
apresentar o corpo da resposta diretamente.

## Restaurar um artefacto Maven recuperado

`POST /api/tickets/maven-restorations` requer o cookie
`renop_session` ativo do atual proprietário L4 do domínio de
publicação:

```json
{"resource_type":"maven_artifact","repository":"releases","resource_key":"com.example:demo"}
```

Retorna uma tarefa `maven_restore` com o estado `pending` e HTTP
`201` ; um pedido pendente equivalente retorna `409` . Os
moderadores do repositório e os administradores de sistema vêem
a tarefa. Aplicam-se as rotas de decisão e cancelamento
existentes. A aprovação verifica novamente atomicamente a
reivindicação do domínio, a propriedade ativa e os bloqueios
independentes antes de restaurar a publicação e a ligação atual
da equipa de domínio. Uma declaração alterada cancela o pedido
obsoleto. A rejeição ou cancelamento preserva a restrição e
downloads do artefacto. Os pedidos pendentes estão limitados a
64 por conta e 4.096 no total. Estas tarefas não possuem um
pacote de revisão para download.

O compositor de relatórios oferece assuntos editáveis para spam,
abuso, malware, direitos de autor, falsificação de identidade e
outras preocupações. As ações de relatório de perfil próprio
permanecem ocultas e o servidor rejeita auto-relatórios de forma
independente utilizando IDs de conta imutáveis. Os seletores de
categoria e âmbito do ticket utilizam os mesmos controlos
rotulados que as definições.

## Mensagens de conversação e limites de pedido

A lista inicial utiliza `status=all` ; abrir a central de
tickets reinicia os filtros antigos.

`GET /api/tickets/{id}/messages`  devolve as 50 mensagens mais
recentes por ordem cronológica. `limit` aceita 1–100; passe
`X-Renop-Next-Cursor` como `before` para ler mensagens mais
antigas. `POST /api/tickets/{id}/messages`  aceita um `body` de até
16.384 caracteres num pedido JSON de 24 KiB. A autoridade da
sessão e do ticket é novamente verificada no commit; tickets
fechados rejeitam novos comentários. Cada conta pode publicar 20
comentários por minuto e 200 por hora, com 1.000 comentários por
ticket. A criação de suporte permite ainda seis pedidos a cada
dez minutos. A admissão de candidatura tem orçamentos separados
de leitura/escrita; negações utilizam `429` e `review_limit` .
