---
title: API Tokens e utilizadores
order: 3
category: Referência API
description: Ciclo de vida refinado do token API, limites de autenticação e endpoints do utilizador administrador
---

# API tokens e utilizadores

Os tokens API são credenciais de máquina duráveis pertencentes a
uma conta. RenoP armazena apenas um resumo de pesquisa SHA-256
de cada segredo aleatório de 256 bits. O valor de texto simples
é devolvido uma vez quando o token é criado ou rodado e não pode
ser recuperado posteriormente.

Cada pedido deve passar por duas verificações independentes:

- O token deve incluir a capacidade requerida pelo terminal.
- A conta proprietária ainda deve ter permissão para executar esta operação no recurso de destino.

A alteração da função de uma conta ou da adesão à equipa do
pacote entra, portanto, em vigor sem recriar os seus tokens.

## Gerencie os seus tokens API

Os órgãos de pedido e resposta utilizam o binário protobuf com
`application/x-protobuf` ; O JSON não é aceite. Os blocos JSON
abaixo mostram campos descodificados, não cargas úteis de
transferência. Utilização de criação e edição `APITokenRequest`
; criação, edição e retorno de rotação `APITokenResult` . As
listas utilizam `APITokenList` ou `APITokenScopes` e as
alterações de estado utilizam `APITokenState` . Cada entrada de
destino contém uma matriz `values` .

Se a conta permitir um segundo fator, cada mutação do token
exigirá uma nova verificação. Um pedido sem prova retorna HTTP
428 com `SECURITY_VERIFICATION_REQUIRED` . Enviar
`SecurityVerificationRequest` para
`POST /api/auth/profile/security/verify` , ligação `method` ,
`path` e os bytes brutos originais em `request_body` . Utilize
um novo código TOTP ou inicie uma asserção secundária Passkey
através de `POST /api/auth/profile/security/passkey/begin` .
Envie o `verification_id` devolvido em
`X-Renop-Security-Verification` ao tentar novamente o pedido
original. A prova expira após um minuto e é válida uma vez para
essa conta, sessão do navegador, instantâneo de segurança da
conta e mutação exata.

Os pontos finais de gestão de tokens requerem o cookie do
navegador `renop_session` HttpOnly. Os tokens de API, as
palavras-passe `Authorization: Session` e as credenciais de
string de consulta não podem gerir segredos de token.

### Listar escopos atribuíveis

`GET /api/auth/profile/api-tokens/scopes`

A resposta é filtrada pela balança corrente. Os escopos de
administrador nunca são oferecidos a utilizadores comuns.

```json
{
  "scopes": ["repository:read", "repository:publish", "package:metadata"],
  "target_kinds": {
    "repository:read": "repository",
    "repository:publish": "repository",
    "package:metadata": "package"
  },
  "target_limit": 128
}
```

### Criar um token

`POST /api/auth/profile/api-tokens`

```json
{
  "name": "CI publishing",
  "scopes": ["repository:read", "repository:publish"],
  "targets": {
    "repository:publish": {"values": ["releases"]}
  },
  "expires_at": 1798761600000
}
```

`expires_at` é um carimbo de data/hora opcional de milissegundos
Unix entre cinco minutos e cinco anos após a criação. Um valor
nulo ou omitido cria um token sem expiração. As contas podem
possuir um máximo de 50 tokens API.

```json
{
  "token": {
    "id": "07cdcf2e-0828-4a29-9817-cf771cc9fb0a",
    "name": "CI publishing",
    "scopes": ["repository:publish", "repository:read"],
    "targets": {"repository:publish": {"values": ["releases"]}},
    "created_at": 1787731200000,
    "expires_at": 1798761600000
  },
  "secret": "rnp_pat_EXAMPLE_REDACTED_COPY_THE_REAL_VALUE_ONCE"
}
```

### Listar metadados do token

`GET /api/auth/profile/api-tokens`

