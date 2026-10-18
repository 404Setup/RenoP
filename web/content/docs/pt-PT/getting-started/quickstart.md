---
title: Arranque rápido
order: 3
category: Primeiros passos
description: Primeira inicialização, inicialização do administrador, verificações de integridade e criação de repositório
---

# Início rápido

## Iniciar o servidor

Na primeira inicialização, RenoP cria o superadministrador
`admin` na base de dados. Defina a sua palavra-passe
explicitamente:

```bash
# Linux / macOS
RENOP_DEFAULT_ADMIN_PASSWORD='your-admin-password' ./renop

# Windows (PowerShell)
$env:RENOP_DEFAULT_ADMIN_PASSWORD='your-admin-password'
.\renop.exe
```

Sem a variável, RenoP gera uma palavra-passe aleatória e
imprime-a uma vez no stdout. Guarde-o imediatamente e abra
`http://localhost:3000` . O serviço liga `0.0.0.0:3000` por
defeito; utilize TLS ou um proxy reverso fiável na produção.

## Criar repositórios

Uma nova instalação começa com um conjunto de repositórios
vazio. Faça login como administrador e crie cada repositório
explicitamente na gestão de repositórios. Escolha o seu nome,
protocolo, visibilidade, armazenamento e política de publicação
antes de configurar os clientes. Nomes como `releases` ,
`snapshots` e `private` são exemplos, e não caminhos criados
automaticamente. Maven, npm, Cargo, Docker, Conan, Conda, APK,
apt, rpm/yum e Os repositórios `files` partilham esta
configuração explícita.

As definições de repositório são mantidas na base de dados da
aplicação. Um `repositories.yaml` existente é importado apenas
quando esta base de dados não tem as definições de repositório
confirmadas e depois arquivado. Um conjunto guardado
intencionalmente vazio permanece vazio após a reinicialização. A
edição do YAML arquivado não altera a configuração em execução.

As imagens Docker e os pacotes npm devem ser reservados na sua
página de repositório antes que os clientes possam enviar por
push. Os nomes Cargo são criados apenas após a verificação de
nomes upstream ser bem-sucedida. A publicação Maven também
requer um domínio verificado no menu da conta.

## Verificar integridade

```bash
curl -s http://localhost:3000/api/status/health
# Output: "UP"
```

Utilize `/api/status/instance` para métricas de tempo de
execução protobuf. Uma investigação de integridade bem-sucedida
confirma apenas que o processo está a ser veiculado; verifique a
base de dados e o armazenamento configurado com uma operação
autenticada real antes de aceitar o tráfego de produção.

## Variáveis de ambiente importantes

| Variável                       | Padrão              | Finalidade                                                                 |
|:-------------------------------|:--------------------|:---------------------------------------------------------------------------|
| `RENOP_SETTINGS_DB`            | `renop-settings.db` | Caminho de configuração principal                                          |
| `RENOP_REPOSITORIES`           | `repositories.yaml` | Caminho de importação legado; ignorado após inicialização da base de dados |
| `RENOP_INDEX`                  | `index.json`        | Caminho de instantâneo de índice de ficheiro persistente                   |
| `RENOP_DEFAULT_ADMIN_PASSWORD` | Gerado uma vez      | Palavra-passe inicial `admin` quando a conta não existe                    |

As contas, sessões, equipas, tokens API, registos de auditoria e
mensagens são dados de base de dados e não possuem variáveis de
caminho YAML.

## Próximas etapas

- [Visão geral da configuração](../configuration/overview.md) — TLS, base de dados, proxy, visualizações e atualizador
- [Repositórios e espelhos](../configuration/repositories.md) — Mecanismos, visibilidade, upstreams, migração e S3
- [Maven & Gradle](../guides/maven-client.md) — Verificar um domínio de publicação e configurar clientes JVM
- [Cargo Registo](../guides/cargo-registry.md) — Criar um repositório Cargo e publicar caixas
- [Docker Registo](../guides/docker-registry.md) — Crie imagens antes do push e configure Docker ou Podman
- [npm Registry](../guides/npm-registry.md) — Reservar pacotes e configurar clientes compatíveis com npm
