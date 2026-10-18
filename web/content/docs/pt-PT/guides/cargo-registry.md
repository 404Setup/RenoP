---
title: Cargo (Rust) Registo
order: 2
category: Guias
description: Criação de um repositório Cargo, configuração do Sparse Index, publicação, propriedade e Cargodoc
---

# Cargo (Rust) Guia de registo

Crie um repositório com o formato `cargo` antes de configurar os
clientes. Os exemplos utilizam o nome do repositório `crates` .
RenoP implementa o protocolo Cargo Sparse Index e transmite
ficheiros de crate sem um clone de índice Git.

## Configurar Cargo (`.cargo/config.toml`)

```toml
[registries.renop]
index = "sparse+http://localhost:3000/crates/"

# Optional: replace default crates.io upstream
# [source.crates-io]
# replace-with = "renop"
# [source.renop]
# registry = "sparse+http://localhost:3000/crates/"
```

Utilize HTTPS na produção. O `config.json` do repositório
anuncia o download e as rotas da API. Um repositório privado
define `auth-required` e requer credenciais para as leituras do
índice e da caixa.

## Autenticação

Crie um token API expirado dedicado. Os escopos típicos são
`repository:read` , `repository:publish` e `package:create` para
a primeira publicação. Adicione `package:lifecycle` para ações
de arquivo/arranque ou `team:manage` para administração do
proprietário.

```bash
cargo login --registry renop
# Paste your RenoP token when prompted
```

Cargo armazena o valor em `~/.cargo/credentials.toml` :

```toml
[registries.renop]
token = "your_renop_token"
```

O Token é enviado como o valor completo `Authorization` . RenoP
ainda cruza os seus escopos e restrições de destino com o
repositório atual da conta e as permissões da equipa de pacotes.

## Dependências e publicação

### Adicionar uma dependência (`Cargo.toml`)

```toml
[dependencies]
my-crate = { version = "0.1.0", registry = "renop" }
```

### Publicar uma caixa

```bash
cargo publish --registry renop
```

A primeira publicação bem-sucedida reserva o nome normalizado e
concede ao editor L4. RenoP rejeita um nome que existe
localmente ou num espelho habilitado aplicável. Se a verificação
upstream for inconclusiva, a publicação falhará com segurança
com `503` e não reservará o pacote. Versões posteriores requerem
o nível de publicação da equipa do pacote.

Quando a revisão de publicação está ativada, `cargo publish`
devolve `202 Accepted` após armazenar o ficheiro. A caixa
permanece ausente do índice esparso e do catálogo público até
que um moderador do repositório ou administrador do sistema a
aprove. Com `new_packages` , isto aplica-se até que a caixa
tenha uma versão visível. As caixas espelhadas ignoram a revisão
da publicação.

### Pesquisar, arrancar e largar

```bash
# Search crates
cargo search --registry renop my-crate

# Yank a version
cargo yank --registry renop --version 0.1.0 my-crate

# Unyank
cargo yank --registry renop --undo --version 0.1.0 my-crate
```

Os proprietários do pacote gerem os colaboradores e os convites
L0-L4 na página do pacote. As caixas espelhadas são marcadas
como conteúdo upstream, não têm um proprietário local e
permanecem apenas pull até que um nome distinto disponível seja
publicado localmente.

## Cargodoc

Quando a documentação é carregada, RenoP valida e extrai o
rustdoc para um visualizador numa área restrita. Active o
Cargodoc e defina os seus limites de tamanho nas definições do
sistema.

URL de acesso:
`http://localhost:3000/cargodoc/{repo}/{crate}/{version}/index.html`

## Bloqueios de recursos

A página do pacote permite aos administradores e moderadores de
repositórios bloquear um pacote ou versão individual e
selecionar um motivo público. Os bloqueios de gravação congelam
as alterações; os bloqueios de leitura também restringem os
metadados para os funcionários e colaboradores e bloqueiam todos
os downloads de ficheiros e visualizações do Cargodoc. Os
membros mantêm o acesso aos metadados sem obter permissão para
alterar o conteúdo bloqueado. A remoção de um bloqueio manual
deixa qualquer bloqueio do sistema ativo. Uma versão
desbloqueada poderá ainda ser publicada quando outra versão
estiver bloqueada; operações que reescrevem todo o pacote
permanecem bloqueadas.

Consulte [Cargo API](/api/cargo) para obter os pedidos de
bloqueio, os motivos e os códigos de resposta.
