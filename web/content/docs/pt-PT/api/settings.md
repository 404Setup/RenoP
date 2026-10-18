---
title: API de definições
order: 8
category: Referência API
description: Configurações de serviço baseadas em domínio, gestão de repositórios e recriações de índices
---

# API de definições

Todas as rotas de configurações requerem uma conta de
administrador ou um token API com `admin:settings` ou
`admin:repositories` , conforme a operação. As respostas
utilizam protobuf onde definido em `proto/api/v1/api.proto` .

## Descubra domínios de configuração

- **Caminho**: `GET /api/settings/domains`
- **Resposta**: Nomes de domínio estáveis atualmente suportados pelo servidor, incluindo `server`, `proxy`, `storage`,
  `updater` e `frontend`.

## Páginas de definições no browser

A interface de definições disponibiliza uma página separada para
cada um dos 13 domínios anunciados. A navegação na área de
trabalho lista as secções junto ao formulário; ecrãs mais
pequenos usam um seletor de secção. Os controlos anterior e
seguinte seguem as mesmas páginas ordenadas. Abrir uma página
procura apenas a sua configuração, em vez de procurar todas as
definições de serviço.

Cada página mantém o seu rascunho não guardado enquanto se move
entre secções ou altera o idioma. Guardar atualiza apenas a
página ativa e impede temporariamente a edição ou troca de
páginas. Os salvamentos com falha retêm o rascunho; descartar
recarrega essa página após a confirmação. As alterações
pendentes são marcadas na navegação. O recarregamento/fecho do
browser avisa sobre alterações não guardadas, mas os rascunhos
são mantidos apenas na memória e são apagados no logout ou na
alteração da conta. As credenciais de escrita apenas armazenadas
permanecem ocultas e os segredos introduzidos são apagados de um
rascunho após um guardar bem-sucedido.

O GPG continua a fazer parte da configuração do serviço. Limites
de pessoal global, quotas de publicação, registo, cache, correio
eletrónico, fornecedores OAuth e segurança de domínio de
publicação têm páginas separadas. As configurações legais e
unificadas OAuth utilizam o binário protobuf; outras páginas
mantêm os seus formatos documentados. Os rótulos e as dicas
permanecem associados aos controlos e a navegação move o foco
para o cabeçalho da página.

As secções selecionadas, os marcadores não guardados e o texto
silenciado utilizam as cores do tema partilhado nos modos claro
e escuro.

## Ler e atualizar um domínio

- **Ler**: `GET /api/settings/domain/:name`
- **Atualização**: `PUT /api/settings/domain/:name`
- **Comportamento**: O esquema de pedido e resposta depende de `:name`. Os campos desconhecidos e os valores inválidos
  são rejeitados.
  As alterações de host, porta, TLS, base de dados e tempo de execução selecionado podem exigir a reinicialização do
  serviço.

**Login de terceiros**: `GET /api/settings/oauth-providers`
retorna binário protobuf `OAuthSettings` com a entrada GitHub
integrada, clientes editados e predefinições.
`PUT /api/settings/oauth-providers` requer
`replace_providers: true` e uma lista `providers` , guardando
ambos os grupos atomicamente dentro de 128 KiB. São suportados
até 12 outros clientes mais GitHub. A omissão de GitHub
preserva-o; desative a sua entrada e utilize
`clear_client_secret` para remover as credenciais. Uma lista
vazia remove apenas outros clientes. `revocation_secret` é
apenas de gravação; blank retém-no para o mesmo cliente e
`clear_revocation_secret` apaga-o. Os endpoints de
compatibilidade `GET /api/settings/github-oauth` e
`PUT /api/settings/github-oauth` retêm JSON e gerem a mesma
configuração GitHub.

[OAuth](../security/oauth-login.md)

## Definições do repositório

As rotas genéricas `/api/settings/repositories` são as
preferidas. Os alias com prefixo Maven mantêm-se para
compatibilidade.

As alterações do repositório são confirmadas na base de dados
antes de a configuração ativa ser substituída. A eliminação do
último repositório persiste num conjunto vazio nas
reinicializações; o YAML legado é apenas uma fonte de migração
inicial.

### Listar repositórios

- **Caminho**: `GET /api/settings/repositories`
- **Alias**: `GET /api/settings/maven/repositories`

### Criar, atualizar, eliminar ou migrar

- **Criar ou atualizar**: `PUT /api/settings/repositories/:name`
- **Apagar**: `DELETE /api/settings/repositories/:name`
- **Migrar Maven/ficheiros**: `POST /api/settings/repositories/:name/migrate/:target`, em que `:target` é `maven` ou
  `files`. Os objetos armazenados permanecem no lugar enquanto o catálogo Maven é reconstruído quando regressa a Maven.

## Reconstruir o índice de pesquisa

- **Caminho**: `POST /api/settings/index/rebuild`
- **Comportamento**: Envia uma reconstrução em segundo plano unida. Uma reconstrução simultânea não é iniciada duas
  vezes.

## Reserva de domínio de publicação

`GET /api/settings/maven-domains` e
`PUT /api/settings/maven-domains` utilizam JSON. A descoberta
inclui `maven_domains` . O padrão é:

```json
{"release_value":2,"release_unit":"year"}
```

`release_value` é um número inteiro de 1 a 100. `release_unit`
aceita `month` ou `year` , utilizando a aritmética do calendário
UTC. A base de dados de definições armazena os mesmos campos em
`maven_domains` . Uma alteração guardada aplica-se a bloqueios
de segurança recém-criados sem alterar as datas de lançamento
existentes ou o período de fecho voluntário separado de 31 dias.
Consulte [Maven integridade do domínio](maven.md) .

[Documentos legais e opções de cookies](../configuration/legal.md)

A navegação de definições, editores de fornecedores e campos
dependentes utilizam transições canceláveis e respeitam o
movimento reduzido. As listas vazias de fornecedores/contas
utilizam o estilo de aviso partilhado. Os menus suspensos
fechados não mantêm os seus menus de opções ou de ouvintes de
documentos ativos; abrir um menu suspenso cria-os sob pedido.

Fluxo de ativos incorporados do executável. RenoP armazena em
cache o seu tipo de conteúdo, comprimento e ETag sem reter outra
cópia de cada pacote e variante de compressão no heap Go. A
negociação pré-comprimida e os pedidos condicionais permanecem
suportados.

[Verificação de segurança](../security/captcha.md)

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

Os documentos jurídicos são editados no Frontend e guardados
atomicamente com a marca; omitido `legal` preserva os documentos
anteriores. Os controlos de índice estão em Armazenamento. Os
pontos finais legais e de índice de compatibilidade continuam
disponíveis. As definições do servidor expõem IP/porta do
listener, TLS, base de dados e controlos de desempenho;
alterações no listener e na base de dados exigem
reinicialização.
