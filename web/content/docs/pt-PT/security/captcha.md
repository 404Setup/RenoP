---
title: Verificação de segurança
order: 16
category: Segurança
description: Configurar os fornecedores CAPTCHA e as ações protegidas do browser
---

# Verificação de segurança

## Fornecedor e escopos

Configure o CAPTCHA na página Definições de verificação de
segurança. Os modos disponíveis estão desativados, caixa de
seleção reCAPTCHA v2, reCAPTCHA v2 invisível, reCAPTCHA v3,
Cloudflare Turnstile, hCaptcha e Captcha Amigável v2. Utilize a
chave do site e a chave secreta/API correspondentes do
fornecedor.

Escolha login de palavra-passe, registo, e-mail manual, criação
de equipa global, criação de domínio de publicação e criação de
pacote de forma independente. Quando a verificação de segurança
está ativada, o início do início de sessão de terceiros ou o
início de sessão Passkey requer a conclusão da verificação e o
fornecimento de uma prova válida. Uma solicitação de registo por
e-mail utiliza a verificação manual por e-mail quando ativada;
caso contrário, verificação do registo. Concluir o registo é uma
ação protegida separada.

Apenas as ações interativas de browser/anónimas exigem desafios.
As credenciais válidas de token API e palavra-passe de protocolo
permanecem isentas; este é determinado por credenciais
verificadas do lado do servidor, nunca pelo User-Agent. Maven
uploads do browser e arranque de upload em partes verificam
novos pacotes de catálogo. Os pacotes existentes e a publicação
automatizada autorizada mantêm as suas permissões normais.

Os segredos são apenas para gravação. Um fornecedor e uma chave
de site inalterados preservam um segredo em branco; alterar
qualquer um deles, incluindo a desativação do fornecedor, limpa
o segredo anterior. reCAPTCHA v3 tem como predefinição uma
pontuação mínima de 0,5. Configure os nomes de host permitidos
nos domínios do servidor, bem como na consola do fornecedor. O
Friendly Captcha suporta endpoints globais e da UE.

As verificações de nomes de host aplicam-se a reCAPTCHA e
Turnstile. hCaptcha verifica a chave do site esperada porque o
seu campo de nome de host é estatístico; O Friendly Captcha
verifica a chave do site e verifica a origem quando o fornecedor
fornece uma.

```yaml
captcha:
  provider: turnstile
  site_key: YOUR_SITE_KEY
  secret_key: YOUR_SECRET_KEY
  min_score: 0.5
  friendly_region: global
  scopes:
    password_login: true
    registration: true
    manual_mail: true
    super_team_create: false
    domain_create: false
    package_create: false
```

## Verificação do browser

O código de terceiros é carregado num quadro de widget isolado
apenas depois de o navegador permitir serviços de verificação
opcionais nas preferências de cookies. O cancelamento, a
navegação e a retirada de consentimento removem o quadro. O
prestador deve validar o resultado com sucesso; erros,
pontuações baixas, ações erradas e nomes de host errados são
rejeitados.

O browser tenta novamente uma vez apenas após uma resposta
explícita exigida pelo CAPTCHA ser emitida antes do início da
operação. Falhas de rede, incerteza no envio de e-mails e outros
erros não desencadeiam a reprodução automática.

## Contrato API

`GET /api/captcha` devolve as definições do fornecedor público e
define o cookie nonce HttpOnly necessário.
`POST /api/captcha/verify` aceita os campos JSON `scope` ,
`provider` , `site_key` e `response` ; as respostas estão
limitadas a 16 KiB e o pedido JSON a 32 KiB. A verificação
bem-sucedida devolve um `proof` de utilização única, válido
durante 120 segundos.

Envie a prova em `X-Renop-Captcha` ou através do parâmetro de
consulta (`captcha` ou `proof` ) com os mesmos cookies do
browser ao tentar novamente a operação protegida. Está ligado ao
âmbito, à sessão do navegador e à configuração atual do
fornecedor. Verificação em falta retorna `428` com
`X-Renop-Error-Code: captcha_required` e `X-Renop-Captcha-Scope`
; devolução de provas inválidas/repetidas `400` . Retorno de
falhas do fornecedor `503` .

`GET /api/settings/captcha` e `PUT /api/settings/captcha`
requerem autoridade de administração de configurações e utilizam
JSON. As respostas nunca devolvem o segredo. As definições são
aplicadas imediatamente; alterar a configuração privada invalida
as aprovações pendentes.

[reCAPTCHA](https://developers.google.com/recaptcha/docs/verify)
·
[reCAPTCHA v3](https://developers.google.com/recaptcha/docs/v3)
·
[Turnstile](https://developers.cloudflare.com/turnstile/get-started/server-side-validation/)
· [hCaptcha](https://docs.hcaptcha.com/) ·
[Captcha amigável](https://developer.friendlycaptcha.com/docs/v2/getting-started/verify)
