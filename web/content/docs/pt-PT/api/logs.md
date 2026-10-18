---
title: Registos globais e de atividades
order: 13
category: Referência API
description: Navegue pelos diagnósticos operacionais e filtre a atividade da conta
---

# Registos globais e de atividades

## Acesso

Abra **Registos globais** no painel do administrador. O endpoint
global requer um administrador de sistema ativo; Os tokens API
também requerem `admin:audit` . As funções de moderador do
repositório não concedem acesso. A atividade pessoal mantém-se
no âmbito da conta corrente; um administrador pode inspecionar a
atividade de outra conta.

O iniciador é a conta que solicitou a operação; o operador é a
conta ou trabalhador que o executou. As operações diretas e as
linhas históricas existentes utilizam o operador como iniciador.
Ambos os campos de identidade utilizam as mesmas restrições de
mascaramento e filtro nas visualizações pessoais. As fontes
mantêm-se em `trigger` . A renomeação da conta e a limpeza da
reforma cobrem ambas as identidades.

```http
GET /api/auth/logs?kind=system&severity=error&trigger=http&page=1&page_size=20
GET /api/auth/profile/audit-logs?action=LOGIN&from=1788739200000&until=1788825599999
GET /api/auth/users/alice/audit-logs?operator=admin&trigger=web
```

## Filtros

Os filtros são combinados com AND. Os filtros de texto utilizam
valores exatos; valores vazios removem o filtro. Os controlos de
tempo utilizam a hora local do browser e enviam milissegundos
Unix. Os filtros inválidos devolvem `400` com
`LOG_FILTER_INVALID` . Os limites de ação e de disparo são de 64
bytes; os limites da conta e da operadora são de 255 bytes.

| Parâmetro           | Valores                                                                           |
|---------------------|-----------------------------------------------------------------------------------|
| `kind`              | `audit`, `system`                                                                 |
| `action`            | ID exato da ação, p. `LOGIN`, `SYSTEM_LOG`, `SYSTEM_HTTP_ERROR`                   |
| `operator`          | Nome de utilizador exato; a auto-visualização também aceita `@administrator`      |
| `initiator`         | Nome de utilizador exato; a auto-visualização também aceita `@administrator`      |
| `username`          | Conta afetada, apenas visualização global                                         |
| `trigger`           | Fonte exata: `web`, `api`, `http`, `system`, `unknown`                            |
| `severity`          | `info`, `warning`, `error`                                                        |
| `from`, `until`     | Milissegundos Unix inclusivos; qualquer dos limites pode ser omitido              |
| `page`, `page_size` | Standard `1`, `20`; tamanho da página `1`–`200`; deslocamento no máximo `1000000` |

## Visibilidade

As respostas utilizam o `AuditLogList` protobuf existente com
aditivo `kind` , `trigger` , `initiator` e `severity` campos. Os
pontos finais de atividade pessoal e por conta restringem sempre
`kind` a `audit` . As visualizações pessoais mascaram outros
operadores como Administradores; `operator=@administrator`
seleciona este grupo visível. Adivinhar o nome de utilizador de
outro operador retorna `400` , incluindo nomes de utilizador
desconhecidos, pelo que os filtros não podem revelar um
administrador oculto. O filtro `username` não pode alargar o
âmbito de um endpoint de conta.

## Diagnóstico do sistema

Os registos de processos são capturados após o início dos
serviços em segundo plano e as falhas do servidor HTTP são
registadas sem devolver detalhes de diagnóstico aos chamadores
públicos. Os padrões comuns de palavra-passe, cabeçalho de
credencial, token e URL-userinfo são editados antes do
armazenamento; os registos estão limitados a 4.096 bytes. Os
produtores existentes derivam um trigger do seu método de
autenticação; linhas históricas migradas utilizam `unknown` . As
mensagens de processos não estruturados utilizam a severidade
baseada em palavras-chave; falhas HTTP estruturadas utilizam
`error` .

## Retenção e entrega

Um único consumidor grava registos de atividades e do sistema. O
encerramento normal restaura o criador de registos do processo e
drena os registos em fila. A fila contém 500 registos. Quando
estiver cheio, a atividade utilizará o substituto síncrono
existente; os registos do processo permanecem na saída original,
incrementam o contador de falhas e emitem um registo de overflow
de fila quando a capacidade regressa. As falhas de persistência
apenas escrevem no registo do processo original para evitar
recursão. A atividade mantém a retenção `audit_log` configurada
e o orçamento de linha; os registos do sistema têm um orçamento
separado, no máximo 30 dias e 10.000 linhas, utilizando limites
configurados mais baixos quando presentes. A limpeza é executada
de dez em dez minutos. A retenção de desativação de conta e as
regras permanentes de eliminação de auditoria também se aplicam
aos registos do sistema relacionados. Nenhum registo de processo
histórico é importado.
