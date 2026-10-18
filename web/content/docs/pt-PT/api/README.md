---
title: Visão geral da API
order: 1
category: Referência API
description: Caminhos, credenciais, protobuf binário e tratamento de respostas
---

# RenoP API HTTP

O RenoP disponibiliza API de gestão, protocolos de pacotes e autorização OAuth. O endereço local predefinido é
`http://localhost:3000`.

Consulte a [integração de clientes](./client-integration.md) para escolher credenciais e codificação. Procure endpoints
na [referência API](/api) ou transfira a [especificação OpenAPI](/assets/openapi.yaml).

## Estrutura de rotas API

| Prefixo de rota                 | Finalidade                                                                    |
|:--------------------------------|:------------------------------------------------------------------------------|
| `/api/*`                        | APIs de gestão (autenticação, tokens, definições, estado, mensagens)          |
| `/{repo}/*`                     | Maven/armazenamento de ficheiros ou protocolo de pacote específico de formato |
| `/{npm-repo}/*`                 | pacotes npm, tarballs, publicação, dist-tags e pesquisa                       |
| `/index/*` ou `/{repo}/index/*` | Cargo Pontos finais de índice esparso                                         |
| `/v2/*`                         | Docker e pontos finais da especificação de distribuição OCI v2                |
| `/javadoc/*`                    | Visualizador HTML online Javadoc                                              |
| `/cargodoc/*`                   | Visualizador HTML online Cargodoc                                             |

## Formatos de fio e protobuf

### Convenção de documentação

Cada referência de endpoint indica o seu método e caminho HTTP,
tipo de credencial, permissão/escopo, pedido limitado e mensagem
de resposta, estado de sucesso/erro e efeitos no estado durável.
As barreiras de código transportam uma linguagem: utilize
`http Request` e `http Response` para os cabeçalhos, `protobuf`
para os esquemas, `json Decoded protobuf` para os campos de
mensagens legíveis por humanos e `bash` para comandos
executáveis do cliente. Um exemplo JSON descodificado nunca
altera o formato de ligação declarado. Não cole bolachas de
sessão ou segredos reais nos exemplos. As exceções do
ecossistema de pacotes nomeiam explicitamente o seu próprio
formato.

As políticas de segurança e as suas mensagens protobuf estão
indexadas em [Segurança de login e token](./login-security.md) .

As APIs de gestão apoiadas por esquema utilizam binário
protobuf. Send `Content-Type: application/x-protobuf` ; pedidos
também aceitam `application/protobuf` e
`application/octet-stream` , e um Content-Type em falta é
padronizado como protobuf. Os corpos de pedido JSON são
rejeitados com erros `400` ou `415` específicos do endpoint. As
respostas utilizam sempre `application/x-protobuf` ; `Accept`
não activa o JSON. Utilize definições de mensagens de
`proto/api/v1/api.proto` para a libertação implementada.

Os pedidos de controlo permanecem limitados a 1 MiB, com limites
de endpoint mais baixos retidos. Os exemplos JSON que acompanham
as mensagens protobuf mostram campos descodificados, e não um
formato de ligação JSON. Os endpoints apenas JSON, os protocolos
de registo nativos, as partes brutas de upload, o texto de
integridade e os erros específicos de endpoint retêm as suas
representações declaradas.

A admissão de gestão verifica o corpo antes que um manipulador
possa armazená-lo em buffer, incluindo pedidos sem
`Content-Length` ; retorno de pedidos sobredimensionados `413` .
As definições de documentos legais mantêm os seus orçamentos de
documentos maiores. Os endpoints avatar, atualizador, MMDB e
parte de upload em bruto aplicam os seus próprios limites de
upload. Docker blob carrega o fluxo em ficheiros de teste e as
leituras ou escritas com falha descartam o carregamento
incompleto em vez de reportar o sucesso.

## Transportes de autenticação

- **Cookie do browser**: `renop_session=<session_id>`; o segredo da sessão HttpOnly não é aceite em cabeçalhos ou URLs.
- **Bearer API Token**: `Authorization: Bearer <token>`; os escopos de endpoint são cruzados com permissões de conta.
- **Basic Autenticação para protocolos de pacotes**: `Authorization: Basic <base64(user:api_token)>`.

As credenciais Basic não podem chamar APIs de gestão. As
credenciais de string de consulta e `Authorization: Session` são
rejeitadas.

## Códigos de estado HTTP

| Código                    | Significado      | Descrição                                                  |
|:--------------------------|:-----------------|:-----------------------------------------------------------|
| `200 OK`                  | Sucesso          | Pedido bem-sucedido com corpo de resposta                  |
| `201 Created`             | Criado           | Recurso ou tarefa de carregamento inicializada com sucesso |
| `204 No Content`          | Sucesso          | Pedido bem-sucedido sem corpo de resposta                  |
| `400 Bad Request`         | Pedido incorreto | Parâmetros ou formato de corpo inválidos                   |
| `401 Unauthorized`        | Não autorizado   | Credenciais de autenticação em falta ou inválidas          |
| `403 Forbidden`           | Proibido         | Permissões insuficientes ou IP banido temporariamente      |
| `404 Not Found`           | Não encontrado   | Recurso não encontrado                                     |
| `409 Conflict`            | Conflito         | O artefacto já existe e não pode ser substituído           |
| `429 Too Many Requests`   | Taxa limitada    | A taxa de solicitação excede os limites configurados       |
| `503 Service Unavailable` | Sobrecarregado   | Máximo de pedidos simultâneos ativos atingido              |

## Índice de referência API

### Primeiros passos

- [Integração API HTTP](./client-integration.md)

### Identidade e segurança

- [API de autenticação](./authentication.md)
- [API Tokens e utilizadores](./tokens.md)
- [Segurança de login e token](./login-security.md)
- [Servidor de autorização OAuth](./oauth-server.md)

### Protocolos de pacotes

- [API de armazenamento e upload](./storage.md)
- [Maven API de registo](./maven.md)
- [Cargo API de registo](./cargo.md)
- [API de registo npm](./npm.md)
- [Docker / API do Registo OCI v2](./docker.md)
- [API de encriptação GPG](./gpg.md)

### Operação do servidor

- [API de definições](./settings.md)
- [API de estado e telemetria](./status.md)
- [API do atualizador local](./updater.md)
- [Registos globais e de atividades](./logs.md)
- [Download API de estatísticas](./statistics.md)
- [Limitação e defesa de taxa](./rate-limit.md)

### Equipas, mensagens e quotas

- [Equipas globais](./global-teams.md)
- [API de tickets](./tickets.md)
- [API do Centro de Mensagens](./messages.md)
- [Pools de tráfego e cartões de reset](./traffic.md)
- [Quotas de publicação](./publication-quotas.md)
