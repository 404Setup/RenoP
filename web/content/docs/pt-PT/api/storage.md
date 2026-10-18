---
title: API de armazenamento e upload
order: 10
category: Referência API
description: Operações diretas de repositório e carregamentos recuperáveis limitados
---

# API de armazenamento e upload

As rotas de armazenamento direto aplicam-se a Maven, `files` e
repositórios nativos geridos. npm, Cargo e Docker utilizam as
suas APIs de protocolo nativo. Cada mutação é verificada em
relação ao âmbito do token API, à permissão do repositório, ao
formato do repositório e à política de domínio Maven.

## Operações diretas de repositório

O caminho canónico é `/{repo}/{path...}` . As leituras suportam
validadores HTTP e intervalos de bytes. Os repositórios `HIDDEN`
não estão listados, mas os caminhos exatos permanecem legíveis;
Os repositórios `PRIVATE` requerem autorização.

### Download

- **Pedido**: `GET /{repo}/{path}` ou `HEAD /{repo}/{path}`
- Os ficheiros locais em falta podem ser resolvidos através de um espelho ativado e transmitidos para a política de
  cache configurada.

### Enviar

- **Pedido**: `PUT /{repo}/{path}`
- **Auth**: token API com `repository:publish`, mais permissão de escrita/domínio atual; Basic não aceita passwords de
  contas.
- Maven apenas aceita coordenadas e metadados válidos num domínio verificado. `files` aceita caminhos arbitrários
  higienizados
  e suporta a substituição.

### Apagar

- **Pedido**: `DELETE /{repo}/{path}`
- **Auth**: token API com `repository:delete` ou outra credencial permitida, para além da permissão de eliminação atual.

## Uploads recuperáveis em partes

Os uploads em partes utilizam metadados protobuf e partes
binárias em bruto. O servidor detém o destino final, limita o
tamanho da peça e a contagem de sessões e elimina os ficheiros
temporários abandonados.

### Inicializar

- **Caminho**: `POST /api/upload/chunked/`
- **Tipo de conteúdo**: `application/x-protobuf` com binário `ChunkedUploadInitRequest`; O JSON não é aceite.
- `purpose` é `storage` ou `updater`. O armazenamento `path` inclui o nome do repositório.

O exemplo seguinte mostra campos descodificados, não um pedido
JSON. O sucesso retorna binário `ChunkedUploadInitResponse` com
`upload_id` , `chunk_size` , `chunk_count` e `purpose` .

```json
{
  "purpose": "storage",
  "filename": "app-1.0.0.jar",
  "size": 524288000,
  "path": "releases/com/example/app/1.0.0/app-1.0.0.jar",
  "generate_checksums": true,
  "chunk_size": 4194304,
  "gpg_signature_expected": false
}
```

### Carregar uma peça

- **Caminho**: `PUT /api/upload/chunked/{upload_id}/{index}`
- **Tipo de conteúdo**: `application/octet-stream`.
- As peças podem ser executadas em simultâneo. Tentar novamente um índice já aceite é idempotente; uma parte com o
  comprimento errado é
  rejeitado.

### Concluir ou cancelar

- **Concluído**: `POST /api/upload/chunked/{upload_id}/complete`
- **Abortar**: `DELETE /api/upload/chunked/{upload_id}`
- A conclusão é de vencedor único. Verifica cada parte, verifica novamente a autorização e confirma através do portão do
  repositório.

O sucesso retorna binário `ChunkedUploadCompleteResponse` ; o
exemplo seguinte mostra campos descodificados. Abortar retorna
`204 No Content` .

```json
{
  "status": "created",
  "message": "",
  "path": "releases/com/example/app/1.0.0/app-1.0.0.jar",
  "release_id": ""
}
```

Quando Maven requer GPG, a conclusão pode devolver
`202 Accepted` com um `release_id` enquanto a publicação
permanece em quarentena. Para `purpose=updater` , um candidato
verificado devolve `ready_to_restart` sem um caminho de
repositório. Assinaturas ausentes, inválidas, expiradas ou
incompatíveis devolvem `400` com `signature_verification_failed`
e rejeitam o candidato; consulte `UpdateState` em
`GET /api/updater/status` e veja a [API de atualização](./updater.md).

## API de recursos nativos geridos

