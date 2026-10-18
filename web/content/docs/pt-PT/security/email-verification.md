---
title: Verificação de e-mail de segurança
order: 5
category: Segurança
description: Verificar o e-mail de uma conta privada utilizando um código entregue ou GitHub
---

# Verificação de e-mail de segurança

## Alterar um endereço

Edite o e-mail privado em **Segurança da conta**. Quando a
entrega de e-mail está ativada, guardar nas filas uma mensagem
de verificação para o novo endereço. Introduza o seu código de
oito dígitos para aplicar a alteração. O endereço atual continua
a funcionar até que a verificação seja bem-sucedida. Quando a
entrega está desativada, o guardar aplica o endereço
diretamente.

A lista negra ou lista branca de e-mail configurada aplica-se a
ambos os métodos, incluindo quando a entrega está desativada. As
regras correspondem a uma caixa de correio completa, a um
fornecedor @domain exacto ou a um ficheiro . sufix incluindo
subdomínios. O modo de lista negra também pode utilizar a lista
de e-mail temporária integrada; o modo de lista de permissões
ignora essa lista. As grafias Unicode e Punycode do mesmo
domínio internacionalizado correspondem à mesma regra. Um
endereço já pertencente ou ainda reservado por uma conta
desativada não pode ser reclamado.

## Alias de login

Os endereços de e-mail primário e secundário partilham um
registo de propriedade da conta. Uma ligação de fornecedor
falhará se a identidade ou qualquer endereço de contacto
devolvido pertencer a outra conta, incluindo um endereço
reservado após a desativação. A vinculação, as reservas de
e-mail e as alterações de segurança da conta são confirmadas em
conjunto; a falha deixa a conta existente inalterada. Os e-mails
nunca fundem contas.

**Outros e-mails de login** lista endereços secundários privados
utilizáveis para palavra-passe ou login Passkey, com a política
de segundo fator existente. Não podem redefinir uma
palavra-passe ou recuperar uma conta. As notificações e a
recuperação de palavra-passe de e-mail utilizam apenas o e-mail
principal atual. Cada conta pode reter até 128 endereços,
incluindo o seu e-mail principal.

A recuperação de código offline aceita o e-mail principal atual
ou um e-mail principal anterior no prazo de 14 dias após a
substituição, além de quatro códigos não utilizados. A
recuperação através de um primário anterior restaura-o, remove o
primário substituído e limpa a janela de recuperação. Os nomes
de utilizador e aliases comuns não conseguem identificar pedidos
de recuperação. Uma alteração normal do e-mail principal
bloqueia a substituição de códigos de recuperação, a
adição/remoção de chaves de acesso e a alteração de segundos
fatores durante 14 dias (`ACCOUNT_SECURITY_HOLD`). Os fatores
existentes ainda funcionam; pode ser gerado um conjunto inicial
de códigos de recuperação. As primárias anteriores não podem ser
removidas durante esta janela. A resposta de segurança privada
inclui `security_hold_until` e `previous_primary_emails`
(`email`, `expires_at` ).

Um fornecedor deve verificar um endereço devolvido ou esse
endereço já deve pertencer à conta ligada. Caso contrário,
verifique com o fornecedor ou utilize **Adicionar um e-mail
verificado** antes de se ligar. A adição de um endereço requer a
entrega de e-mail RenoP e a caixa de diálogo de código
existente. O registo do prestador com um e-mail não verificado
deve confirmar o endereço do prestador; confirmar um endereço
diferente é insuficiente. GitHub os endereços sem resposta são
eliminados.

A desconexão de um fornecedor mantém os seus aliases de e-mail.
A remoção de um alias liberta esse endereço; uma autorização
posterior do prestador poderá voltar a adicioná-lo. O endereço
principal não pode ser removido como alias. As proibições
preservam todas as moradas, e a reforma reserva todas elas por
14 dias, mesmo quando não existe morada principal. A libertação
antecipada do administrador aplica-se a todo o conjunto de
endereços retidos.

