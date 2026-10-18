---
title: Docker / API do Registo OCI v2
order: 6
category: Referência API
description: OCI Distribution Spec v2 e Docker Terminais API do Registo v2
---

# Docker / API do registo OCI v2

RenoP implementa as especificações OCI Distribution Spec v2 e
Docker Registry v2.

As imagens de contentores são recursos explícitos. Crie uma
imagem com `POST /api/docker/repositories/:repo/images` ou a
página do repositório antes de solicitar as credenciais de push.
O blob do registo e os pontos finais do manifesto nunca criam
uma imagem como efeito colateral. A criação pode marcar uma
imagem como privada; imagens privadas são omitidas de catálogos
não autorizados e requerem uma associação explícita de imagem
L0-L4 ou acesso de administrador para manifestos e blobs
referenciados. A criação de imagem retorna `409 Conflict` quando
o nome normalizado já é utilizado localmente ou por um espelho
upstream ativado aplicável. Retorna `503 Service Unavailable` em
vez de reivindicar o nome quando uma verificação upstream é
inconclusiva.

Os endpoints de gestão do browser mantêm um corpo de erro de
texto simples legível e também devolvem `X-Renop-Error-Code`
para uma manipulação programática estável. O frontend RenoP
mapeia este código através da sua localidade ativa em vez de
apresentar o texto em bruto do servidor. Os terminais de
distribuição do OCI continuam a utilizar a resposta estruturada
definida pela especificação `errors` .

As páginas de imagem fornecem um README Markdown ao nível do
pacote. Um membro ou administrador da imagem L3/L4 atualiza-a
com `PUT /api/docker/repositories/{repo}/images?image={name}` .
O valor JSON `description` está limitado a 512 KiB e é
renderizado através do elemento partilhado e da lista de
permissões de URL.

## Verificação da versão

- **Caminho**: `GET /v2/` ou `HEAD /v2/`
- **Resposta**:
    - `200 OK` com cabeçalho `Docker-Distribution-API-Version: registry/2.0`
    - `401 Unauthorized` com `Www-Authenticate: Bearer realm="http://.../v2/token",service="renop"` ao autenticar
      é necessário.

---

## Bearer Autenticação de token

- **Caminho**: `GET /v2/token` ou `GET /v2/auth`
- **Descrição**: Troca Basic Credenciais de autenticação por um token temporário Docker Bearer. Um token API deve
  incluir
  `repository:read` para pull, `repository:publish` para push e `repository:delete` para manifesto/blob publicado
  exclusão; a visibilidade da imagem e a associação L0-L4 são verificadas independentemente antes de cada ação
  solicitada ser concedida.

---

## Catálogo e tags

### Listar repositórios

- **Caminho**: `GET /v2/_catalog`
- **Resposta (JSON)**: `{"repositories": ["my-org/my-app"]}`

### Listar tags

- **Caminho**: `GET /v2/:name/tags/list`
- **Resposta (JSON)**: `{"name": "my-org/my-app", "tags": ["latest", "1.0.0"]}`

---

## Operações de manifesto

- **Pesquisar manifesto**: `GET /v2/:name/manifests/:reference`
- **Carregar Manifesto**: `PUT /v2/:name/manifests/:reference` (imagem pré-criada e L1 ou superior necessária)
- **Apagar Manifesto**: `DELETE /v2/:name/manifests/:reference`

O JSON do manifesto está limitado a 4 MiB. O mesmo limite
aplica-se a carregamentos locais, respostas espelhadas e objetos
Disk/S3 persistentes; o conteúdo sobredimensionado é rejeitado
antes da análise ou do armazenamento em cache. O resumo SHA-256
declarado também deve corresponder aos bytes JSON exatos antes
da persistência ou entrega.

Os manifestos requerem `schemaVersion: 2` , um descritor
`config` e uma matriz `layers` ; índices requerem uma matriz
`manifests` . Cada descritor requer um tipo de suporte, um
tamanho de byte não negativo e um resumo canónico SHA-256. As
matrizes vazias são válidas e as configurações desconhecidas ou
os tipos de suporte de camada permanecem opacos. Os descritores
opcionais `subject` utilizam as mesmas verificações; Os
artefactos de configuração vazia do OCI também requerem
`artifactType` . Os valores `Content-Type` específicos do
manifesto devem estar de acordo com o corpo; parâmetros charset
são suportados. Os manifestos inválidos são rejeitados antes da
admissão da quota, armazenamento ou revisão da publicação.

