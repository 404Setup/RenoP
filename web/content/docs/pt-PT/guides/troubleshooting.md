---
title: Resolução de problemas
order: 5
category: Guias
description: Um fluxo de trabalho de estado inicial para falhas de arranque, autenticação, proxy, protocolo, espelho e armazenamento
---

# Resolução de problemas

Comece pelo estado HTTP, o URL exato, o formato e a visibilidade
do repositório e o tipo de credencial. Evite alterar várias
definições de uma só vez: um cliente de pacotes pode ocultar a
resposta original do servidor por detrás da sua própria mensagem
genérica.

## Recolher as evidências mínimas

Registe o seguinte antes de reiniciar ou eliminar o estado:

- RenoP versão e tempo de arranque;
- carimbo de data/hora do pedido, método, URL higienizado e estado de resposta;
- nome do repositório, formato, visibilidade e se se aplica uma revisão espelhada ou de publicação;
- nome e versão do cliente, comando e um log detalhado com os segredos removidos;
- linhas de registo do servidor relevantes e, quando presente, `X-Renop-Error-Code`;
- acessibilidade à base de dados e armazenamento, espaço livre e alterações recentes de configuração.

Nunca cole cookies de sessão, segredos de tokens API,
palavras-passe, chaves S3, segredos OAuth ou cabeçalhos de
autorização completos num problema ou transcrição de chat.

## O processo não inicia

Verifique primeiro os caminhos configurados e o diretório de
trabalho. Os caminhos relativos para `renop-settings.db` , a
base de dados SQLite, `index.json` e o armazenamento local são
resolvidos a partir do ambiente de trabalho do serviço, que pode
ser diferente de um shell interativo.

As causas comuns são uma porta de escuta ocupada, YAML
malformado, um DSN de base de dados inacessível, permissão de
escrita em falta, ficheiros TLS inválidos ou uma conta de
serviço que não consegue ler segredos. A password inicial do
administrador apenas afeta o bootstrap da conta; alterar
`RENOP_DEFAULT_ADMIN_PASSWORD` não reinicia um administrador
existente.

## A integridade está ativa, mas a aplicação falha

```bash
curl -i https://packages.example.com/api/status/health
```

`"UP"` confirma que o processo está a servir a rota de
integridade. Não valida o login, gravações de base de dados,
armazenamento local ou S3, acesso de espelho ou política de
publicação. Continue com um pedido de navegador autenticado e
uma operação de pacote descartável no back-end afetado.

Se a UI web reportar que está disponível uma interface mais
recente, recarregue-a antes de depurar erros de descodificação
protobuf ou de rota em falta. Caso contrário, um proxy reverso
ou a cache do browser podem manter o JavaScript de uma versão de
servidor diferente.

## Interpretar o estado antes da mensagem

| Estado | Primeiras verificações                                                                                                            |
|:-------|:----------------------------------------------------------------------------------------------------------------------------------|
| `400`  | protobuf/JSON malformado, caminho ou nome inválido, campo obrigatório em falta, operação não suportada                            |
| `401`  | Tipo de credencial em falta, caducado, malformado ou não permitido; cookie não devolvido através de HTTPS/proxy                   |
| `403`  | Permissão da conta, âmbito/destino do token, nível da equipa, visibilidade do repositório, modo de depuração ou função de revisão |
| `404`  | Repositório/caminho errado, recurso oculto, versão em falta, erro de espelhamento ou dados privados ocultados intencionalmente    |
| `409`  | Conflito de versão/etiqueta imutável, reserva existente, conflito de transição de estado ou decisão simultânea                    |
| `413`  | Proxy reverso ou limite de upload do servidor; verifique o tamanho da camada ou do artefacto e as definições de buffer            |
| `429`  | Controlo de taxa ou simultaneidade; honrar a orientação para novas tentativas e reduzir o trabalho paralelo                       |
| `5xx`  | Base de dados, armazenamento, upstream, assinatura, extração ou falha interna; inspecionar o registo do servidor                  |

As frases de erro em texto simples são para os humanos e podem
mudar. Utilize o estado, o corpo estruturado nativo do protocolo
e o cabeçalho de erro estável quando um for fornecido.

## Autenticação e sessões do browser

A UI de gestão utiliza o cookie HttpOnly `renop_session` . Os
pontos finais de segurança de conta privada não aceitam uma
palavra-passe, token Bearer, `Authorization: Session` ou um
valor de sessão no URL. Confirme se a origem pública é HTTPS, o
proxy encaminha o esquema e o host originais e o browser tem
permissão para devolver o cookie à mesma origem.

Para a automatização, utilize um token API com âmbito Bearer. O
seu acesso efetivo é a interseção de escopos de token,
restrições de destino, permissão atual da conta, política de
repositório e associação à equipa de pacotes. A reemissão de um
token mais amplo não repara uma conta perdida ou uma permissão
de equipa.

