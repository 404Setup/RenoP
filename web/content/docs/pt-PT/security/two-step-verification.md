---
title: Verificação em dois passos
order: 4
category: Segurança
description: Passkey segundos fatores, configuração do autenticador, recuperação e APIs de verificação privada
---

# Verificação em dois passos

## Comportamento de login

Configure a verificação em dois passos no painel de segurança da
conta. Após uma palavra-passe bem-sucedida ou um início de
sessão de terceiros, RenoP requer um segundo fator configurado
antes de emitir uma sessão do browser. Com um autenticador e um
Passkey secundário ativados, qualquer um deles pode completar
este passo. Um Passkey atribuído à utilização do segundo fator
não pode iniciar sessão sozinho. Um Passkey primário pode ainda
ser seguido por um código autenticador.

A palavra-passe e o login primário Passkey devolvem `409` com
`X-Renop-Error-Code: MFA_REQUIRED` quando é necessário um
segundo fator. GitHub e outros fornecedores OAuth configurados
regressam a `/account/login?mfa=1` com o destino local
`return_to` . O cookie privado HttpOnly `renop_mfa` apenas
autoriza os endpoints de verificação pendentes; não é uma sessão
do browser. Os desafios expiram após dois minutos, são
descartáveis ​​e descartados no reinício. O processo retém um
máximo de 4.096 desafios e oito por conta.

O login Passkey, a verificação do segundo fator e o registo
mostram uma contagem decrescente no botão de arranque. Cada
aviso nativo dura no máximo 60 segundos ou o tempo limite mais
curto solicitado pelo servidor. Um tempo limite cancela o aviso
e termina a tentativa de início de sessão, incluindo qualquer
desafio pendente de segundo fator; credenciais atrasadas são
descartadas. Inicie o login novamente para tentar novamente.
Navegar também cancela os avisos inacabados. Cancelamento,
credenciais indisponíveis ou negadas, ambientes não suportados
ou inseguros, registos duplicados e requisitos de verificação
não cumpridos exibem mensagens localizadas sem expor exceções do
navegador.

## Configuração do autenticador

Escolha **Configurar** ao lado de **Aplicação autenticadora**.
Digitalize o código QR apresentado ou introduza a chave
apresentada manualmente utilizando códigos baseados no tempo,
SHA-1, seis dígitos e um período de 30 segundos. A imagem QR é
gerada por RenoP; o material de configuração nunca é enviado
para um serviço QR externo. Confirme com um código da aplicação
em dois minutos. Uma configuração não confirmada não altera a
política de início de sessão.