| Método  | Caminho                         | Pedido ou resposta                                                            |
|---------|---------------------------------|-------------------------------------------------------------------------------|
| OBTER   | `/api/auth/profile/security`    | Adiciona `email_aliases` ao lado de `email`                                   |
| COLOCAR | `/api/auth/profile/email`       | `{"email":"alias@example.com","alias":true}`; `202` com recibo de verificação |
| APAGAR  | `/api/auth/profile/email/alias` | `{"email":"alias@example.com"}`; segurança de conta atualizada                |

A confirmação do alias utiliza o endpoint de confirmação
existente; a sua finalidade é guardada com o desafio e não pode
ser alterada pelo pedido de confirmação. A remoção do alias
requer o login no browser nos últimos cinco minutos. Os erros
utilizam `ACCOUNT_EMAIL_PROOF_REQUIRED` , `ACCOUNT_EMAIL_LIMIT`
ou `ACCOUNT_EMAIL_PRIMARY` com `409` ; uma sessão de remoção
mais antiga recebe `MFA_REAUTH_REQUIRED` .

As atualizações preenchem a propriedade de e-mail principal
existente. Os fornecedores anteriormente vinculados adquirem
aliases na autorização seguinte porque as instalações mais
antigas não retiveram esses endereços. A persistência de sessão
verifica novamente os banimentos e a expiração da conta dentro
da transação da conta antes de emitir uma nova sessão do
browser.

## API de verificação

Estas operações requerem o cookie do navegador atual. Os corpos
JSON requerem `Content-Type: application/json` e estão limitados
a 4096 bytes.

| Método  | Caminho                           | Pedido ou resposta                                                                                                        |
|---------|-----------------------------------|---------------------------------------------------------------------------------------------------------------------------|
| OBTER   | `/api/auth/profile/security`      | Inclui `email` e `email_verification_required`                                                                            |
| COLOCAR | `/api/auth/profile/email`         | `{"email":"new@example.com"}`; `202` com `{id,status,ticket}` quando em fila, caso contrário `200` com segurança da conta |
| POSTAR  | `/api/auth/profile/email/confirm` | E-mail e código; `200` com segurança de conta atualizada                                                                  |
| OBTER   | `/api/auth/mail/:id`              | Situação de entrega; a conta requerente ou `X-Renop-Mail-Ticket` autoriza o acesso                                        |

```json
{"email":"new@example.com","code":"01234567"}
```

Os códigos expiram ao fim de 10 minutos, permitem cinco
tentativas erradas e pertencem à sessão do browser que os
solicitou. Um novo código poderá ser emitido após 60 segundos,
sujeito ao limite de envio de IP configurado. Uma substituição
na fila com êxito invalida o código anterior. A falha na
inserção da fila preserva-a. O armazenamento de código, a
inserção de filas e a contabilização da taxa de IP são
comprometidos em conjunto.

Um código incorreto, expirado, gasto ou obsoleto retorna `400`
com `ACCOUNT_EMAIL_CODE_INVALID` ; o navegador permanece ligado.
Um endereço ocupado devolve `409` com `ACCOUNT_EMAIL_CONFLICT` .
As falhas na política de destinatário retornam `400` com
`mail_recipient_blocked` . Uma sessão revogada não pode
confirmar uma alteração. As alterações nas credenciais da conta
ou nas definições de segurança invalidam as provas pendentes.

## GitHub verificação

