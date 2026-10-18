---
title: API de estatísticas de transferências
order: 14
category: Referência API
description: Contabilidade de download limitada, consultas hierárquicas, controlos de repositório e requisitos de token de API
---

# API de estatísticas de transferências

RenoP agrega downloads de pacotes bem-sucedidos sem armazenar
uma linha da base de dados por pedido. Os contadores incluem a
contagem de downloads, os bytes lógicos e a hora da atualização
mais recente. A atribuição do utilizador está ligada à
identidade imutável da conta, pelo que uma alteração no nome de
utilizador não divide o seu histórico.

Os repositórios Maven, npm, Cargo e Docker contam por defeito.
O motor de ficheiros sem estrutura `files` exige ativação explícita. Os pedidos de checksums, assinaturas destacadas,
metadados Maven e ficheiros auxiliares Javadoc são excluídos. `HEAD` , `304` , os pedidos com falha e os segmentos
de intervalo não iniciais não são contabilizados. Docker regista
um pull quando é devolvido um manifesto em vez de contar cada
blob.

## Consultas de conta

`GET /api/statistics` devolve estatísticas para o proprietário
do token API. `GET /api/statistics/users/:username` devolve o
mesmo limite de conta; consultar uma conta diferente requer um
token de administrador do sistema.

Ambos os endpoints requerem um token API Bearer com
`statistics:read` . Os cookies de sessão do browser e as
credenciais Basic são rejeitados. Os contadores pendentes em memória são persistidos antes da consulta, pelo que uma
resposta bem-sucedida inclui as transferências já aceites pelo processo atual do servidor.

## Consultas do sistema

`GET /api/statistics/system` requer uma conta de administrador
do sistema e o âmbito `admin:statistics` . Pode agrupar por
`user` , `repository` , `namespace` , `package` ou `version` .
Os pontos finais da conta suportam todos os agrupamentos, exceto
`user` .

Os filtros exatos opcionais são `username` (apenas no sistema),
`repository` , `format` , `namespace` , `package` e
`version` . A paginação utiliza `limit` de 1 a 100 e um `offset`
baseado em zero até 1.000.000. Cada página também devolve os agregados
`count` e `bytes` do resultado filtrado completo e o número total de registos agrupados.

## Controlos de repositório

Os administradores leem os switches efetivos com
`GET /api/settings/repositories/download-statistics` e atualizam
um switch com
`PUT /api/settings/repositories/:name/download-statistics` . O
corpo JSON é `{"enabled": true}` ou `{"enabled": false}` .

`DELETE /api/settings/repositories/:name/download-statistics`
limpa permanentemente os contadores persistentes e pendentes.
Para repositórios Docker também reinicia a contagem de pull de
compatibilidade apresentada nas páginas de imagem. A remoção de
um repositório limpa as suas estatísticas automaticamente.

Os esquemas de resposta completos e os limites dos parâmetros
estão definidos em `web/assets/openapi.yaml` .
