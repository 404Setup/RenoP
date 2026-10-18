---
title: API de registo npm
order: 7
category: Referência API
description: metadados do pacote npm, publicação, tarballs, dist-tags, equipas e endpoints de gestão
---

# API de registo npm

Cada repositório com o formato `npm` expõe um registo JSON
compatível com npm abaixo de `/{repo}/` . Os nomes dos pacotes
devem ser reservados através da API de gestão ou da interface
web antes da primeira publicação.

## Descoberta e identidade do registo

- **Disponibilidade**: `GET /{repo}/-/ping`
- **Conta à ordem**: `GET /{repo}/-/whoami`
- **Pesquisa**: `GET /{repo}/-/v1/search?text={query}&size={limit}&from={offset}`

As falhas de registo utilizam JSON com campos `error` e `reason`
estáveis:

```json
{
  "error": "not_found",
  "reason": "npm package was not found"
}
```

## Metadados de pacotes e tarballs

- **Pacote completo ou abreviado**: `GET /{repo}/{package}`
- **Tarball**: `GET /{repo}/{package}/-/{name}-{version}.tgz`
- **Publicar ou editar metadados**: `PUT /{repo}/{package}`

Os nomes de pacotes com âmbito definido podem ser codificados
como um parâmetro de caminho, como por exemplo
`%40example%2Flibrary` . As respostas do pacote suportam os
validadores ETag e Last-Modified. Os clientes que solicitam
`application/vnd.npm.install-v1+json` recebem metadados
abreviados limitados. As respostas privadas desativam a cache
partilhada.

Um documento de publicação pode conter uma versão semântica e um
anexo tarball base64. O corpo JSON está limitado a 96 MiB, o
tarball comprimido a 64 MiB, o conteúdo descomprimido a 512 MiB,
as entradas de ficheiro a 100.000 e `package.json` a 2 MiB. Um
pacote retém um máximo de 5.000 registos de versão e 4 MiB de
metadados de versão armazenados agregados. O servidor transmite
bytes de ficheiro descodificados para teste e nunca publica um
tarball parcialmente validado.

## Dist-tags e ciclo de vida

- **Listar tags**: `GET /{repo}/-/package/{package}/dist-tags`
- **Definir uma etiqueta**: `PUT /{repo}/-/package/{package}/dist-tags/{tag}`
- **Apagar uma etiqueta**: `DELETE /{repo}/-/package/{package}/dist-tags/{tag}`
- **Atualização ou cancelamento da publicação de metadados com reconhecimento de revisão**:
  `PUT /{repo}/{package}/-rev/{revision}`
- **Exclusão de pacote com reconhecimento de revisão**: `DELETE /{repo}/{package}/-rev/{revision}`

As versões são imutáveis. O cancelamento da publicação e a
eliminação criam marcas para eliminação, pelo que uma versão
semântica publicada não pode ser reutilizada. Os conflitos de
revisão retornam `409 Conflict` e exigem que o cliente vá buscar
o pacote atual.

## API de gestão do browser

Os endpoints de gestão da mesma origem utilizam JSON e devolvem
um cabeçalho estável `X-Renop-Error-Code` em caso de falha.

- `GET /api/npm/repositories/{repo}/packages`
- `POST /api/npm/repositories/{repo}/packages`
- `PUT /api/npm/repositories/{repo}/packages?package={package}`
- `DELETE /api/npm/repositories/{repo}/packages?package={package}`
- `DELETE /api/npm/repositories/{repo}/versions?package={package}&version={version}`
- `GET /api/npm/repositories/{repo}/owners?package={package}`
- `POST /api/npm/repositories/{repo}/owners?package={package}`
- `PUT /api/npm/repositories/{repo}/owners/{user}?package={package}`
- `DELETE /api/npm/repositories/{repo}/owners/{user}?package={package}`
- `GET /api/npm/repositories/{repo}/users/search?package={package}&q={query}`
- `POST /api/npm/repositories/{repo}/invitations/{id}/{accept|reject}`

As respostas do catálogo estão paginadas com `limit` de 1 a 100
e um `offset` limitado. Os pacotes privados são omitidos, a
menos que o chamador seja membro do pacote ou tenha acesso de
administrador. Os detalhes da equipa são devolvidos apenas para
membros e administradores L3/L4.

A resposta de detalhe do pacote inclui README limitado, autor,
contribuidor, mantenedor, licença, tempo de execução,
palavra-chave e metadados de ligação do projeto da versão
publicada selecionada. O browser renderiza o README Markdown
através de um elemento e de uma lista de permissões de URL; O
HTML controlado por pacote e os links inseguros nunca são
ativados.

## Autenticação e autorização

Os clientes npm podem utilizar a autenticação Basic com um token
API como palavra-passe ou um token API como `_authToken` . As
palavras-passe das contas não são aceites por Basic. Bearer Os
escopos do token API são cruzados com as permissões atuais da
conta e repositório exato opcional, pacote ou destinos de
equipa. A publicação requer ainda um pacote existente e L1 ou
superior; metadados de pacote e cancelamento de publicação
precisam de L2, as mudanças de equipa precisam de L3 e a
propriedade ou eliminação de pacotes precisam de L4.

## Bloqueios de recursos

Os administradores e moderadores do repositório gerem os
bloqueios com um cookie de sessão atual do browser:

- `PUT /api/npm/repositories/{repo}/locks?package={package}`
- `DELETE /api/npm/repositories/{repo}/locks?package={package}`

```json
{"version":"1.2.3","mode":"read","reason":"trojan"}
```

Omita `version` ou utilize `""` para direcionar o pacote. Os
modos são `write` e `read` . Os motivos públicos localizados são
`hold` , `prohibited` , `expired` , `trojan` , `abuse` , `dmca`
, `reup` , `squatting` e `quality` . O DELETE aceita
`{"version":"1.2.3"}` e remove apenas este bloqueio manual. Os
bloqueios do sistema permanecem independentes. Os tokens API não
podem gerir bloqueios. Os detalhes do pacote e da versão expõem
os registos públicos `locks` .

Ambos os modos congelam as alterações. Os bloqueios de leitura
também restringem os metadados a administradores, moderadores de
repositórios, proprietários e colaboradores, incluindo L0 e
membros ligados da equipa global. Os downloads de ficheiros são
negados a todos. Outros visualizadores não podem ver versões
restritas ou as suas etiquetas em pacotes completos ou
abreviados, resultados de pesquisa, perfis ou recursos de
equipa. Os metadados filtrados desativam a cache e nunca
devolvem um obsoleto `304` .

Os bloqueios de versão também congelam as alterações associadas
à etiqueta dist e evitam o arquivamento de todo o pacote, a
descontinuação permanente e a eliminação. Os pacotes completos
podem repetir metadados bloqueados inalterados. Outras versões
podem ser publicadas com tags que não movem a tag de uma versão
bloqueada. Qualquer bloqueio congela a substituição do pacote
upstream; os tarballs em cache afetados não expiram nem são
recarregados. Os repositórios bloqueados não podem ser
reconfigurados ou eliminados.

Mutações negadas retornam `423` com
`X-Renop-Error-Code: resource_locked` ; leituras negadas
retornam `404` .