Estes endpoints JSON gerem os recursos de publicação APK, apt,
Conan, Conda/Conda nativos e rpm/yum. As mutações requerem uma
sessão de cookies do browser. Os clientes de pacotes ainda fazem
o upload para os seus caminhos nativos, com escopos de token de
repositório intersectados com permissões de recursos ativos.

| Operação | Ponto final                                                             | Finalidade                                                                                          |
|----------|-------------------------------------------------------------------------|-----------------------------------------------------------------------------------------------------|
| `GET`    | `/api/native/repositories/{repo}/resources`                             | Listar recursos; `name` seleciona os detalhes, com `limit` 1–100 e `offset` até 10000.              |
| `POST`   | `/api/native/repositories/{repo}/resources`                             | Reserve um recurso alojado com `{"name":"example"}`; requer permissão de publicação do repositório. |
| `PUT`    | `/api/native/repositories/{repo}/resources`                             | Update `name`, `description` e public `signing_key`; requer L3.                                     |
| `DELETE` | `/api/native/repositories/{repo}/resources`                             | Libertar um recurso vazio identificado por `name`; requer L4 e nenhuma revisão pendente.            |
| `PUT`    | `/api/native/repositories/{repo}/resources/members`                     | Defina `name`, `username` e `level` (0–4 ou -1 para remover); preserva o último proprietário L4.    |
| `GET`    | `/api/native/repositories/{repo}/resources/key?name={name}`             | Descarregue a chave pública do editor; a visibilidade de recursos não publicados ainda se aplica.   |
| `GET`    | `/api/native/repositories/{repo}/resources/users?name={name}&q={query}` | Pesquise um máximo de oito nomes de utilizador visíveis para o editor de permissões L3.             |

`new_packages` revê a primeira publicação e `every_version` revê
cada versão. `202` significa que os ficheiros permanecem ocultos
até à conclusão ou revisão da assinatura; uma revisão fornece
`X-RenoP-Review-ID` . Os nomes dos ficheiros de pacotes nativos
devem corresponder aos seus metadados. Os índices gerados não
podem ser carregados. O APK e o RPM requerem assinaturas nativas
válidas na chave pública configurada. Conan requer o manifesto
de assinatura gerado por `scripts/conan/sign.py` . APT assina
índices de repositório; Conda não requer assinaturas extra
desanexadas. Consulte
[configuração do repositório](/docs/configuration/repositories)
.

Os carregamentos APT validam o controlo completo e os fluxos TAR
de carga útil, reboques de compressão e limites de membros ar.
Os ficheiros de controlo retêm um orçamento descodificado de 64
MiB, 4096 entradas e um limite de ficheiro de controlo de 1 MiB.
As cargas têm um orçamento descodificado de 8 GiB e 100.000
entradas; membros ar adicionais válidos após a carga útil
permanecerem suportados. Conda Os TARs bzip2 legados são
verificados para EOF. Um contentor `.conda` requer o formato 2
`metadata.json` , um TAR de informação e um TAR de carga útil;
todos os membros ZIP são lidos com verificação de checksum. Os
contentores permitem um máximo de 16 membros planos e 8 GiB de
bytes de membros. Os TAR de informação permitem 64 MiB e 4.096
entradas; payload e os TAR legados permitem 8 GiB e 100.000
entradas. O APK mantém os seus fragmentos TAR gzip de
assinatura/controlo independentes, enquanto a carga final deve
ser um TAR completo com um trailer gzip válido. Os fragmentos de
controlo do APK retêm limites de 64 MiB/4.096 entradas; a sua
carga útil permite entradas de 8 GiB/100.000. As caudas do
ficheiro podem conter preenchimento zero, e não TARs
concatenados ocultos. Estas verificações precedem a publicação e
não substituem a verificação de assinatura nativa.

A admissão RPM lê toda a carga útil CPIO local, e não apenas os
seus cabeçalhos de metadados. Suporta `070701` , `070702` e
`07070X` , incluindo índices de ficheiros removidos e ligações
físicas, e verifica checksums CPIO e o `TRAILER!!!` ou
terminador removido necessário. As cargas úteis simples, gzip,
bzip2, XZ, LZMA legadas e Zstandard têm um limite descodificado
de 8 GiB e no máximo `100000` entradas; os dicionários do
descodificador estão limitados a 64 MiB. Apenas o preenchimento
com zeros pode seguir-se ao encerramento do ficheiro. O LZMA
legado não possui checksum; as verificações de formato não
substituem a assinatura nativa e a verificação de resumo de
carga útil bruta.
