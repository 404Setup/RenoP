---
title: Pools de tráfego e cartões de reset
order: 20
category: Referência API
description: Descarregue quotas, penalizações de risco de PI, registos de dedução e cartões de redefinição de conta
---

# Pools de tráfego e cartões de reset

Todos os terminais utilizam o binário protobuf de
`proto/api/v1/api.proto` ; pedidos e respostas utilizam
`application/x-protobuf` . Os cartões de reposição e os registos
de dedução requerem um cookie de sessão do navegador. Os
administradores criam cartões e inspecionam os logs; os
utilizadores reivindicam e utilizam cartões apenas para a sua
própria conta.

## Cotas e informação IP

Configure quotas finitas autenticadas e anónimas em Definições →
Serviço e Rede → Tráfego. As definições de informação IP
suportam os modos desativados, MMDB e API do fornecedor. As
chaves API armazenadas são apenas de escrita. O tempo limite de
inatividade de transferência é configurável em segundos e o
predefinido é 30. As alterações de capacidade preservam a
utilização consumida: a capacidade restante é
`max(0, new capacity - used capacity)` .

A limitação melhorada é opcional e requer informações IP
ativadas e quotas globais finitas. As contas ilimitadas estão
isentas. Desativar as informações IP ou tornar ambas as camadas
globais ilimitadas desativa a limitação melhorada. Os
sinalizadores de proxy ou de abuso reduzem permanentemente um
conjunto de IP anónimo para 20% por predefinição, incluindo
redefinições de janela posteriores. A percentagem anónima é
configurável.

Para contas autenticadas, sete dias de utilização de IP de risco
aplicam um fator de 60%. Continuar a utilização arriscada
durante 31 dias a partir da primeira penalização aplica um fator
adicional de 50%. A cada 18 dias em IPs limpos remove uma
penalização ativa. Um retorno após inatividade executa no máximo
uma remoção pendente, e não múltiplas remoções acumuladas. Após
a última remoção, aplica-se uma observação adicional de 14 dias.
A utilização de IP arriscado durante a recuperação ou observação
restaura as penalizações removidas e acrescenta um fator de 30%,
até três penalizações. Assim `200 GB × 60% × 50% × 30% = 18 GB`
.

Os IPs de alojamento partilham um pool adicional com a rede
declarada pelo fornecedor quando o prefixo exato é compatível.
Os multiplicadores IPv4 /24, /23 e /16 estão normalizados como
120, 200 e 1200 e são configuráveis. Os multiplicadores IPv6
/64, /56, /48 e /32 estão fixados em 2, 28, 48 e 300. Outros
prefixos não criam conjuntos partilhados. A multiplicação da
capacidade satura em vez de transbordar.

## Registos de dedução

Os administradores podem listar as deduções de download, retidas
por 14 dias. Os registos incluem a conta autenticada, IP,
ficheiro, repositório, caminho de pedido, bytes deduzidos,
threads de download ativos e estado de download retomado. Os
reembolsos de download interrompido atualizam o mesmo registo. A
paginação devolve um opaco `next_cursor` .

| Método  | Ponto final                          | Finalidade                                                |
|:--------|:-------------------------------------|:----------------------------------------------------------|
| OBTER   | `/api/traffic-quota`                 | Conta à ordem ou quota de IP anónima                      |
| OBTER   | `/api/traffic-quota/logs`            | Registo de dedução do administrador com opcional `cursor` |
| OBTER   | `/api/settings/ip-database`          | Definições de informações de IP do administrador          |
| COLOCAR | `/api/settings/ip-database`          | Atualização `IPDatabaseConfig`                            |
| POSTAR  | `/api/settings/ip-database/mmdb`     | Carregar MMDB utilizando dados de formulário multipart    |
| OBTER   | `/api/settings/domain/traffic_limit` | Configurações de tráfego de administrador                 |
| COLOCAR | `/api/settings/domain/traffic_limit` | Atualização `TrafficLimitConfig`                          |

## Redefinir cartões

Os administradores criam uma CDKEY, entregam-na numa conta ou
entregam-na em todas as contas qualificadas. A visualização do
CDKEY requer confirmação antes de reclamar; não reserva o
cartão. Os cartões bancários permanecem na conta até serem
utilizados ou expirarem. Os cartões de reinicialização total são
ativados atomicamente quando são recebidos. Uma expiração zero
do cartão significa nenhuma expiração. O tráfego global
ilimitado impede a criação, entrega, reivindicação e utilização.
Os utilizadores ilimitados não podem receber nenhum cartão. Os
CDKEY são armazenados como hashes e os sinistros simultâneos não
podem emitir o mesmo cartão duas vezes.

| Tipo                    | Efeito                                                                                         |
|:------------------------|:-----------------------------------------------------------------------------------------------|
| `penalty`               | Remover uma a três penalidades ativas; remover tudo também termina a observação                |
| `hourly`                | Repor o pool horário                                                                           |
| `daily`                 | Redefinir pools horários e diários                                                             |
| `monthly`               | Redefinir pools horários, diários e mensais                                                    |
| `complete`              | Repor todos os pools de tráfego, penalizações e observação                                     |
| `traffic_credit`        | Adicionar bytes empilháveis ​​​​por hora, diariamente e mensalmente                                |
| `publication_reset`     | Redefinir a utilização da publicação da conta, não a utilização da equipa                      |
| `publication_credit`    | Adicione permissões de ficheiros empilháveis, bytes de armazenamento e contagem de publicações |
| `publication_unlimited` | Tornar a publicação da conta ilimitada; não é possível empilhar                                |
| `unlimited`             | Torne o tráfego da conta ilimitado e remova todas as penalizações; não é possível empilhar     |

Benefícios extra utilizam `extra_validity_seconds` ; zero
significa permanente. A expiração reduz a capacidade, ao mesmo
tempo que preserva o uso. Os benefícios da publicação pertencem
ao ID da conta imutável e nunca afetam as quotas da equipa
armazenadas separadamente.

| Método | Ponto final                           | Finalidade                                                     |
|:-------|:--------------------------------------|:---------------------------------------------------------------|
| OBTER  | `/api/traffic-quota/cards`            | Listar cartões bancários disponíveis para conta à ordem        |
| POSTAR | `/api/traffic-quota/cards`            | Criar ou entregar `TrafficResetCardRequest` como administrador |
| POSTAR | `/api/traffic-quota/cards/claim`      | Visualizar ou confirmar `TrafficResetCardClaim`                |
| POSTAR | `/api/traffic-quota/cards/{card}/use` | Consumir um cartão bancário uma vez                            |

Os cartões inválidos, expirados, consumidos ou incompatíveis
retornam `409` com
`X-Renop-Error-Code: traffic_card_unavailable` . Os corpos de
criação e de reivindicação estão limitados a 4.096 bytes. As
operações com falha não consomem um cartão nem atualizam
parcialmente as piscinas.
