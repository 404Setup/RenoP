---
title: Equipas globais
order: 12
category: Referência API
description: Prefixos partilhados imutáveis, associação T1-T4, convites e limites de conta
---

# Equipas globais

As equipas globais são identidades de colaboração em toda a
instância. Uma equipa possui um prefixo imutável que os motores
de pacote podem referenciar sem copiar os seus membros para as
listas de membros ao nível do pacote. Os registos e associações
da equipa utilizam IDs de conta imutáveis ​​​​internamente; as
respostas expõem apenas nomes de utilizadores.

## Funções e propriedade

As funções são cumulativas. O T1 fornece acesso de leitura de
acordo com a visibilidade do pacote. A T2 publica e mantém
versões e pode solicitar um novo pacote npm ou imagem Docker
para a equipa. Um membro T3 ou T4 deve aprovar este pedido. A T3
gere os membros T1/T2 e pode criar pacotes diretamente. O T4
possui metadados da equipa e pode conceder T3/T4.

Deverá permanecer pelo menos um proprietário de T4. T3 não pode
modificar outro T3 ou T4 e não pode conceder nenhuma das
funções. Os administradores do sistema podem gerir cada equipa
sem se juntar a ela, mas os limites de adesão à conta ainda se
aplicam quando adicionam um membro. Adicionar a conta do próprio
administrador não gera uma mensagem redundante.

## Ligações de pacotes e domínios

`GET /api/super-teams/eligible`  padroniza equipas em que o
chamador tem pelo menos T3; `minimum_role` poderá solicitar
T1-T4. As caixas de diálogo de criação npm e Docker solicitam T2
para que os membros elegíveis possam submeter uma tarefa de
aprovação. As imagens Docker cujos nomes contêm uma barra devem
selecionar o grupo que corresponde ao primeiro componente do
caminho. Os pacotes npm com âmbito devem selecionar a equipa que
corresponde ao seu âmbito sem `@` . As imagens Docker sem
prefixo e os pacotes npm sem âmbito podem permanecer propriedade
pessoal.

Um pedido de criação T2 não reserva o nome do pacote. A
aprovação da equipa T3/T4 é a primeira etapa de revisão. Quando
o repositório analisa também novos pacotes, a mesma tarefa passa
para os moderadores do repositório e o nome permanece disponível
até à aprovação final. Este sequenciamento evita que um dos
limites de permissão ignore o outro.

A mesma ligação está disponível para as caixas Cargo, artefactos
Maven e domínios de publicação Maven. O acesso efetivo é o maior
entre a permissão explícita do pacote e a função da equipa
mapeada. Os membros da equipa nunca são copiados para as tabelas
de membros do pacote. Uma equipa ligada não pode ser eliminada
até que todos os projetos e domínios de publicação tenham sido
transferidos ou removidos. Um proprietário L4 solicita
transferência em `/account/tickets` ; um gestor de equipa T3/T4
ou administrador de sistemas decide uma vez.

## Limites

Os padrões globais são armazenados em `super_teams.create_limit`
e `super_teams.join_limit` . Os padrões são cinco equipas
criadas e vinte associações. As equipas próprias contam para
ambos os valores.

A conta ligada lê os limites efetivos e a utilização através de
`GET /api/super-teams/limits`. Os gestores leem ou atualizam uma
conta através de `GET /api/super-teams/users/{username}/limits`  e
`PUT /api/super-teams/users/{username}/limits`. Uma substituição
de `-1` herda o valor global; zero impede a ação correspondente.
Os gestores configuram os padrões globais através de `GET /api/settings/super-teams`  e `PUT /api/settings/super-teams`.

## Ciclo de vida da equipa

`GET /api/super-teams`  devolve uma página limitada e ordenada por
prefixo. As contas comuns apenas veem as suas associações; os
administradores do sistema vêem todas as equipas. `POST /api/super-teams`  reserva o prefixo e cria o chamador como T4.
O
prefixo aceita 2 a 64 letras minúsculas, números, hífens ou
sublinhados, deve começar e terminar com uma letra ou número e
não pode ser alterado.

`GET /api/super-teams/{prefix}`  devolve metadados e membros apenas
com nome de utilizador. `PUT /api/super-teams/{prefix}`  altera o
nome de apresentação e a descrição. `DELETE /api/super-teams/{prefix}`  elimina a equipa e cancela
atomicamente os convites pendentes.

## Fluxo de trabalho de associação

`POST /api/super-teams/{prefix}/members`  aceita de um a vinte
nomes de utilizador e uma função T1-T4. Os gestores de equipa
normais criam convites únicos para o centro de mensagens durante
sete dias. Os administradores de sistema adicionam contas
válidas imediatamente.

`PUT /api/super-teams/{prefix}/members/{username}`  altera uma
função. `DELETE /api/super-teams/{prefix}/members/{username}`
remove um membro ou permite que o chamador saia. `POST /api/super-teams/invitations/{id}/{decision}`  aceita `accept` ou
`reject` ; uma resposta simultânea ou repetida não pode aplicar
o convite duas vezes.

## Limites de tokens API

As rotas da equipa global requerem `team:manage` ; restrições
exatas utilizam `global/{prefix}` . As leituras de limite de
conta utilizam `account:read` , as rotas de substituição de
conta utilizam `admin:users` e as definições globais utilizam
`admin:settings` . Um token restrito não pode listar todas as
equipas ou criar um prefixo fora do seu alvo exato.

As falhas de gestão devolvem um `X-Renop-Error-Code` estável e
um corpo genérico limitado. Os clientes devem ramificar o estado
HTTP e o código registado em vez de apresentar o texto de
resposta.

## Bloqueios de recursos

Os administradores de sistema e os moderadores globais (`canmoderate:*`) podem bloquear uma equipa com um cookie de
sessão do browser ativo. A moderação apenas do repositório não
autoriza alterações numa equipa global; Os tokens API não podem
gerir bloqueios.

- `PUT /api/super-teams/{prefix}/locks`
- `DELETE /api/super-teams/{prefix}/locks`

```json
{"mode":"read","reason":"abuse"}
```

Ambos os modos congelam os metadados da equipa, as alterações de
membros, os convites aceites, as substituições de quotas, as
transferências de propriedade e a criação ou modificação de
recursos vinculados. `write` preserva os downloads. `read`
oculta a equipa de não membros e restringe os metadados do
pacote à equipa autorizada e aos proprietários/colaboradores
existentes, incluindo os membros T1; os bytes do ficheiro não
estão disponíveis para todos. As listas de membros e os níveis
de função são mantidos. Os bloqueios na equipa de um domínio
Maven também cobrem os seus caminhos não catalogados; domínios
filhos verificados de forma independente mantêm a sua própria
autoridade.

As listas e os detalhes da equipa são expostos ao público
`locks` ; os detalhes expõem `moderator` para o pedido atual sem
conceder direitos de gestão de pessoal. A conta e as páginas
públicas mostram motivos localizados e controlos de pessoal.
DELETE aceita `{}` e remove apenas o bloqueio manual; os
bloqueios do sistema permanecem independentes. As gravações
bloqueadas retornam `423` com
`X-Renop-Error-Code: resource_locked` ; retorno de recursos
ocultos `404` . O desbloqueio restaura as permissões retidas,
sujeitas a quaisquer outros bloqueios efetivos.