A resposta contém metadados não secretos e o limite da conta.
Nunca contém um segredo simbólico.

```json
{
  "tokens": [
    {
      "id": "07cdcf2e-0828-4a29-9817-cf771cc9fb0a",
      "name": "CI publishing",
      "scopes": ["repository:publish", "repository:read"],
      "targets": {"repository:publish": {"values": ["releases"]}},
      "created_at": 1787731200000,
      "expires_at": 1798761600000,
      "disabled": false
    }
  ],
  "limit": 50
}
```

### Editar um token

`PUT /api/auth/profile/api-tokens/{token_id}`

Atualize o nome de visualização, os escopos ou as restrições de
destino de um token existente sem modificar o seu segredo.

```json
{
  "name": "CI publishing updated",
  "scopes": ["repository:read", "repository:publish", "package:metadata"],
  "targets": {
    "repository:publish": {"values": ["releases"]}
  }
}
```

O endpoint devolve os metadados do token atualizados:

```json
{
  "token": {
    "id": "07cdcf2e-0828-4a29-9817-cf771cc9fb0a",
    "name": "CI publishing updated",
    "scopes": ["package:metadata", "repository:publish", "repository:read"],
    "targets": {"repository:publish": {"values": ["releases"]}},
    "created_at": 1787731200000,
    "expires_at": 1798761600000
  }
}
```

### Rodar um token

`POST /api/auth/profile/api-tokens/{token_id}/rotate`

Gere novamente o segredo de um token preservando o seu nome,
escopos e restrições de destino. O segredo anterior deixa de
funcionar imediatamente.

```json
{
  "token": {
    "id": "07cdcf2e-0828-4a29-9817-cf771cc9fb0a",
    "name": "CI publishing updated",
    "scopes": ["package:metadata", "repository:publish", "repository:read"],
    "targets": {"repository:publish": {"values": ["releases"]}},
    "created_at": 1787731200000,
    "expires_at": 1798761600000
  },
  "secret": "rnp_pat_NEW_REGENERATED_SECRET_VALUE_COPY_ONCE"
}
```

### Atualizar estado do token

`PUT /api/auth/profile/api-tokens/{token_id}/state`

Desative ou reative temporariamente um token API sem o revogar.

```json
{
  "disabled": true
}
```

O endpoint devolve a confirmação do estado atualizado:

```json
{
  "disabled": true
}
```

### Revogar um token

`DELETE /api/auth/profile/api-tokens/{token_id}`

A revogação bem-sucedida devolve HTTP 204 No Content e invalida
imediatamente a autenticação em cache.

## Gerir sessões ativas e banimentos de IP

Reveja as sessões ativas do browser, Basic pedidos de
autenticação e acessos ao token API. Rastreie endereços IP
recentes e bloqueie clientes não fidedignos diretamente.

### Listar sessões ativas

`GET /api/auth/profile/sessions`

Retorna sessões ativas agrupadas por dispositivo. Cada sessão
inclui até dez endereços IP recentes.

```json
{
  "sessions": [
    {
      "public_id": "a1b2c3d4",
      "username": "alice",
      "ip": "192.168.1.100",
      "user_agent": "Mozilla/5.0 (Windows NT 10.0 Win64 x64)",
      "created_at": 1787731200000,
      "last_active": 1787734800000,
      "expires_at": 1788940800000,
      "current": true,
      "login_method": "password+totp",
      "recent_ips": ["192.168.1.100", "192.168.1.101"]
    }
  ]
}
```

### Revogar sessões ativas

`DELETE /api/auth/profile/sessions/{session_id}`

Revogar uma sessão individual pelo seu identificador. Para
revogar todas as outras sessões, mantendo o dispositivo atual
ativo:

`POST /api/auth/profile/sessions/revoke-others`

Ambos os endpoints devolvem HTTP 200 com StatusOk em caso de
sucesso.

### Gerir endereços IP bloqueados