## Maven e Gradle

- Confirme se o URL do repositório termina no nome do repositório RenoP, e não em `/api`.
- Corresponda Maven `<server><id>` ao ID do repositório utilizado por `distributionManagement` ou pelo repositório de
  dependências.
- Utilize o nome da conta como nome de utilizador Basic e um token API com o âmbito definido como palavra-passe.
- Verifique se `groupId` está num domínio de publicação controlado pela conta e se o nível de pessoal necessário é
  presente.
- Para repositórios assinados, carregue a assinatura desanexada necessária e verifique o registo de assinatura de
  back-end em vez de
  contando apenas com um nome de ficheiro.
- Uma reimplantação de versão ou outra publicação imutável deverá falhar; não resolva isso apagando ficheiros do
  servidor.

## Cargo

- Utilizar um URL esparso com o caminho do repositório e uma barra final, por ex.
  `sparse+https://packages.example.com/crates/`.
- Execute `cargo login --registry <name>` e armazene o valor completo do token RenoP esperado por Cargo.
- Distinguir `repository:publish`, `package:create`, âmbito do ciclo de vida e gestão de equipas.
- Uma primeira publicação pode falhar com segurança quando a verificação de nomes upstream não está disponível; tente
  novamente depois de a conectividade upstream ser
  restaurado em vez de assumir que o nome foi reservado.
- Enquanto a revisão da publicação estiver pendente, o ficheiro aceite ainda não estará visível no índice esparso ou no
  catálogo público.

## npm

- Defina o registo para o caminho do repositório, e não apenas para o host. Configure um registo com âmbito separado
  quando necessário.
- Verifique a entrada exata do token gravada no utilizador ou CI `.npmrc` e não a confirme com o projeto.
- Reserve um pacote antes da primeira publicação quando a política do repositório o exigir.
- A publicação da versão é imutável. Uma versão conflituosa não é reparada através de novas tentativas com maior
  simultaneidade.
- Para um pacote espelhado, determine se a versão solicitada é conteúdo upstream ou um pacote de propriedade local antes
  alterando as definições de equipa ou dist-tag.

## Docker e OCI

- Faça login no host do registo; nomes de imagens e caminhos de repositório são fornecidos para `pull`, `push` ou Podman
  separadamente.
- Utilize um certificado fidedigno para o cliente. Configure um registo inseguro apenas para um ambiente de teste
  isolado.
- Crie ou reserve a imagem/namespace exigido pela política RenoP antes do primeiro push.
- Preservar o desafio `/v2/` e a troca `/v2/token` através do proxy inverso. Decapagem `Authorization` ou
  reescrever caminhos interrompe o fluxo Bearer.
- Quando um push falha, identifique se o objeto rejeitado é um blob, manifesto ou tag e compare o seu resumo e media
  digite com a resposta do servidor.

## Espelhos, armazenamento e proxies reversos

Uma falha de espelho pode ser um upstream `404` , um acerto de
cache negativo, uma negação de lista de permissões, uma
credencial expirada, uma falha de proxy ou uma falha de
confirmação local. Compare um pedido upstream direto do host
RenoP com o mesmo pedido através de RenoP, sem ignorar a
autorização na produção.

Para armazenamento compatível com S3, verifique o endpoint, a
região, o estilo do caminho, o bucket, o prefixo, a
sincronização do relógio, a confiança TLS e as permissões de
leitura/escrita/lista/eliminação. Para redireccionamentos
pré-assinados, teste o URL devolvido da rede do cliente. Para
armazenamento local, verifique a propriedade, o espaço livre, a
capacidade do ficheiro temporário e o comportamento de
renomeação atómica do sistema de ficheiros.

Para carregamentos grandes, desative o buffer de pedidos, remova
os limites de tamanho do corpo e estenda os tempos limite de
leitura/escrita. Confie nos cabeçalhos de encaminhamento apenas
dos proxies configurados; caso contrário, os limites de taxas e
os IPs de auditoria podem ser falsificados.

## Escalar com um caso reproduzível

Reduza a falha para um repositório, um pacote descartável e um
comando. Inclua secções de configuração editadas, estado
esperado e real e se o pedido funciona diretamente em RenoP sem
o proxy reverso. Informar quais as ações de recuperação que já
foram tentadas. Não apague a base de dados, o prefixo de
armazenamento ou a propriedade do pacote para fazer com que o
sintoma desapareça antes de a prova ser captada.

Para o comportamento do cliente específico da API, consulte
[Integração da API HTTP](../api/client-integration.md) . Para
validação da implementação, utilize a
[Lista de verificação da implementação da produção](../deployment/production-checklist.md)
.
