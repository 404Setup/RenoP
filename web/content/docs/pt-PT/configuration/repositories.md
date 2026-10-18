---
title: Repositórios e espelhos
order: 2
category: Configuração
description: Mecanismos de repositório, visibilidade, espelhos upstream, migração e armazenamento S3
---

# Repositórios e espelhos

As definições de repositório são armazenadas na base de dados e
editadas através da gestão de repositório. Na primeira
atualização, RenoP importa `repositories.yaml` (ou
`RENOP_REPOSITORIES` ) apenas se não existir nenhum instantâneo
da base de dados e, em seguida, arquiva a origem como
`repositories.yaml.migrated.<id>` . A entrada inválida
interrompe o arranque sem substituir a fonte. Um instantâneo de
base de dados existente ganha sempre, incluindo um conjunto de
repositórios vazio. As novas instalações deixam o repositório
vazio e não criam um ficheiro YAML. Faça cópias de segurança da
base de dados e proteja o ficheiro arquivado, que pode conter
credenciais S3 e espelho. Um nome de repositório é um slug
imutável em letras minúsculas e o primeiro segmento de URL.

As novas instalações começam com uma lista de repositórios
vazia. Crie repositórios explicitamente na página de
administração; instantâneos de bases de dados existentes e
importações legadas únicas mantêm os seus repositórios
configurados.

## Exemplo de migração herdada

```yaml
repositories:
  releases:
    name: releases
    format: maven
    visibility: PUBLIC
    allow_redeployment: false
    require_gpg_signature: true
    publication_review: every_version
    download_statistics: true
    mirrors: []
  crates:
    name: crates
    format: cargo
    visibility: PUBLIC
    mirrors: []
  containers:
    name: containers
    format: docker
    visibility: PRIVATE
    allow_redeployment: false
    mirrors: []
```

## Campos do repositório

| Campo                   | Padrão              | Descrição                                                                                                                 |
|:------------------------|:--------------------|:--------------------------------------------------------------------------------------------------------------------------|
| `name`                  | Obrigatório         | Slug de repositório imutável e prefixo URL                                                                                |
| `format`                | `maven`             | `maven`, `maven-classic`, `files`, `npm`, `cargo`, `docker`, `conan`, `conda`, `conda-native`, `apk`, `apt`, `rpm`, `yum` |
| `visibility`            | `PUBLIC`            | `PUBLIC`, `HIDDEN` ou `PRIVATE`                                                                                           |
| `allow_redeployment`    | `false`             | reimplantação ou substituição da versão Maven em ficheiros/Docker, quando suportado                                       |
| `require_gpg_signature` | `false`             | Exigir validação OpenPGP desanexada para publicação Maven                                                                 |
| `publication_review`    | `off`               | Maven/npm/Cargo/Docker política de revisão: `off`, `new_packages` ou `every_version`                                      |
| `download_statistics`   | Padrão do mecanismo | Activado para Maven/npm/Cargo/Docker; não estruturado `files` aceita                                                      |
| `mirrors`               | `[]`                | Definições upstream ordenadas                                                                                             |
| `s3`                    | omitido             | Armazenamento compatível com S3 específico do repositório                                                                 |

Para npm e Docker, `new_packages` revê o pedido de criação
explícita antes de reservar o nome; `every_version` analisa
também todas as versões ou manifestos posteriores. Maven e Cargo
não têm uma etapa de criação de pacotes vazios, pelo que a sua
política `new_packages` analisa a primeira publicação. As
importações espelhadas ignoram a revisão para cada mecanismo.

`maven-classic` apenas altera o layout do frontend e mantém as
regras de publicação Maven. `files` não está estruturado e não
gera checksums, ficheiros POM ou validação de assinatura. Os
repositórios Maven podem migrar para `files` e voltar sem mover
objetos; voltar para Maven reconstrói o catálogo e restaura a
política Maven guardada. A migração preserva a troca eficaz de
estatísticas de download do repositório.

Uploads e downloads espelhados em repositórios `files` preservam
ficheiros vizinhos mesmo quando os caminhos contêm `SNAPSHOT` ou
os nomes terminam em `.md5` , `.asc` ou `-javadoc.jar` . A
limpeza da versão Maven e a extração Javadoc aplicam-se apenas a
Maven.

A revisão da publicação suporta Maven, npm, Cargo, Docker e
recursos nativos geridos. Maven força de revisão
`allow_redeployment` para `false` ; O npm mantém a sua versão
imutável e a transação dist-tag. Os ficheiros locais permanecem
ocultos até que um moderador do repositório ou administrador do
sistema os aprove, e o conteúdo do espelho nunca é revisto. As
revisões pendentes impedem a reconfiguração, eliminação ou
migração do motor do repositório.

