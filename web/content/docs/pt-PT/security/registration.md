---
title: Registo de conta
order: 6
category: Segurança
description: Ativar registo, confirmação por e-mail e criação de conta GitHub
---

# Registo de conta

## Definições de registo

O registo está desativado por padrão. Um administrador pode
ativá-lo nas definições do serviço. Desativá-lo faz com que
`/account/register` e as operações de registo regressem `404` ;
o endpoint de estado público permanece disponível. A seguinte
configuração de nível superior utiliza os padrões:

```yaml
registration:
  enabled: false
  default_permissions: [base]
  ip_limit: 1
  ip_interval: {value: 3, unit: week}
  provider_cooldown: {value: 12, unit: hour}
```

A configuração **Grupo de permissões predefinido** concede
permissões ao sistema e repositório selecionados quando é criada
uma conta, incluindo o registo de terceiros. O predefinido é
`default_permissions: [base]` . Alterá-lo não altera as contas
existentes. Os clientes de configurações mais antigas que omitem
`default_permissions` preservam a concessão configurada.

Apenas os registos bem-sucedidos consomem o subsídio de IP. O
padrão é uma conta a cada três semanas, começando com o primeiro
registo bem-sucedido. Grafias equivalentes de IPv4 e IPv6
partilham o mesmo limite. A reforma não repõe esse abono. Os
limites persistem durante as reinicializações. As contagens
devem ser de 1 a 10.000; os intervalos devem ser positivos,
utilizar `minute` , `hour` , `day` , `week` ou `month` e
abranger um máximo de 365 dias. Um mês tem 30 dias.

## Criar uma conta

Abra a página de registo ao iniciar sessão. Os nomes de
utilizador contêm 4 a 18 letras ASCII, dígitos ou sublinhados e
são armazenados em letras minúsculas. Os apelidos são opcionais
e permitem 36 caracteres Unicode. As palavras-passe são
obrigatórias e contêm 6 a 72 bytes UTF-8.

Quando o e-mail está ativado, é necessário um endereço de e-mail
e o seu código de verificação de oito dígitos. Os códigos
expiram ao fim de dez minutos e permitem cinco tentativas
incorretas. Mantenha o mesmo browser e endereço IP ao confirmar.
A entrega utiliza a fila de correio série existente, a política
de destinatário, a quota e os limites de taxa. A página mostra o
estado da entrega. Para o registo manual sem correio, o e-mail é
opcional. Após sucesso, inicie sessão com as novas credenciais;
uma mensagem de sucesso do registo é colocada na fila quando o
email é ativado.

## Registe-se através de GitHub

Um login GitHub desvinculado abre a página de confirmação. RenoP
solicita `read:user read:org user:email` , seleciona um endereço
de contacto real verificado e elimina os endereços sem resposta.
Não é necessário código de e-mail. A autorização está ligada a
um cookie de navegador HttpOnly de dez minutos e cada estado de
retorno de chamada pode ser utilizado uma vez.

Confirme em dez minutos e defina uma palavra-passe. Nenhuma
conta utilizável existe antes da confirmação. A expiração remove
os dados pessoais pendentes e impede que a mesma identidade
GitHub seja novamente iniciada durante o tempo de espera
configurado, doze horas por defeito após a expiração. Escolha se
pretende importar o nome de utilizador, o apelido e o avatar.
Aplicam-se limites de nomes locais; um nome de utilizador
indisponível deve ser introduzido manualmente. A falta de dados
opcionais ou de um avatar que exceda os limites de tamanho ou de
quota não impede o registo.

## API de registo

Os pedidos JSON públicos requerem
`Content-Type: application/json` e estão limitados a 4.096
bytes. A confirmação também utiliza o cookie de registo privado
HttpOnly; nunca armazene uma palavra-passe, código ou ticket de
correio no armazenamento do browser.

- `GET /api/auth/registration/status`: leia os requisitos de disponibilidade e de e-mail.
- `GET /api/auth/registration/pending`: Leia a confirmação pendente deste browser.
- `POST /api/auth/registration/code`: Enfileirar um código; devolve `202` com um recibo de correio privado.
- `POST /api/auth/registration`: Confirme o registo.
- `GET /api/settings/registration`, `PUT /api/settings/registration`: Ler ou atualizar as definições do registo
  (administrador).

```json
{
  "username": "new_user",
  "nickname": "New User",
  "email": "user@example.com",
  "password": "a unique long password",
  "code": "12345678"
}
```

Utilize `provider: "github"` ao confirmar um registo pendente
GitHub; mantenha o seu e-mail verificado e omita `code` . Defina
`import_avatar` como `true` para solicitar a importação do
avatar. O sucesso retorna `201` com `username` e
`avatar_imported` , sem criar uma sessão de login. Retorno de
conflitos `409` ; retornos de confirmação expirados ou inválidos
`400` ; limites de IP esgotados ou retorno de arrefecimento do
fornecedor `429` . Conta, e-mail, ligação de fornecedor,
contabilização de IP e consumo de confirmação são comprometidos
em conjunto.

Os restantes serviços configurados seguem as
[regras de registo de terceiros](./oauth-login.md) : enviam o
seu ID de fornecedor tanto para emissão como para confirmação do
código. Um e-mail de um fornecedor em falta ou não verificado
requer sempre um código de verificação RenoP; este registo não
pode ser concluído enquanto o correio estiver indisponível. Os
e-mails verificados do fornecedor não necessitam de código
adicional.
