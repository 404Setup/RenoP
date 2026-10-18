---
title: Segurança e permissões
order: 1
category: Segurança
description: Limites de autenticação, permissões de repositório, equipas de pacotes e defesa em profundidade
---

# Segurança e permissões

RenoP autoriza cada pedido por tipo de credencial, capacidade de
token API, função da conta, visibilidade do repositório e pacote
de destino ou equipa de domínio. Nenhuma credencial preserva a
autoridade depois de a conta proprietária a perder.

## Funções da conta e do sistema

| Função ou permissão                    | Efeito                                                                                                                          |
|:---------------------------------------|:--------------------------------------------------------------------------------------------------------------------------------|
| Anónimo                                | Leia o conteúdo `PUBLIC` e os caminhos conhecidos exatos nos repositórios `HIDDEN`                                              |
| `base`                                 | Conta certificada sem gravações implícitas no repositório                                                                       |
| `canview:{repo}` / `canview:*`         | Ler o repositório nomeado ou todos os repositórios, incluindo conteúdo privado                                                  |
| `canmoderate:{repo}` / `canmoderate:*` | Inspecione e decida o conteúdo enfileirado para o repositório nomeado ou para cada repositório                                  |
| `canupdate:{repo}` / `canupdate:*`     | Publicar no repositório nomeado ou em todos os repositórios, sujeito à política de pacote/domínio                               |
| `showing`                              | Permissão de compatibilidade legada para descobrir repositórios ocultos no catálogo do browser                                  |
| `allview` / `proview`                  | Aliases globais de leitura privada herdados                                                                                     |
| `manager` / `admin`                    | Superadministrador do sistema; utilizadores, repositórios, configurações, auditoria, atualizações e todas as equipas de pacotes |

A autoridade do administrador do sistema é global. Os níveis
L0-L4 da equipa de pacotes são separados e permanecem a
autoridade normal para a colaboração de pacotes/domínio. As
operações do administrador são registadas e não criam
silenciosamente membros da equipa exibidos. As permissões do
moderador incluem visibilidade de revisão privada, mas não
concedem acesso à publicação, à gestão de utilizadores, à
configuração do repositório ou às definições do sistema.

Os administradores e moderadores não podem ser suspensos
enquanto exercerem estas funções. Revogue todas as permissões de
administrador e moderador antes de banir uma conta. Uma conta
suspensa deve ser desbanida antes de receber estas funções. A
base de dados verifica ambas as operações dentro da transação da
conta, incluindo alterações e renomeações de permissões. Os
conflitos retornam `409` com `ACCOUNT_BAN_PROTECTED` ;
proibições rejeitadas deixam intactas as sessões existentes.

## Suspensão de conta e IP

Os administradores do sistema podem suspender as contas da
página de utilizadores com um motivo, uma expiração opcional e **Também banir os IPs de login registados**. O servidor
recolhe
um máximo de 64 endereços normalizados de sessões retidas (os 64
registos ativos mais recentemente) e os últimos 256 logins
bem-sucedidos dos últimos 30 dias. Também retém endereços já
cobertos por uma suspensão IP ativa. Os endereços arbitrários do
navegador não são aceites. Se não existir nenhum endereço
utilizável, toda a operação falhará com
`409 ACCOUNT_BAN_IP_UNKNOWN` ; desative a opção de suspender
apenas a conta.

As restrições de IP, a suspensão da conta e a revogação da
sessão são confirmadas em conjunto. As restrições sobrevivem a
reinicializações e renomeações de contas e expiram com o
banimento da conta. A inicialização preserva as marcas de
eliminação de contas desativadas sem recriar credenciais ou
associações. Desmarcar a opção remove as restrições de IP dessa
conta, preservando a sua suspensão; o cancelamento do ban remove
ambos. Um endereço permanece bloqueado enquanto a suspensão
ativa de outra conta ainda o cobre. A omissão de `ban_ip`
durante a edição preserva as restrições de IP ativas atuais.

Um endereço bloqueado recebe `403` com `IP_BANNED` para pedidos
HTTP, incluindo login, registo, pedidos autenticados e downloads
públicos. Outros utilizadores que partilhem o endereço também
serão afetados. Os endereços de clientes encaminhados são
aceites apenas de proxies fidedignas ​​configurados. A resposta
do estado do administrador expõe uma contagem em vez dos
endereços armazenados; todos os pontos finais de suspensão
requerem autoridade de administrador do sistema e devolvem
metadados privados e não armazenáveis ​​em cache. Os tokens API
também necessitam do âmbito `admin:users` .

| Método  | Caminho                 | Pedido ou resultado                                   |
|---------|-------------------------|-------------------------------------------------------|
| OBTER   | `/api/tokens/:name/ban` | `{ban,ip_count,protected_role}`                       |
| COLOCAR | `/api/tokens/:name/ban` | `{reason,expires_at,ban_ip}`; expiração pode ser nula |
| APAGAR  | `/api/tokens/:name/ban` | Levante a conta e as suas restrições de IP; `204`     |

