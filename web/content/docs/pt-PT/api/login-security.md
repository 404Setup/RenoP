---
title: Segurança de login e token
order: 23
category: Referência API
description: Ligação do ambiente de sessão, confirmação de login incomum e políticas de IP por token
---

# Segurança de login e token

## Ambiente de sessão do browser

As sessões do navegador ligam o idioma apresentado, a lista de
idiomas, o agente do utilizador e o IP do cliente extraído
fidedigno. Uma alteração revoga a sessão e coloca um e-mail de
segurança na fila antes de devolver `401` com
`SESSION_ENVIRONMENT_CHANGED` . O browser envia
`X-Renop-Display-Language` e `X-Renop-Languages` ; o cookie de
ambiente fornece as mesmas preferências para os
redireccionamentos. Nem os cabeçalhos nem a geolocalização IP
provam que um dispositivo ou pessoa é genuíno.

## Confirmação de login invulgar

Após a verificação das credenciais e da MFA necessária, um local
novo ou inseguro pode bloquear o login do browser com
`LOGIN_APPROVAL_REQUIRED` . Um e-mail durável contém um link
cujo fragmento contém um desafio de utilização única de 256
bits; abrir a página não aprova. O utilizador deve escolher
Permitir ou Negar. Se não for possível colocar o correio na
fila, o pedido é recusado com
`503 LOGIN_APPROVAL_DELIVERY_FAILED`, sem conceder uma sessão.

| Método e caminho                                     | Autoridade                                      | Mensagem/resultado                                                                              |
|:-----------------------------------------------------|:------------------------------------------------|:------------------------------------------------------------------------------------------------|
| `POST /api/auth/login-approval`                      | Desafio enviado por e-mail de utilização única  | `LoginApprovalRequest`, máximo 4 KiB; `204` na decisão, `400` inválido/expirado, `429` limitado |
| `GET /api/auth/profile/login-security`               | Sessão da conta do browser                      | `LoginSecurityStatus`; `200`, `401`, `503`                                                      |
| `GET /api/auth/profile/login-security?account=alice` | Sessão do navegador do administrador do sistema | Mesma mensagem; `403` para outras contas sem autoridade                                         |

```json Decoded protobuf approval request
{"account":"alice","challenge":"<43-character-base64url-secret>","allow":true}
```

Allow confia apenas no ambiente exato de idioma/cliente/IP
durante 30 dias e não ignora as credenciais ou MFA. O Deny
bloqueia este ambiente durante 24 horas. Os links pendentes
expiram após 30 minutos. Os locais comuns necessitam de três
dias de login bem-sucedido, suportam vários IPs e expiram após
90 dias não utilizados. Diferentes fornecedores próximos
permanecem desconhecidos. Proxy, VPN, alojamento, abuso,
honeypot, malware e sinalizadores de phishing excluem um IP da
aprendizagem. As coordenadas precisas e as observações proxy são
expostas apenas aos administradores do sistema; as estimativas
de localização não são prova de localização física.

## Lista de permissões IP do token API

`GET` e `PUT /api/auth/profile/api-tokens/:id/ip-policy`
requerem a sessão do browser do proprietário do token. Os
pedidos e respostas usam `APITokenIPPolicy` ; O PUT está
limitado a 32 KiB e valida um máximo de 128 regras. `404`
significa nenhum token de propriedade, `400` regras inválidas,
`403` nenhuma autoridade e `503` pesquisa ou persistência
indisponível.

```http Request
PUT /api/auth/profile/api-tokens/<token-id>/ip-policy HTTP/1.1
Content-Type: application/x-protobuf
Accept: application/x-protobuf

<binary APITokenIPPolicy>
```

```json Decoded protobuf policy
{"enabled":true,"common_nearby":false,"rules":[{"kind":"range","value":"127.0.0.1-127.1.1.1"},{"kind":"cidr","value":"127.0.0.1/16"},{"kind":"country","value":"DE"},{"kind":"asn","value":"AS15169"},{"kind":"geo","latitude":48.14,"longitude":11.58,"radius_km":50}]}
```

As regras usam a semântica OR. Tipos suportados: `ip` , `cidr` ,
`range` , `country` (código ISO), `region` , `city` , `district`
, `asn` , `geo` . Os nomes geográficos devem corresponder aos
campos do fornecedor configurado; os campos em falta nunca
concedem acesso. `common_nearby` permite IPs seguros a menos de
100 km de locais comuns aprendidos ou cidade/região
correspondente quando as coordenadas estão em falta. Uma
política vazia ativada nega todos os IPs. As regras de IP exatas
funcionam sem um fornecedor de localização.

Bearer, pacote Basic e credenciais derivadas de Docker impõem a
mesma política de tokens. Docker concede nova verificação do
âmbito do token ativo, estado desativado/expiração, política de
IP e ligação de rotação. A negação da política é
`403 API_TOKEN_IP_DENIED` ; uma pesquisa de localização
obrigatória indisponível é `503` . Apenas os proxies fiáveis
​​configurados fornecem endereços de clientes encaminhados.

## Retirada e limpeza de log

`GET /api/auth/profile/retirement` returns
`AccountRetirementPlan` ; DELETE aceita
`AccountRetirementRequest` , limitado a 1 KiB. Ambos requerem a
sessão do browser do proprietário. A confirmação deve ser igual
ao nome de utilizador. Um DELETE bloqueado retorna `409` e o
plano protobuf; o sucesso é `204` . A classificação europeia de
IP desencadeia a remoção imediata da propriedade de correio
eletrónico retida, do estado de segurança privada e dos registos
de auditoria relacionados. O histórico de lápide/artefacto
público comum não é removido. A classificação não é uma
verificação de residência nem um substituto para a revisão dos
direitos de exclusão pelo operador.

A limpeza da base de dados do administrador inclui registos de
auditoria/atividade/sistema e de dedução de tráfego com mais de
30 dias, retém registos recentes e janelas de preservação de
retirada de conta e reporta erros de limpeza parciais em vez de
alegar sucesso silenciosamente. Os backups e a retenção de
fornecedores externos continuam a ser responsabilidades de
implantação.

## Extensões de fornecedores

As definições OAuth aceitam um objeto JSON `perms` específico do
fornecedor limitado, um servidor para servidor opcional
`logout_url` e `reuse_authorization` . Apenas os fornecedores
explicitamente compatíveis podem utilizar logout `perms` ou
POST/Bearer; Os URLs de fim de sessão do browser não são
intercambiáveis. O login OpenID Connect tenta `prompt=none` e
depois tenta novamente interativamente no máximo uma vez, com o
estado novo/PKCE e a porta de consentimento original de curta
duração. Não pode suprimir o consentimento exigido pelo
fornecedor.

`POST /api/auth/oauth/:provider/logout` apenas aceita a sessão
de cookie do fornecedor correspondente atual e devolve o mesmo
protobuf `LogoutResponse` como logout normal (ou `204` sem prova
do fornecedor). A revogação local acontece primeiro.
`POST /api/auth/oauth/:provider/disconnect` e DELETE da ligação
de perfil preservam a proteção do método de último login; a
desvinculação não é uma revogação de tokens em todo o
fornecedor. Os pontos finais de revogação/backchannel assinados
mantêm as suas verificações separadas.
