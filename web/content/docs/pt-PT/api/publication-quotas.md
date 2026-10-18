---
title: Quotas de publicação
order: 18
category: Referência API
description: Limites de publicação periódica para contas e equipas globais
---

# Cotas de publicação

As quotas de publicação ligam ficheiros, bytes e publicações de
projetos concluídos carregados localmente. As novas instalações
têm como padrão 600 ficheiros, 40 MiB e 20 publicações por mês.
Um administrador de sistema pode alterar os padrões globais ou
definir uma substituição específica da conta ou da equipa
global.

## Política

O `period` é `day` , `week` , `month` ou `lifetime` ; limites
recorrentes utilizam UTC. Um limite de zero é válido apenas para
uma substituição de proprietário e impede esta operação. A
substituição apenas do administrador `unlimited` desativa o
consumo de quota para esse proprietário. Um objeto de
substituição vazio restaura todos os padrões globais.

As quotas de longo prazo (`lifetime`) acumulam a utilização sem
redefinições automáticas e ainda impõem todos os limites
configurados. Os seus `period_start` e `period_end` são ambos
`0` . A utilização sobrevive à limpeza agendada e às
reinicializações do servidor. Mudar para um período recorrente
não elimina a utilização a longo prazo; voltar atrás retoma o
total guardado. A utilização de períodos recorrentes não é
adicionada retroativamente ao total de longo prazo.

## Propriedade

Um pacote de propriedade pessoal consome a quota da conta de
publicação. Um pacote ou domínio de publicação Maven ligado a
uma equipa global consome apenas a quota dessa equipa. A
transferência de propriedade altera o proprietário da quota para
publicações futuras; não altera o uso histórico. Os downloads
espelhados e as atualizações do catálogo espelhado nunca
consomem a quota de publicação.

## Contabilidade de uso

Cargo e npm contam um ficheiro de pacote armazenado e uma
publicação concluída por versão aceite. Docker conta o
manifesto, a configuração e os descritores de camada e conclui
uma publicação no envio do manifesto. Maven conta cada PUT do
cliente como um ficheiro e conta uma publicação do projeto
quando o seu POM é aceite. O mecanismo de ficheiros não
estruturados conta cada PUT como um ficheiro e uma publicação.
Os índices e somas de verificação gerados pelo servidor não
acrescentam utilização separada.

Os carregamentos simultâneos criam primeiro uma reserva durável
e expirada. Uma validação de protocolo bem-sucedida confirma-o;
as reservas rejeitadas ou abandonadas são libertadas ou
removidas por limpeza programada. O estado atual inclui a
utilização confirmada e as reservas ativas, pelo que as
solicitações paralelas não podem exceder um limite.

## Pontos finais

```http
GET /api/publication-quota
GET /api/publication-quota/users/{username}
PUT /api/publication-quota/users/{username}
GET /api/publication-quota/super-teams/{prefix}
PUT /api/publication-quota/super-teams/{prefix}
GET /api/settings/publication-quota
PUT /api/settings/publication-quota
```

A conta à ordem pode ler o seu próprio estado. Os membros da
equipa global podem ler o estado da sua equipa. Apenas um
administrador de sistema pode ler outra conta, alterar
substituições, utilizar `unlimited` ou atualizar os padrões
globais.

## Aplicação

Uma quota esgotada retorna `429 Too Many Requests` .
`X-Renop-Error-Code` distingue `publication_file_quota` ,
`publication_byte_quota` e `publication_count_quota` . As quotas
aplicam-se após autenticação, permissão de repositório, reserva
de pacotes, ligação de namespace e verificações de domínio
Maven; nunca concedem permissão que a conta ainda não possui.