Quando o login GitHub está configurado, **Utilizar e-mail GitHub
verificado** autoriza uma nova pesquisa através de
`GET /api/auth/github/start?intent=email` . Este fluxo solicita
`user:email` e lê a
[lista de e-mails autenticados GitHub](https://docs.github.com/en/rest/users/emails#list-email-addresses-for-the-authenticated-user)
.

RenoP seleciona um endereço de contacto principal verificado ou
o primeiro endereço de contacto verificado quando não está
disponível nenhum endereço principal. GitHub os endereços sem
resposta são eliminados. O endereço resultante é verificado em
relação à política de destinatário local e guardado. Este
funciona sem um remetente de e-mail configurado e não cria nem
substitui uma ligação de login GitHub.

O retorno de chamada é de utilização única, expira após 10
minutos e deve regressar à conta inicial e à sessão do browser
com credenciais inalteradas. Os tokens de acesso do fornecedor
são utilizados apenas para esta pesquisa e não são retidos.

## Operação

RenoP retém um máximo de 2.048 alterações de e-mail pendentes.
Os registos expirados são removidos antes da inserção e pela
limpeza do correio. Os códigos de verificação são armazenados
como hashes codificados; o conteúdo da mensagem enfileirada é
encriptado utilizando a chave de encriptação de correio privado.
Os códigos e tickets de entrega ficam fora dos URLs, registos e
armazenamento do browser.

As alterações bem-sucedidas gravam uma entrada de atividade de
perfil. O trabalhador de correio série envia uma notificação
`email_changed` através dos limites de encaminhamento e envio
configurados. A aceitação da fila é diferente da entrega; a
caixa de diálogo de verificação apresenta o progresso e as
falhas da entrega do fornecedor.

Outros fornecedores podem oferecer
[Utilizar e-mail verificado](./oauth-login.md) no editor de
perfil. Este também solicita nova autorização, preserva a
ligação de início de sessão atual e aplica a política de
destinatário. Um endereço sem uma reivindicação explícita de
e-mail verificado deve utilizar a verificação de e-mail RenoP.

## Idioma da conta

O login restaura o idioma guardado da conta em cada dispositivo.
Uma conta sem preferência adota o idioma da interface atual;
alterações posteriores no seletor de idioma são guardadas
automaticamente. O registo guarda o idioma da página com a nova
conta. As gravações com falha mantêm uma escolha pendente no
dispositivo e tentam novamente após a religação, o regresso à
página ou o recarregamento. A escolha pendente de uma conta
anterior nunca é aplicada a outra conta.

A preferência é privada, sobrevive a alterações e
reinicializações de nomes de utilizador e é removida quando a
conta é desativada. Atualizá-lo não altera as credenciais nem
invalida um desafio de segundo fator ativo. Os e-mails em
segundo plano e os e-mails de redefinição de palavra-passe
utilizam a preferência do destinatário, incluindo quando um
alias de e-mail identifica a conta. Os destinatários sem
preferência utilizam `Accept-Language` da página inicial e
depois `en-US` . As mensagens enfileiradas mantêm o idioma
escolhido no momento do enfileiramento.

Os identificadores suportados são `en-US` , `zh-Hans` ,
`zh-Hant` , `ko-KR` , `ja-JP` , `de-DE` , `fr-FR` , `ru-RU` ,
`es-ES` e `pt-PT` .

| Método  | Caminho                    | Pedido ou resposta                                                                                                              |
|---------|----------------------------|---------------------------------------------------------------------------------------------------------------------------------|
| OBTER   | `/api/auth/profile/locale` | `{"user_id":"00000000-0000-4000-8000-000000000001","locale":"fr-FR"}`; um valor vazio significa que não há preferência guardada |
| COLOCAR | `/api/auth/profile/locale` | `{"user_id":"00000000-0000-4000-8000-000000000001","locale":"fr-FR"}`; retorna o identificador canónico guardado                |

Ambas as operações requerem o cookie do navegador atual e
devolvem `Cache-Control: no-store` para os dados de preferência.
Os tokens API não podem ler ou alterar esta preferência. Os
valores não suportados retornam `400` com
`ACCOUNT_LOCALE_INVALID` .
[Configuração de correio](../configuration/mail.md) já não
oferece um seletor de idioma global.

O PUT deve ecoar o imutável `user_id` devolvido por GET; uma
conta incompatível devolve `403` . As escolhas locais pendentes
também estão ligadas a este ID, pelo que renomear ou reutilizar
posteriormente um nome de utilizador não pode transferir
preferências entre contas.
