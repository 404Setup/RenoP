---
title: Limitação e defesa de taxa
order: 12
category: Referência API
description: Algoritmos de limitação de taxa, deteção de anomalias e políticas de defesa de IP
---

# Limitação e defesa de taxa

RenoP implementa a limitação de taxa multicamada e mitigação de
anomalias para proteger os serviços contra força bruta, negação
de serviço e scraping.

## Limitação de taxa anónima

Para IPs de clientes não autenticados, os pedidos são governados
por um algoritmo de token bucket de janela deslizante:

- **Downloads de artefactos públicos**: Limites de taxas generosos.
- **Pesquisa e Metadados**: Limites mais rígidos; exceder os limites produz `429 Too Many Requests`.

## Falhas repetidas de autenticação e proibições de IP

- Credenciais com falha ou tentativas de login que retornam `401 Unauthorized` ou `403 Forbidden` são contabilizadas por
  IP.
- Após 10 falhas, os pedidos subsequentes retornam `403 Forbidden`. O contador expira cinco minutos após o último
  falha contada; os pedidos rejeitados não estendem esse intervalo.
- Desafios de permissões anónimos e negações de permissões para sessões válidas não contam. Páginas frontend e estáticas
  ativos permanecem acessíveis.

## Limites de concorrência (`max_active_requests`)

Configure `server.max_active_requests` nas definições do sistema (padrão: 512):

- Quando os pedidos simultâneos ativos em trânsito atingem este limite, os pedidos recebidos recebem
  `503 Service Unavailable`.

## Proxies fiáveis

Quando colocado atrás de proxies reversos ou CDNs, defina
`server.trusted_proxies` e `server.cdn_ip_header` nas definições
do sistema para que a limitação de taxa avalie os IPs dos
clientes reais em vez dos IPs de proxy.