Um repositório `npm` requer reserva de pacotes antes da
publicação, armazena versões semânticas imutáveis e dist-tags,
suporta pacotes privados com âmbito e equipas L0-L4 e pode
espelhar nomes exatos de pacotes ou padrões `@scope/*` .

### Visibilidade

- **PÚBLICO**: são permitidas leituras e descobertas anónimas.
- **HIDDEN**: Os catálogos anónimos e sem privilégios omitem o repositório e as associações de perfis permanecem não
  listadas.
  Os gestores e visualizadores com permissão explícita do navegador do repositório podem descobri-lo. Os caminhos exatos
  dos ficheiros conhecidos permanecem
  legível.
- **PRIVATE**: as leituras, listagens e escritas requerem autorização explícita. As imagens privadas Docker também
  impõem
  associação L0-L4 ao nível da imagem.

## Espelhos upstream

Quando um objeto local está em falta, RenoP pode transmiti-lo a
partir de um espelho habilitado ordenado. As pesquisas
bem-sucedidas podem persistir sem armazenar todo o corpo em
buffer. Cargo e Docker impedem a criação local quando existe um
nome upstream aplicável.

```yaml
mirrors:
  - name: "central"
    url: "https://repo1.maven.org/maven2"
    persist: true
    cache_ttl_secs: 86400
    negative_cache: true
    timeout_secs: 30
    proxy: ""
    allow_artifacts: []
    deny_artifacts: []
```

| Campo             | Padrão      | Descrição                                                       |
|:------------------|:------------|:----------------------------------------------------------------|
| `name`            | Obrigatório | Nome de espelho único no repositório                            |
| `url`             | Obrigatório | URL base ascendente                                             |
| `persist`         | `true`      | Armazene as respostas bem-sucedidas no backend do repositório   |
| `cache_ttl_secs`  | `86400`     | Tempo de vida do cache positivo                                 |
| `negative_cache`  | `true`      | Cache com suporte para falhas upstream                          |
| `timeout_secs`    | `30`        | Tempo limite upstream por pedido                                |
| `proxy`           | `""`        | Rota global; `direct`; ou um proxy com um nome exato            |
| `allow_artifacts` | `[]`        | Regras de permissão com reconhecimento de formato               |
| `deny_artifacts`  | `[]`        | Regras de negação com reconhecimento de formato; negar vitórias |

Credenciais de espelhamento, quando necessário, utilize os
campos de autorização estruturados. Não incorpore segredos em
`url` .

## Armazenamento compatível com S3

Cada repositório pode utilizar o Disk ou um back-end
independente compatível com o S3. A alteração do armazenamento
ou mecanismo é serializada com uploads ativos, exclusões,
confirmações de GPG e gravações espelhadas pelo portão do
repositório.

```yaml
s3:
  enabled: true
  endpoint: "https://s3.us-east-1.amazonaws.com"
  bucket: "my-renop-bucket"
  key_prefix: "releases/"
  region: "us-east-1"
  access_key_id: "YOUR_ACCESS_KEY"
  secret_access_key: "YOUR_SECRET_KEY"
  force_path_style: false
  redirect_downloads: false
```

`force_path_style` é comummente exigido pelo MinIO. Com
`redirect_downloads: true` , RenoP autoriza o pedido e devolve
um redireccionamento pré-assinado de curta duração; caso
contrário, transmite o objeto através do servidor.

`capacity_limit_bytes` é o limite de bytes instalados por
repositório; `0` significa ilimitado. A UI edita em MiB. O Disk
e o S3 confirmam artefactos de contagem, somas de verificação
geradas, objetos de revisão pendente e conteúdo de espelho
armazenado em cache, excluindo cópias temporárias de teste. A
capacidade é reservada antes dos commits para que os uploads
simultâneos partilhem o mesmo limite. O excesso de escrita
retorna `507` com `repository_capacity_exceeded` ; uma resposta
de espelho válida pode ainda ser transmitida sem ser armazenada
em cache. Os ficheiros existentes permanecem legíveis quando o
limite é reduzido abaixo da utilização. Após alterações no
armazenamento fora de banda, reconstrua o índice ou reinicie
para voltar a medir a utilização. A omissão do campo opcional
preserva o limite existente para os clientes mais antigos.

## Repositórios de pacotes nativos

Conan suporta receitas e revisões binárias através do cliente
nativo. Conda e Conda nativos aceitam pacotes `.conda` e
`.tar.bz2` em diretórios de plataforma como `noarch/` e geram
`repodata.json` . O APK gera `APKINDEX.tar.gz` ao lado de
pacotes em diretórios de arquitetura como `x86_64/` . O apt
aceita ficheiros `.deb` , gera `Packages` , `Packages.gz` e
`dists/<suite>/Release` e mapeia `pool/<component>/` para esse
componente. rpm/yum gera `repodata/repomd.xml` e os seus
metadados referenciados.

