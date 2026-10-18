---
title: Servidor de autorização OAuth
description: Registo, aprovação, consentimento do navegador, PKCE e revogação de autorizações.
category: API
order: 90
---

# Servidor de autorização OAuth

## Configuração e aprovação

Esta função é distinta do início de sessão através de fornecedores externos. Os administradores ativam-na em
**Aplicações OAuth**
e configuram a origem pública do emissor. HTTPS é obrigatório, exceto no desenvolvimento local em loopback. Está
desativada por predefinição.
Os utilizadores registam nome, descrição, sítio HTTPS e política de privacidade, retornos exatos e âmbitos pedidos.
Os clientes públicos não têm segredo. Os clientes confidenciais recebem-no uma vez e guardam-no apenas no seu servidor.
O registo e as alterações de metadados exigem aprovação administrativa. Novos retornos e âmbitos propostos não ficam
ativos de imediato.
Editar, rever, desativar, eliminar ou renovar o segredo invalida os códigos e tokens existentes da aplicação.

| Operação do navegador      | Endpoint                                                           |
|----------------------------|--------------------------------------------------------------------|
| Disponibilidade            | `GET /api/oauth/status`                                            |
| Aplicações próprias        | `GET /api/oauth/applications`                                      |
| Registo                    | `POST /api/oauth/applications`                                     |
| Submeter metadados         | `PUT /api/oauth/applications/{id}`                                 |
| Revisão ou ciclo de vida   | `POST /api/oauth/applications/{id}/actions`                        |
| Preparar consentimento     | `GET /api/oauth/authorization`                                     |
| Responder ao consentimento | `POST /api/oauth/consent`                                          |
| Autorizações próprias      | `GET /api/oauth/grants`                                            |
| Revogar autorização        | `DELETE /api/oauth/grants/{id}`                                    |
| Definições administrativas | `GET /api/settings/oauth-server`, `PUT /api/settings/oauth-server` |

As operações do navegador usam `application/x-protobuf` binário e o cookie de sessão, não tokens API nem palavras-passe.
Com MFA ativo, as alterações de aplicações e definições usam a verificação de segurança existente de utilização única.
A revisão fica vinculada à revisão atual da aplicação e verifica novamente a autoridade atual do revisor.

## Protocolo e consentimento

A descoberta usa `GET /.well-known/oauth-authorization-server`. Inicie `GET /oauth/authorize` com `response_type=code`,
o `client_id` registado, `redirect_uri` exato, `scope`, um `state` imprevisível e não vazio, `code_challenge` e
`code_challenge_method=S256`. Fragmentos de retorno, correspondências genéricas e parâmetros duplicados são rejeitados.
Após iniciar sessão localmente, o navegador apresenta a aplicação aprovada, privacidade, destino exato e dados
solicitados.
O consentimento expira após cinco minutos, fica vinculado àquela sessão e só pode receber uma resposta. A recusa devolve
`error=access_denied`. Verifique `state` e `iss` no retorno antes de aceitar o código.

Troque o código válido durante dois minutos em `POST /oauth/token`, com codificação de formulário e o verificador PKCE
original:

```sh
curl --request POST "$RENOP_URL/oauth/token" \
  --data-urlencode "grant_type=authorization_code" \
  --data-urlencode "client_id=$CLIENT_ID" \
  --data-urlencode "code=$CODE" \
  --data-urlencode "redirect_uri=$REDIRECT_URI" \
  --data-urlencode "code_verifier=$CODE_VERIFIER"
```

Os clientes confidenciais autenticam-se também com `client_secret_basic` ou `client_secret_post`, nunca ambos em
simultâneo.
Os tokens duram 15 minutos. `GET /oauth/userinfo` só aceita o respetivo cabeçalho de autorização Bearer.
O `sub` por par é específico do cliente. `profile` partilha apenas o utilizador e nome apresentado; `email` partilha,
quando disponível,
o correio principal verificado. Nunca são partilhados papéis, permissões de repositórios, autorizações externas ou
credenciais.
É um serviço de códigos OAuth, não OpenID Connect: não há tokens de identidade, fluxos implícitos ou de palavra-passe
nem tokens de renovação.

## Revogação e limites

`POST /oauth/revoke` utiliza formulário, token e a mesma autenticação do cliente. Tokens desconhecidos ou já revogados
também devolvem sucesso sem revelar o proprietário. Reutilizar um código válido revoga o token de acesso emitido para
esse código.
Alterações de segurança, bloqueios ativos, retirada da conta, expiração e suspensão do proprietário da aplicação
invalidam o acesso.
Desativar ou mudar o emissor também invalida as autorizações antigas. Reativá-lo não as restaura.
Os endpoints públicos permitem CORS sem credenciais do navegador; a gestão mantém a política de origem da instância.
Cada conta pode registar 32 aplicações e a instância 2048. Consentimentos, códigos e tokens têm limites separados
por conta e globais, limpeza por expiração e admissão de rede limitada. As credenciais não são registadas nos registos.