Os blobs referenciados devem existir no armazenamento e na base
de dados, pertencer à imagem de destino e corresponder aos
tamanhos de bytes declarados. Os filhos do índice já devem estar
publicados nessa imagem; o seu JSON armazenado, os tipos de
suporte, os tamanhos e os resumos devem concordar. As
referências aninhadas são verificadas com uma profundidade
máxima de 32 e um orçamento de 64 MiB para JSON de manifesto
exclusivo. As mesmas verificações são novamente executadas ao
aprovar uma revisão de publicação. Conteúdo em falta retorna
`MANIFEST_BLOB_UNKNOWN` ; metadados inconsistentes retornam
`MANIFEST_INVALID` , ambos com HTTP 400. Uma falha na aprovação
deixa a revisão pendente. Um `subject` válido pode fazer
referência a um manifesto que ainda não foi carregado. Cada
validação admite um máximo de 100.000 referências exclusivas de
blob e manifesto.

As montagens de blob requerem permissão de leitura em direto
para a imagem de origem e o âmbito/destinos de leitura de origem
da credencial. Docker tokens ao portador também devem conceder
fonte `pull` ; uma concessão push apenas de destino não pode
montar dados de origem. A autoridade de leitura do token API é
novamente verificada em relação às definições atuais. Uma
montagem devolve 201 apenas quando o blob existe no
armazenamento de destino com metadados correspondentes. Em
repositórios de armazenamento separados, um blob de destino em
falta devolve 202 com uma sessão de carregamento normal em vez
de criar uma referência sem cópia de segurança. As
inconsistências de armazenamento de origem ou de destino falham.

---

## Operações da camada blob

- **Verificar Blob**: `HEAD /v2/:name/blobs/:digest`
- **Download Blob**: `GET /v2/:name/blobs/:digest`
- **Iniciar upload**: `POST /v2/:name/blobs/uploads/` (suporta `?mount=<digest>&from=<other_repo>`)
- **Anexar peça**: `PATCH /v2/:name/blobs/uploads/:uuid`
- **Confirmar upload**: `PUT /v2/:name/blobs/uploads/:uuid?digest=sha256:...`

## Bloqueios de recursos

Os administradores e moderadores de repositórios utilizam
`PUT /api/docker/repositories/{repo}/locks?image={name}` para
definir um bloqueio manual e
`DELETE /api/docker/repositories/{repo}/locks?image={name}` para
o remover. Ambas as operações requerem um cookie de sessão atual
do browser. Os tokens API não podem gerir bloqueios. O pedido
identifica um resumo de manifesto imutável existente; um
`version` vazio bloqueia a imagem inteira.

```json
{"version":"sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef","mode":"read","reason":"trojan"}
```

Os modos são `write` e `read` . Os motivos públicos são `hold` ,
`prohibited` , `expired` , `trojan` , `abuse` , `dmca` , `reup`
, `squatting` e `quality` . Os bloqueios de leitura também
congelam as gravações: apenas os administradores, moderadores de
repositórios, proprietários e colaboradores (incluindo L0) podem
inspecionar metadados, e todos têm negados os downloads e as
montagens de camadas/configuração dessa imagem. Catálogos,
pesquisas, páginas de etiquetas, perfis e recursos de equipa
aplicam as mesmas regras de visibilidade.

Os bloqueios de resumo cobrem todos os alias de tags e os
manifestos filho referenciados e blobs de um índice
multiarquitetura. As referências capturadas sobrevivem à
reinicialização e permanecem até que o bloqueio de origem seja
removido. As respostas de inspeção expõem os campos públicos
`locks` , `inherited` , `moderator` , `member` e
`version_locked` sem identidades de operador. A remoção de um
bloqueio manual preserva o sistema e as restrições herdadas. O
processamento de bloqueio está limitado a 8.192 resumos e 64 MiB
de metadados de manifesto; gráficos de referência inválidos ou
sobredimensionados devolvem `400` sem alterar o bloqueio
anterior.

As mutações bloqueadas retornam `423` com
`X-Renop-Error-Code: resource_locked` , incluindo reatribuição
de etiquetas, aprovação de publicações, alterações de pessoal
sob um bloqueio de imagem e eliminação ou descontinuação de
imagem completa quando qualquer versão é bloqueada. A eliminação
e substituição de blob partilhado também verificam bloqueios
noutras imagens no repositório. O conteúdo espelhado congelado
não é atualizado ou substituído.
