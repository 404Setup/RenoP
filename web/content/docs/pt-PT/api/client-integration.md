---
title: Integração API HTTP
order: 19
category: Referência API
description: Seleção da família de API, protobuf tipos de media, credenciais, erros, novas tentativas e compatibilidade do cliente
---

# Integração de API HTTP

RenoP serve endpoints de gestão e vários protocolos
pacote-cliente da mesma origem. Selecione a família de API antes
de escolher um tipo de suporte ou credencial; tratar cada rota
como um endpoint JSON REST é incorreto.

## Escolha a superfície API correta

| Superfície                  | Caminhos típicos                            | Cliente pretendido                               |
|:----------------------------|:--------------------------------------------|:-------------------------------------------------|
| API de gestão e browser     | `/api/...`                                  | RenoP UI, ferramentas administrativas, automação |
| Maven e ficheiros genéricos | `/{repo}/{path}`                            | Maven, Gradle, clientes de artefactos HTTP       |
| Cargo registo esparso       | `/{repo}/config.json`, `/{repo}/api/v1/...` | Cargo e ferramentas compatíveis                  |
| registo npm                 | `/{repo}/{package}`, `/{repo}/-/...`        | clientes compatíveis com npm                     |
| Docker/Distribuição OCI     | `/v2/...`, `/v2/token`                      | Docker, Podman, clientes OCI                     |
| Antevisões da documentação  | `/javadoc/...`, `/cargodoc/...`             | Navegadores Web após autorização do repositório  |

Não acrescente `/api` a um URL de cliente de pacote nativo. Por
outro lado, não infira a semântica de gestão do método ou
formato do erro de um protocolo de pacote.

## Utilizar a representação declarada

As APIs de gestão apoiadas por esquemas utilizam binário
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

```http
Content-Type: application/x-protobuf
Accept: application/x-protobuf
```

## Selecione a credencial por chamador

| Credencial              | Usar                                                               | Restrição importante                                                       |
|:------------------------|:-------------------------------------------------------------------|:---------------------------------------------------------------------------|
| `renop_session` bolacha | UI interativa do browser e operações de segurança de conta privada | Apenas HTTP; não extraia nem reproduza em scripts                          |
| Bearer Token API        | Automação de gestão e rotas de tokens API suportadas               | O acesso efetivo é cruzado com as permissões de conta à ordem e de pessoal |
| HTTP Basic              | Clientes de pacotes e fluxos de upload designados                  | Não é um substituto geral para a sessão do browser ou token Bearer         |
| Docker Bearer token     | Docker/OCI Operações de distribuição                               | Obtido através do desafio de registo e troca de tokens                     |

Um token secreto deve ser mostrado apenas na criação. Armazene-o
num gestor secreto, defina uma expiração, restrinja alvos e
escopos e revogue-o quando o trabalho ou dispositivo for
desativado. As credenciais de string de consulta e
`Authorization: Session` são rejeitadas.

## Criar o URL base corretamente

Utilize uma origem HTTPS canónica na produção. Preserve o `Host`
original e o esquema através do proxy reverso para que os
cookies, redireccionamentos, desafios Docker e URLs de
repositório gerados se refiram ao serviço público.

```bash
curl --fail-with-body https://packages.example.com/api/status/health
```

Um corpo de resposta bem-sucedido é `"UP"` .

O ponto final de saúde é adequado para verificações de
acessibilidade, não para provar que a base de dados ou o
armazenamento podem confirmar dados. Utilize uma verificação de
prontidão autenticada separada na automatização da implementação
quando estas dependências precisarem de ser validadas.

## Trate as respostas numa ordem estável

1.º Leia o estado HTTP. 2. Inspecione a resposta `Content-Type`
. 3.º Leia `X-Renop-Error-Code` quando presente. 4.º
Descodifique o corpo nativo do protocolo apenas com o
descodificador correspondente. 5.º Registe um carimbo de
data/hora de correlação e um contexto de pedido limpo, nunca a
credencial.

As falhas de gestão podem conter breves explicações em texto
simples. Docker Distribution, Cargo e npm mantêm os seus
formulários de erro estruturados nativos. Não ramifique uma
frase completa em inglês.