Reserve cada recurso nativo alojado no navegador do repositório
antes de fazer o upload. As identidades de recursos provêm de
metadados de pacote ou referências de receita Conan e não
requerem um prefixo de equipa global. L0 lê, L1 publica, L2
substitui ou elimina versões, L3 gere as definições e os membros
e L4 detém a funcionalidade. Pelo menos um proprietário L4 deve
permanecer. A permissão de escrita do repositório por si só não
concede acesso a outro recurso. Os repositórios espelho nativos
permanecem apenas pull.

`new_packages` revê a primeira publicação após reserva;
`every_version` revê cada versão nativa ou revisão Conan. As
assinaturas incompletas e as revisões pendentes ficam fora dos
downloads e dos índices gerados, incluindo após o reinício. O
APK requer uma chave de editor RSA PEM e uma assinatura nativa
válida que cubra o controlo e a carga útil; O RPM requer uma
assinatura fiável OpenPGP cobrindo a carga diretamente ou
através de um resumo da carga útil assinado. Configure a chave
pública nas definições de recursos. O APT utiliza índices de
repositório assinados em vez de uma assinatura separada para
cada `.deb` ; Conda utiliza os seus hashes de pacotes nativos e
não tem qualquer requisito extra de upload `.asc` .

Os novos carregamentos não podem substituir índices de
repositório gerados. Os metadados legados existentes são
preservados até que um administrador os remova. Uma indexação
automática está limitada a 10.000 pacotes; divida coleções
maiores em repositórios ou subdiretórios nativos. Os
carregamentos de pacotes estão limitados a 8 GiB, com um máximo
de 256 ficheiros não publicados por recurso e 16.384 na
instância. Os artefactos não catalogados existentes permanecem
legíveis; um administrador deve lidar com eles antes que um
carregamento gerido conflituante possa substituí-los.

Os metadados APK, apt e rpm gerados são assinados com chaves
persistentes independentes na base de dados de configurações
privadas. As chaves públicas são servidas em `renop.rsa.pub` ,
`renop.asc` e `repodata/repomd.xml.key` , respetivamente. apt
também cumpre `InRelease` e `Release.gpg` ; rpm serve
`repomd.xml.asc` . Importe a chave antes de utilizar os comandos
do cliente apresentados no navegador do repositório. As
assinaturas dos pacotes rpm ainda pertencem aos seus editores e
requerem as chaves do editor correspondentes.

Conan requer o seu manifesto oficial de extensão de assinatura e
uma assinatura OpenPGP. Instale `scripts/conan/sign.py` em
`<CONAN_HOME>/extensions/plugins/sign/sign.py` , registe a chave
pública no recurso e defina `RENOP_CONAN_GPG_KEY` para a
impressão digital da chave privada e `RENOP_CONAN_GPG_KEYRING`
para um chaveiro público fiável e protegido para `gpgv` . Os
carregamentos permanecem ocultos até que todos os ficheiros de
manifesto e de assinatura cheguem. Novas tentativas idênticas em
bytes de ficheiros Conan publicados são idempotentes.

```sh
conan cache sign "PACKAGE/*"
conan upload "PACKAGE/*" --remote "REPOSITORY" --confirm
```

## Conteúdo do ficheiro partilhado

Os ficheiros de disco idêntico partilham conteúdos imutáveis
através de ligações físicas, mantendo os seus caminhos lógicos.
As gravações substituem um ficheiro atomicamente e a eliminação
de um caminho preserva outras referências. Uma tarefa em segundo
plano verifica os ficheiros existentes em lotes, ignora os
repositórios ocupados e faz uma pausa entre lotes. Índices
mutáveis, ficheiros temporários e caches de espelho de disco
expirados mantêm ficheiros independentes.

As cargas S3 de pelo menos 64 KiB utilizam referências lógicas
para conteúdo partilhado; os objetos mais pequenos permanecem
objetos diretos. Os hashes e as referências são persistidos no
índice de ficheiro privado. Os registos conhecidos evitam
sondagens repetidas de metadados. Os objetos legados sem um hash
fidedigno são deixados intactos até que um upload comum ou
download completo através de RenoP forneça um; a desduplicação
em segundo plano não os descarrega apenas para comparar o
conteúdo. A reconstrução do índice pode utilizar páginas LIST e
verificar metadados de referência em falta uma vez. A recolha
regular processa a fila de recuperação indexada em vez de
verificar repetidamente o bucket.

Um backup S3 completo inclui o namespace privado
`.renop-content-v1` juntamente com os objetos do repositório e o
índice privado. As implementações independentes RenoP devem
utilizar prefixos de chave separados. Os conteúdos não
referenciados são recuperados após um período de carência. A
capacidade do repositório e a contabilização de downloads
continuam a utilizar tamanhos de ficheiro lógicos,
independentemente da partilha física.
