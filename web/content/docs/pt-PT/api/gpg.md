---
title: API de encriptação GPG
order: 11
category: Referência API
description: Utilizador OpenPGP endpoints de gestão de chaves públicas e validação de assinaturas
---

# API de encriptação GPG

Estas rotas de perfil requerem uma sessão de cookies do browser;
As credenciais Basic e os tokens API não são aceites. Os pedidos
e respostas bem-sucedidos utilizam o binário protobuf (`application/x-protobuf`), e não o JSON. Codificar mensagens de
`proto/api/v1/api.proto` ; o exemplo de esquema abaixo descreve
campos, e não um corpo de pedido de texto. Os órgãos de controlo
estão limitados a 1 MiB. Conjunto de leituras de chaves e
histórico de publicações `Cache-Control: no-store` .

## Endpoints

| Método e caminho                            | Sucesso          | Mensagem ou efeito                                |
|:--------------------------------------------|:-----------------|:--------------------------------------------------|
| `GET /api/auth/profile/gpg`                 | `200 OK`         | `GpgKeyList`                                      |
| `POST /api/auth/profile/gpg`                | `201 Created`    | `GpgKeyReferenceRequest` → `GpgKeyDto`            |
| `DELETE /api/auth/profile/gpg/:fingerprint` | `204 No Content` | Remover a associação de chave do utilizador atual |
| `GET /api/auth/profile/gpg/releases`        | `200 OK`         | `GpgReleaseList`                                  |

## Listar chaves registadas

`GpgKeyList.keys` contém registos `GpgKeyDto` com `fingerprint`
, `key_id` , `primary_identity` , `key_created_at` ,
`key_expires_at` , `added_at` e `refreshed_at` . Os tempos são
de milissegundos Unix; uma expiração em falta é zero. Uma
consulta `username` em falta lê a conta atual. A leitura de
outra conta requer autoridade de gestor ativo; uma conta comum
recebe `403 Forbidden` e não pode navegar pelas chaves ou
histórico de publicações de outro utilizador.

## Registar uma referência de chave pública

Forneça um ID de chave ou impressão digital completa, não um
carregamento de chave blindada. RenoP resolve a chave pública
através dos seus servidores de chaves HTTPS configurados ou da
cache verificada. As chaves privadas nunca entram em RenoP.
Prefira uma impressão digital completa para evitar
identificações ambíguas.

```protobuf
message GpgKeyReferenceRequest {
  string key_id = 1;
}
```

Serialize esta mensagem para um ficheiro binário antes de
enviá-la:

```bash
curl --cookie 'renop_session=REDACTED' \
  -H 'Content-Type: application/x-protobuf' \
  --data-binary @gpg-key-reference.pb \
  https://packages.example.com/api/auth/profile/gpg
```

O sucesso retorna `201 Created` com `GpgKeyDto` e regista um
evento de auditoria. Referências inválidas ou mensagens
malformadas retornam `400` ; o limite da conta de dez chaves
retorna `409` ; referências ambíguas ou não resolvidas retornam
`422` . Retorno de corpos sobredimensionados `413` . As falhas
de infraestrutura não são reportadas como registo bem-sucedido.

## Remover uma associação de chave

Utilize a impressão digital completa em
`DELETE /api/auth/profile/gpg/:fingerprint` . Isto altera apenas
a associação da conta autenticada e regista um evento de
auditoria; não aceita um nome de utilizador de destino para
eliminar a chave de outra conta. A mutação requer uma nova prova
de segurança quando o MFA está ativado ou uma autenticação
primária suficientemente recente quando o MFA está desativado.
Consulte
[segurança de início de sessão e token](./login-security.md)
para obter o fluxo de prova ligado ao browser.

## Histórico de publicação

`GpgReleaseList` contém `releases` , `total` , `limit` e
`offset` . `limit` tem como predefinição 20 e está fixado em
1–100; `offset` tem como predefinição zero e não pode ser
negativo. A consulta opcional `username` tem a mesma regra
apenas de gestor que as leituras de chave. O histórico inclui
registos `queued` , `validating` , `success` e `failed` , e não
apenas carregamentos atualmente em quarentena. Cada registo
carrega o repositório/caminho, o estado e o motivo da falha, os
sinalizadores de assinatura e os carimbos de data/hora Unix de
milissegundos. Os artefactos pendentes permanecem invisíveis até
que as verificações de publicação e subscrição existentes sejam
bem-sucedidas.