Os códigos seguem
[RFC 6238](https://www.rfc-editor.org/info/rfc6238/) e aceitam
um intervalo de tempo antes ou depois da hora do servidor.
Mantenha os relógios do servidor e dos dispositivos
sincronizados. Um contador utilizado com sucesso não pode ser
reutilizado, incluindo o código de confirmação de configuração;
aguarde o próximo código quando necessário. Cinco códigos
rejeitados numa janela de conta de cinco minutos bloqueiam novas
tentativas de código até que essa janela termine. Os novos
desafios de login não reiniciam o limite.

## Passkey como segundo fator

Registe um Passkey na conta antes de ativar **Passkey como
segundo fator**. O login com palavra-passe ou uma conta de
terceiros ligada deve permanecer disponível como método
principal. RenoP impede a desativação do último método primário
ou a eliminação do último método secundário Passkey enquanto
esta opção estiver ativada. Desative a opção antes de remover o
seu último Passkey. As asserções secundárias requerem a
verificação do utilizador WebAuthn.

## API de verificação

Os corpos JSON de login e configuração do autenticador abaixo
requerem `Content-Type: application/json` e estão limitados a
4.096 bytes. As mutações nas definições de segurança requerem o
cookie do navegador atual. Sem MFA, inicie sessão nos últimos
dois minutos; sessões mais antigas recebem `MFA_REAUTH_REQUIRED`
. Com o MFA, verifique um segundo fator novo para cada mutação.
Alterações bem-sucedidas nas definições revogam outras sessões
do browser. A resposta inclui `totp_enabled` e
`passkey_second_factor` , nunca a chave do autenticador.

As alterações no token da API e a remoção de autenticadores,
chaves de acesso, contas de fornecedores ou chaves de assinatura
requerem uma prova de utilização única quando a MFA está
ativada. Envie o binário `SecurityVerificationRequest` para
`POST /api/auth/profile/security/verify` , ligando o método, o
caminho e os bytes exatos do pedido. Inicie uma asserção
secundária Passkey com
`POST /api/auth/profile/security/passkey/begin` ou utilize um
código TOTP atual não utilizado. Tente novamente com o
`verification_id` devolvido em `X-Renop-Security-Verification` .
A prova está ligada à sessão do browser e ao instantâneo de
segurança, expira após um minuto e não pode ser reutilizada. A
prova em falta retorna HTTP 428 com
`SECURITY_VERIFICATION_REQUIRED` .

| Método  | Caminho                              | Corpo ou resultado JSON                                                  |
|---------|--------------------------------------|--------------------------------------------------------------------------|
| OBTER   | `/api/auth/mfa`                      | `{totp,passkey,expires_at}`                                              |
| APAGAR  | `/api/auth/mfa`                      | `204`                                                                    |
| POSTAR  | `/api/auth/mfa/totp`                 | `{"code":"012345"}`                                                      |
| POSTAR  | `/api/auth/mfa/passkey/begin`        | `{}` → `{options}`                                                       |
| POSTAR  | `/api/auth/mfa/passkey/finish`       | `{credential}` → sessão                                                  |
| POSTAR  | `/api/auth/profile/mfa/totp/begin`   | `{}` → `{id,secret,uri,qr,expires_at}`                                   |
| POSTAR  | `/api/auth/profile/mfa/totp/confirm` | `{"id":"setup-id","code":"012345"}` → segurança                          |
| COLOCAR | `/api/auth/profile/mfa`              | `{"passkey_second_factor":true}` ou `{"totp_enabled":false}` → segurança |

```json
{"totp_enabled":true,"passkey_second_factor":true}
```

Os códigos, imagens QR, chaves de configuração e cookies de
desafio não devem ser colocados em URLs, registos ou
armazenamento do browser. Os erros de verificação utilizam
`MFA_INVALID` , as falhas de serviço utilizam `MFA_UNAVAILABLE`
e um secundário independente Passkey retorna
`MFA_PRIMARY_REQUIRED` . Uma verificação bem-sucedida devolve o
binário protobuf `SessionDetails` (`application/x-protobuf`) e
define o cookie normal da sessão do navegador HttpOnly. Os
corpos de pedido JSON não alteram o formato de resposta da
sessão bem-sucedida.

## Recuperação e funcionamento

Quatro códigos de recuperação offline não utilizados redefinem a
palavra-passe, removem o autenticador, desativam o modo de
segundo fator Passkey e revogam todas as sessões do browser numa
transação. As chaves de acesso registadas permanecem anexadas e
ficam disponíveis para o login principal. A recuperação da
palavra-passe de e-mail preserva as definições de segundo fator.
Mantenha os códigos de recuperação offline num local seguro e
reconfigure a verificação em dois passos após a recuperação da
conta.

As contas com qualquer segundo fator devem utilizar tokens API
para clientes de pacotes e automação; as palavras-passe das
contas são rejeitadas nos caminhos de autenticação do protocolo.
Os tokens de upload existentes com âmbito e migrados continuam a
seguir as suas permissões. Desativar a verificação em dois
passos restaura o acesso ao protocolo de palavra-passe se o
início de sessão por palavra-passe estiver ativado.

RenoP cria o nível superior privado `mfa_encryption_key` na sua
configuração no arranque. As chaves do autenticador são
encriptadas com AES-GCM e ligadas a IDs de conta imutáveis; a
chave é eliminada das respostas das definições. Faça uma cópia
de segurança da configuração juntamente com a base de dados e
preserve esta chave ao mover a instância. A perda da chave
impede a verificação do autenticador; utilize códigos de
recuperação offline para restaurar o acesso.

Quando um segundo fator é ativado, a alteração de uma
palavra-passe requer um novo código TOTP configurado ou uma
asserção Passkey secundária; um código enviado para o e-mail
principal atual também estará disponível quando o e-mail estiver
ativado. `PUT /api/auth/profile/password` obtém o binário
`UpdatePasswordRequest` com `factor` (`totp`, `passkey` ,
`email` ) e a sua prova (`totp_code`, `challenge_id` mais
`passkey_credential` ou `email_code` ). Inicie uma prova Passkey
com `POST /api/auth/profile/password/passkey/begin` . A prova
está ligada à sessão atual do browser e ao estado da credencial,
consumida uma vez, e as outras sessões são revogadas após
sucesso.
