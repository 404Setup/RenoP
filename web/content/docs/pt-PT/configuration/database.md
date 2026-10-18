---
title: Configuração da base de dados
order: 3
category: Configuração
description: SQLite, MySQL, PostgreSQL e ClickHouse ligações à base de dados e pool de ligações
---

# Configuração da base de dados

A base de dados da aplicação guarda contas, permissões, tokens API, sessões, repositórios, auditorias e mensagens.
Escolha o controlador e a ligação nas definições de administrador. O YAML abaixo descreve campos guardados: não é um
ficheiro de configuração a criar. As definições privadas e as chaves continuam separadamente em `renop-settings.db`.

## SQLite (padrão)

RenoP utiliza uma base de dados SQLite integrada pronta a
utilizar com zero configuração externa:

```yaml
database:
  driver: "sqlite3"
  dsn: "renop.db"
  max_open_conns: 25
  max_idle_conns: 25
  conn_max_lifetime_sec: 300
```

- `dsn` pode ser um caminho relativo ou absoluto para o ficheiro da base de dados.
- Inicializa automaticamente as tabelas de esquema e ativa o modo WAL para elevada simultaneidade.

## MySQL 8.0+

Escolha MySQL se a base de dados da aplicação tiver de funcionar como serviço separado. Este exemplo de ligação não é um
guia de implementação com várias instâncias.

```yaml
database:
  driver: "mysql"
  dsn: "renop_user:password@tcp(127.0.0.1:3306)/renop_db?charset=utf8mb4&parseTime=True&loc=Local"
  max_open_conns: 50
  max_idle_conns: 10
  conn_max_lifetime_sec: 600
```

### Requisitos MySQL

- O MySQL 8.0 ou mais recente é recomendado.
- O conjunto de caracteres da base de dados deve ser `utf8mb4` com agrupamento `utf8mb4_unicode_ci` ou
  `utf8mb4_0900_ai_ci`.
- As migrações de esquema são executadas automaticamente na ligação inicial.

## PostgreSQL

RenoP suporta PostgreSQL através do driver `jackc/pgx/v5` :

```yaml
database:
  driver: "postgres"
  dsn: "postgres://renop_user:password@127.0.0.1:5432/renop_db?sslmode=disable"
  max_open_conns: 50
  max_idle_conns: 10
  conn_max_lifetime_sec: 600
```

### Formatos DSN

O PostgreSQL suporta o formato URI ou o formato de valor-chave:

- **URI**: `postgres://username:password@host:port/dbname?sslmode=disable`
- **Valor-chave**: `host=127.0.0.1 port=5432 user=renop_user password=password dbname=renop_db sslmode=disable`

## ClickHouse 26,9+

O RenoP utiliza a API nativa `clickhouse.Open` de `clickhouse-go/v2`, e não o adaptador `database/sql`. Crie a base de
dados da aplicação antes de iniciar o RenoP:

```yaml
database:
  driver: "clickhouse"
  dsn: "clickhouse://renop_user:password@127.0.0.1:9000/renop_db?compress=lz4"
  max_open_conns: 8
  max_idle_conns: 4
  conn_max_lifetime_sec: 600
```

A compilação oficial ClickHouse deve incluir `EmbeddedRocksDB` .
RenoP cria tabelas de valores-chave mutáveis ​​​​com chaves
compostas materializadas sem colisão e converte atualizações de
linha em mutações nativas síncronas. Como o ClickHouse 26.9 não
possui transações com múltiplas instruções, o RenoP serializa
gravações e regista instantâneos persistentes ao nível da linha;
uma transação interrompida é revertida do seu diário na
inicialização seguinte. ClickHouse A nuvem não é suportada por
este modo de armazenamento. A versão do controlador Go é fixada em `go.mod`. Antes da implementação, valide a versão
escolhida de ClickHouse com testes de contrato numa base de dados isolada.

## Parâmetros do conjunto de ligações

| Parâmetro               | Padrão | Descrição                                                                       |
|:------------------------|:-------|:--------------------------------------------------------------------------------|
| `max_open_conns`        | `25`   | Número máximo de ligações de base de dados abertas                              |
| `max_idle_conns`        | `25`   | Número máximo de ligações ociosas na pool                                       |
| `conn_max_lifetime_sec` | `300`  | Tempo de vida máximo (segundos) antes de as ligações inactivas serem recicladas |