Os bloqueios de IP ao nível da conta impedem que endereços IP
específicos iniciem sessão na conta.

Listar endereços IP atualmente bloqueados:

`GET /api/auth/profile/ip-bans`

```json
{
  "ips": ["203.0.113.195"]
}
```

Bloquear um novo endereço IP:

`POST /api/auth/profile/ip-bans`

```json
{
  "ip": "203.0.113.195"
}
```

Desbloquear um endereço IP:

`DELETE /api/auth/profile/ip-bans/{ip}`

## Referência de âmbito

| Escopo                | Capacidade                                                                                        |
|:----------------------|:--------------------------------------------------------------------------------------------------|
| `repository:read`     | Ler catálogos de repositórios, metadados, ficheiros, imagens e versões                            |
| `repository:publish`  | Publicar através de Maven, npm, Cargo, Docker, ficheiros ou protocolos de carregamento por partes |
| `repository:delete`   | Apagar ficheiros de repositório, versões de pacotes, etiquetas ou imagens                         |
| `package:create`      | Reservar novos pacotes npm/Cargo ou imagens Docker após autorização do repositório                |
| `package:metadata`    | Atualizar as descrições dos pacotes e outros metadados dos pacotes                                |
| `package:lifecycle`   | Arquivar, restaurar, extrair ou remover pacotes e versões                                         |
| `team:manage`         | Visualizar e administrar equipas e convites de domínio npm, Cargo, Docker e Maven                 |
| `domain:read`         | Ler a configuração do domínio de publicação privado Maven                                         |
| `domain:create`       | Criar domínios de publicação Maven                                                                |
| `domain:verify`       | Solicitar ou forçar a verificação da propriedade do domínio Maven                                 |
| `domain:lifecycle`    | Fechar ou recuperar domínios de publicação Maven                                                  |
| `messages:read`       | Ler, marcar e remover as entradas do centro de mensagens da conta                                 |
| `account:read`        | Leia dados de contas privadas e histórico de auditoria pessoal                                    |
| `account:write`       | Atualizar o perfil público da conta através da API                                                |
| `statistics:read`     | Consultar estatísticas de download disponíveis para a conta                                       |
| `admin:users`         | Administrar contas de utilizadores e os seus dispositivos de login                                |
| `admin:repositories`  | Gerir repositórios e reconstruir índices de repositórios                                          |
| `admin:settings`      | Administrar as definições e diagnósticos do sistema                                               |
| `admin:audit`         | Ler ou limpar dados de estado e de auditoria visíveis para o administrador                        |
| `admin:notifications` | Compor notificações de administrador                                                              |
| `admin:updates`       | Verifique, carregue, instale e reinicie as atualizações do sistema                                |
| `admin:statistics`    | Consultar estatísticas de download em todo o sistema                                              |

Os escopos `admin:*` só podem ser criados por um administrador e
deixam de autorizar as operações de administrador assim que a
conta proprietária perde essa função.

## Utilizar um token

Utilize um token simples como credencial Bearer para a
automatização de API com âmbito definido:

```http
Authorization: Bearer rnp_pat_REDACTED
```

Os clientes do pacote devem utilizar Basic Auth com um token API
como palavra-passe. As palavras-passe de login de utilizador não
são aceites para autenticação Basic. As permissões seguem
rigorosamente os escopos configurados no token.

```http
Authorization: Basic YWxpY2U6cm5wX3BhdF9SRURBQ1RFRF9UT0tFTg==
```

Um cliente npm envia o token através da autenticação
`_authToken` ou Basic. Cargo envia como cabeçalho de
autorização. Docker troca as credenciais em `GET /v2/token` para
acesso de curta duração.

## Endpoints compatíveis

As operações do utilizador administrador estão disponíveis em
`GET /api/tokens` . O endpoint legado
`POST /api/auth/profile/token` continua disponível para
compatibilidade com versões anteriores. As novas integrações
devem usar endpoints de perfil refinado.