## Repositório e camadas de equipa

- **Visibilidade do repositório** controla a descoberta e o limite de leitura base: `PUBLIC`, descoberta com permissão
  para
  `HIDDEN` ou autorizado `PRIVATE`.
- **As permissões de repositório** concedem uma ampla capacidade de leitura/escrita, mas não criam um pacote
  npm/Cargo/Docker nem verificam um
  Maven
  domínio automaticamente.
- **npm/Cargo/Docker equipas** utilizam a leitura L0, a publicação L1, o ciclo de vida/metadados L2, a gestão de membros
  L3 e a propriedade L4.
- **Maven equipas** anexam-se a um domínio global verificado e aplicam-se em cada repositório Maven.
- **As imagens privadas Docker** não têm L0 público implícito; o acesso ao blob é restrito às imagens que o utilizador
  pode ler.
- **Os pacotes npm privados** devem ter um âmbito e exigir um membro ou administrador explícito do pacote.

## Transportes de credenciais

- **Sessão do browser**: cookie HttpOnly `renop_session`, necessário para a segurança da conta privada e UI de gestão de
  tokens.
- **Basic**: Nome de utilizador mais token API, apenas aceite pelos protocolos de pacote padrão; as palavras-passe das
  contas são rejeitadas.
- **Bearer Token API**: capacidade e política de destino exato para API e automatização de pacotes.
- **Docker Bearer**: token de registo de curta duração emitido apenas com ações permitidas pela credencial e imagem de
  origem.

`Authorization: Session` , os segredos de sessão em URLs e as
credenciais de string de consulta são rejeitados. Os escopos e
destinos do token API são sempre cruzados com a autorização da
conta atual.

Um `403` durante a restauração da sessão não desconecta o
browser: pode ser aplicada uma restrição de IP ou de autorização
a uma sessão válida. Um `401` requer novamente o login.

## Defesa em profundidade

As mutações autenticadas por cookies rejeitam origens de
navegadores estranhos ou malformados com `403` e
`X-Renop-Error-Code: REQUEST_ORIGIN_DENIED` . Os pedidos da
mesma origem e origens CORS explicitamente configuradas
continuam válidos; pedidos com credenciais de autorização
explícitas não dependem de verificações de origem de cookies. A
autenticação Passkey também valida as origens do browser em
relação à configuração da instância e ignora os hosts
encaminhados de proxies não fidedignos. Configure explicitamente
a origem da UI pública e as redes proxy fiáveis ​​ao implementar
um front-end separado.

- As palavras-passe e os códigos de recuperação utilizam verificação unidirecional com sal; O texto simples do token da
  API nunca é persistido.
- As sessões expiram após inatividade e podem ser revogadas por dispositivo. A recuperação revoga todas as sessões
  existentes atomicamente.
- Os limites de taxa, as proibições progressivas de IP, os limites de pedido ativo e a validação de proxy fiável
  protegem os limites da rede.
- Uploads, extração de ficheiros, espelhos e pacotes de atualização utilizam streaming limitado, validação de caminho,
  hashes e
  temporário
  armazenamento. O Javadoc e o Cargodoc são executados em visualizadores em área restrita.
- As mensagens de auditoria e duráveis registam resultados relevantes para a segurança sem expor a identidade do
  operador onde a política do produto
  requer notificações neutras.

Os pedidos GET/HEAD do repositório, incluindo metadados, pedidos
de intervalo e leituras de espelho, partilham um limite de 20
pedidos por segundo com uma intermitência de 240 por rede do
cliente. A autenticação não isenta os downloads. Os endereços
mapeados em IPv4 são normalizados e os endereços de privacidade
IPv6 partilham um orçamento de /64. As negações retornam `429` ,
`Retry-After` e `Cache-Control: no-store` ; Docker utiliza
`TOOMANYREQUESTS` .

## Privacidade do perfil

Os proprietários da conta podem ativar o **Perfil privado** nas
definições do perfil. Apenas o proprietário, os administradores
de sistema e os moderadores de qualquer repositório (`canmoderate:<repository>` ou `canmoderate:*` ) podem ler o
perfil, o avatar e as listas de membros do perfil. As contas
privadas são omitidas nas sugestões de convite de outros
utilizadores, mas os convites endereçados ao nome de utilizador
completo ainda funcionam. Os avatares verificam novamente a
visibilidade ao vivo mesmo quando o hash do conteúdo permanece
inalterado.

O endpoint `PUT /api/auth/profile/privacy` apenas proprietário
aceita `{"user_id":"<immutable account ID>","private":true}` e
requer o cookie de sessão do browser atual. A resposta é o
próprio perfil atualizado. As respostas do perfil expõem o
booleano `private` apenas aos visualizadores autorizados a ler
esse perfil.