## Mapear o estado para o comportamento do cliente

| Estado      | Ação do cliente                                                                                                                  |
|:------------|:---------------------------------------------------------------------------------------------------------------------------------|
| `200`–`204` | Descodificar de acordo com o tipo de resposta documentado; um corpo vazio bem-sucedido é válido onde especificado                |
| `202`       | Trate a operação como aceite, mas não necessariamente visível; revisão da publicação pode ainda estar pendente                   |
| `302`       | Siga apenas para downloads documentados, como um redirecionamento pré-assinado S3 autorizado                                     |
| `400`       | Corrija a solicitação; a nova tentativa automática repete normalmente a mesma falha                                              |
| `401`       | Atualize ou substitua a credencial apenas após verificar se o tipo de credencial é permitido                                     |
| `403`       | Não tente novamente às cegas; escopos, destinos, permissões de conta, nível de equipa, política ou modo de depuração devem mudar |
| `404`       | Verifique o caminho e a visibilidade; dados privados ou ocultos podem ser ocultados intencionalmente                             |
| `409`       | Releia o estado antes de decidir se a operação imutável ou simultânea pode ser alterada                                          |
| `413`       | Reduza a carga útil apenas quando é válida, caso contrário, corrija os limites de proxy/servidor                                 |
| `429`       | Respeite as orientações de nova tentativa, adicione jitter e diminua a concorrência                                              |
| `5xx`       | Tente novamente apenas operações limitadas e seguras; preservar o erro original e inspecionar as dependências do serviço         |

## Tentar novamente apenas quando a semântica o permitir

GET e HEAD são geralmente seguros para tentar novamente após
falha no transporte. Para gravações, determine se o endpoint ou
protocolo de pacote é idempotente e se o servidor pode ter
confirmado o pedido antes da perda da ligação. Utilize backoff
exponencial limitado com jitter e um prazo total.

Nunca tente novamente uma publicação imutável alterando
silenciosamente uma versão, apagando dados ou ampliando
credenciais. Para carregamentos em partes ou de registo,
continue com o próprio estado de carregamento do protocolo em
vez de repetir passos não relacionados.

## Respeite a paginação e os filtros específicos do endpoint

Os pontos finais da lista não partilham um cursor universal ou
um modelo de página. Utilize os parâmetros documentados para
esse terminal, retenha os identificadores estáveis ​​devolvidos
pelo servidor e pare quando a página devolvida indicar a
conclusão. Aplique filtros no servidor onde existe suporte, mas
não presuma que um filtro UI altera a autorização ou a
visibilidade do repositório.

## Manter contratos de uma versão

`web/assets/openapi.yaml` / `proto/api/v1/api.proto`

Mantenha as definições OpenAPI e protobuf da versão
implementada. Descodifique as respostas binárias com o tipo de
mensagem correspondente; os clientes de pacotes nativos
continuam a utilizar as suas representações específicas de
protocolo.

Antes de atualizar a produção, execute testes de contrato numa
instância que não seja de produção para login, autorização de
token, listagem de repositório, leitura e escrita representativa
por formato ativado, paginação, descodificação de erros e
comportamento de proxy reverso.

## Lista de verificação de integração

- [ ] Família de API correta e caminho base do repositório selecionados.
- [ ] A origem HTTPS, o host proxy e o esquema são canónicos.
- [ ] Os tipos de suporte de pedido e resposta são explícitos.
- [ ] O tipo de credencial é permitido para a rota de destino.
- [ ] O âmbito do token, o destino, a expiração e a permissão do proprietário são mínimos e atuais.
- [ ] O estado é tratado antes do corpo do texto.
- [ ] As novas tentativas são limitadas, com instabilidade e seguras para a operação.
- [ ] Os registos editam cookies, palavras-passe, tokens e URLs assinados.
  Os ficheiros - [ ] OpenAPI e protobuf correspondem à versão implementada.
- [ ] Um teste ponta a ponta nativo do protocolo é executado antes da implementação.

Consulte [API de autenticação](./authentication.md) ,
[Tokens de API e utilizadores](./tokens.md) e
[Resolução de problemas](../guides/troubleshooting.md) para
obter detalhes ao nível da rota e diagnóstico de avarias.
