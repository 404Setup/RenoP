---
title: Cargo API de registo
order: 5
category: Referência API
description: Cargo Endpoints de índice esparso, publicação de caixas, download e extração
---

# Cargo API de registo

RenoP implementa as especificações de registo e índice esparso
Cargo.

## Configuração de índice esparso (`config.json`)

- **Caminho**: `GET /{repo}/config.json` ou `GET /{repo}/index/config.json`
- **Descrição**: lido por Cargo na ligação inicial do registo para descobrir terminais.

### Resposta (JSON)

```json
{
  "dl": "http://localhost:3000/{repo}/api/v1/crates",
  "api": "http://localhost:3000/{repo}",
  "auth-required": false
}
```

---

## Metadados de índice esparso

- **Caminho**: `GET /{repo}/index/{prefix}/{crate_name}`
- **Descrição**: Retorna metadados de caixa JSON delimitados por linha seguindo as regras padrão de fragmentação de
  índice Cargo.

---

## Publicar caixa

- **Caminho**: `PUT /{repo}/api/v1/crates/new`
- **Autenticação**: Token necessário (`Authorization: <token>`)
- **Body**: comprimento JSON little-endian de 4 bytes, metadados JSON, comprimento de ficheiro little-endian de 4 bytes
  e, em seguida, a carga binária `.crate`.
- **Conflitos de nomes**: uma primeira publicação retorna `409 Conflict` quando o nome normalizado existe localmente ou
  num
  espelho habilitado aplicável. Uma verificação upstream inconclusiva retorna `503 Service Unavailable`.

Para publicações locais, RenoP lê a declaração `package.readme`
do `Cargo.toml` validado e extrai esse ficheiro do ficheiro sem
armazenar a caixa em buffer. As respostas detalhadas do pacote
expõem um máximo de 512 KiB de Markdown, que o browser renderiza
através do elemento partilhado e da lista de permissões de URL.
As páginas de catálogo e de pesquisa não transportam corpos
README.

---

## Caixa de download

- **Caminho**: `GET /{repo}/api/v1/crates/{crate_name}/{version}/download`
- **Resposta**: `.crate` ficheiro binário (`application/x-tar`).

---

## Arranque e desarranque

- **Arranque**: `DELETE /{repo}/api/v1/crates/{crate_name}/{version}/yank`
- **Desarrancar**: `PUT /{repo}/api/v1/crates/{crate_name}/{version}/unyank`
- **Autenticação**: Proprietário ou administrador da caixa

## Bloqueios de recursos

Os administradores e moderadores deste repositório utilizam
`PUT /{repo}/api/v1/crates/{crate_name}/locks` com um cookie de
sessão do browser ativo. Os tokens API e as credenciais de
pacote não podem gerir bloqueios.

```json
{"version":"1.2.3","mode":"read","reason":"trojan"}
```

Omita `version` ou utilize `""` para bloquear o pacote. Os modos
são `write` e `read` . Os motivos públicos localizados são
`hold` , `prohibited` , `expired` , `trojan` , `abuse` , `dmca`
, `reup` , `squatting` e `quality` . As alterações bem-sucedidas
retornam `{"ok":true}` . Para remover o bloqueio manual exato,
envie `DELETE /{repo}/api/v1/crates/{crate_name}/locks` com
`{"version":"1.2.3"}` .

Os bloqueios de escrita congelam as mutações e atualizações
upstream, mantendo disponíveis os downloads armazenados. Os
bloqueios de leitura também bloqueiam todos os downloads de
ficheiros e a visualização de documentação, incluindo para a
equipa. Os metadados permanecem visíveis para administradores,
moderadores de repositórios, proprietários e colaboradores,
incluindo membros L0 e membros vinculados da equipa global.
Outros visualizadores não conseguem ver o pacote ou a versão
bloqueada em metadados, índices esparsos, pesquisas, perfis ou
listas de recursos de pessoal.

Os metadados de pacote e de versão expõem os registos públicos
`locks` com `mode` , `reason` , `source` e `locked_at` . Os
bloqueios de sistema e manuais são independentes; a remoção de
um bloqueio manual preserva as restrições do sistema. As
mutações retornam `423` com
`X-Renop-Error-Code: resource_locked` ; leituras negadas
retornam `404` . Uma versão bloqueada evita o arquivamento, a
descontinuação e a eliminação de todo o pacote, mas outras
versões podem ainda ser publicadas. A reconfiguração e
eliminação do repositório são bloqueadas enquanto existirem
bloqueios de recursos.
