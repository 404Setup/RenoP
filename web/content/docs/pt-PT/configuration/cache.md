---
title: Back-ends de cache
order: 5
category: Configuração
description: Memória, Redis e Valkey caches com invalidação segura de credenciais
---

# Back-ends de cache

RenoP o predefinido é cache de memória. Os administradores podem
selecionar Redis ou Valkey nas definições de serviço. As
alterações de back-end entram em vigor após uma reinicialização.

## Configuração

```yaml
cache:
  mode: memory
  address: localhost:6379
  username: ""
  password: ""
  database: 0
  tls: false
  timeout_ms: 1000
```

`mode` aceita `memory` , `redis` ou `valkey` . Utilize
`host:port` para `address` , incluindo os parêntesis rectos em
torno dos hosts IPv6. O nome de utilizador é opcional;
autenticação por palavra-passe e TLS são suportados. O TLS
valida o certificado do servidor. O número da base de dados deve
estar entre 0 e 65535 e deve existir no serviço selecionado.
`timeout_ms` aceita 10 a 10.000 milissegundos e aplica-se a
operações de ligação, espera de pool, leitura e escrita. O pool
tem no máximo oito ligações. A inicialização requer uma cache
externa acessível quando um modo externo é configurado.

## Dados armazenados em cache

O back-end aplica-se ao conteúdo de metadados de artefactos,
metadados Maven analisados, resultados de autenticação, conta de
base de dados, pesquisas de sessão, perfil e identidade,
políticas de cache de repositório derivadas, tokens upstream
Docker e cargas úteis de ativos de SPA. O shell HTML gerado
também utiliza o backend selecionado. O armazenamento de base de
dados, sessões ao vivo, bloqueios, sockets e trabalhadores
mantêm a sua propriedade e persistência existentes.

Os valores externos são encriptados e autenticados com uma chave
privada do processo. As chaves de cache são opacas; credenciais
e os caminhos de pedido não aparecem neles. Os índices locais
retêm os campos necessários para a remoção limitada e
invalidação dirigida. A revogação descarta estas referências
mesmo quando a eliminação remota falha e as cargas de
autenticação obsoletas não conseguem recarregar uma cache
invalidada.

As capacidades de cache existentes e as regras de expiração
lógica permanecem aplicadas. A capacidade de carga útil da cache
de ficheiros ainda segue `server.file_cache_size_mb` . Cada
valor externo está limitado a 2 MiB e expira em 24 horas;
entradas de ficheiros, políticas e SPA expiram após uma hora.
Configure o limite de memória e a política de dump do próprio
servidor de cache para o orçamento total de memória pretendido.
RenoP não altera as definições do servidor partilhado.

Uma reinicialização de cache, dump, entrada em falta, texto
cifrado inválido ou falha de ligação de tempo de execução
regressam à base de dados, armazenamento ou gerador
proprietário. As falhas de ligação ignoram a cache partilhada
durante cinco segundos antes de tentar novamente. Uma
reinicialização RenoP cria um novo namespace e chave; valores
antigos expiram naturalmente. Nenhum valor de cache é oficial.

## API de administração

```http
GET /api/settings/cache
PUT /api/settings/cache
POST /api/settings/cache/test
```

Estes terminais requerem um administrador do sistema ou um token
`admin:settings` autorizado. As respostas GET e PUT nunca
devolvem a palavra-passe armazenada. `password_configured`
indica se existe; `restart_required: true` significa que as
alterações requerem reinicialização RenoP. Uma palavra-passe
vazia preserva a palavra-passe armazenada;
`clear_password: true` remove-o.

O PUT aceita os campos mostrados acima. O endpoint de teste
aceita as mesmas definições, preserva uma palavra-passe omitida
e verifica a ligação sem guardar. Os corpos de solicitação estão
limitados a 8 KiB. Os erros estáveis ​​​​incluem
`cache_settings_invalid` , `cache_settings_save_failed` e
`cache_connection_failed` .

A conta de cache necessita de acesso PING, SET, GETRANGE e DEL
para `renop:*` , para além dos comandos de autenticação/seleção
de base de dados exigidos pelo seu servidor. A descoberta de
sentinela e cluster não é configurada por estes endpoints.

As caches de leitura de base de dados reúnem pesquisas e erros
remotos simultâneos. A E/S remota é executada fora dos bloqueios
de shard. A invalidação separa novos pedidos de cargas em curso
mais antigas e evita que valores obsoletos voltem a preencher a
cache. A revogação de credenciais continua a depender de
metadados de invalidação locais limitados.

As pesquisas negativas de índice e os registos de índice nativo
analisados também utilizam o back-end selecionado. A associação
a ficheiros/diretórios, blocos de publicações pendentes e
referências de conteúdos privados continuam a ser oficiais
localmente. A falha na cache torna-se um erro; não pode remover
um ficheiro instalado nem expor uma publicação pendente.

As chaves de cache e os metadados de entrada têm um orçamento
separado e limitado, com um mínimo de 4 KiB. Valores vazios e
caminhos longos não podem ignorar o dump.
