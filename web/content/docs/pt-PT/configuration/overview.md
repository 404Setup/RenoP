---
title: Visão geral da configuração
order: 1
category: Configuração
description: Ficheiros de configuração, configurações de servidor, armazenamento, proxies, identidade visual e atualizações
---

# Visão geral da configuração

RenoP armazena as definições do sistema na base de dados SQLite
privada `renop-settings.db` , selecionada por
`RENOP_SETTINGS_DB` . Edite-os nas páginas de definições do
administrador, incluindo o IP/porta do listener e a ligação à
base de dados da aplicação. As alterações do ouvinte requerem
uma reinicialização. Os documentos legais fazem parte do
Frontend; os controlos de índice fazem parte do armazenamento.
Os exemplos abaixo descrevem campos guardados; não crie ou edite
um ficheiro de configuração YAML.

A navegação nas definições agrupa o aspeto e as políticas, as
contas e o início de sessão, a publicação, o armazenamento e a
cache, o serviço e a rede e o correio. As subpáginas retêm
rascunhos e guardas independentes.

Apenas na primeira inicialização, um `config.yaml` (ou
`RENOP_CONFIG` ) existente é importado e arquivado após a
confirmação. As inicializações posteriores utilizam
exclusivamente o instantâneo da base de dados. Faça cópias de
segurança da base de dados de definições e do banco de dados da
aplicação; as chaves de encriptação são mantidas na base de
dados de configurações.

## Ficheiros de configuração

| Arquivo             | Substituir           | Finalidade                                                                                             |
|:--------------------|:---------------------|:-------------------------------------------------------------------------------------------------------|
| `renop-settings.db` | `RENOP_SETTINGS_DB`  | Servidor, base de dados, vistas, proxy, frontend, auditoria e atualizador                              |
| Base de dados       | DSN da base de dados | Mecanismos de repositório, visibilidade, espelhos, política Maven e S3                                 |
| `index.json`        | `RENOP_INDEX`        | Instantâneo de índice de ficheiro persistente reconstruído a partir do armazenamento quando necessário |

As contas, os tokens de API, as sessões, as equipas, os registos
de auditoria e as mensagens são registos de base de dados. Não
estão configurados em YAML. Mantenha as definições e os backups
da base de dados legíveis apenas pela conta de serviço, uma vez
que podem conter credenciais.

As definições de repositório fazem parte do backup da base de
dados. O YAML legado é importado apenas quando a base de dados
não possui configuração de repositório; não pode substituir um
instantâneo existente. Preservar qualquer ficheiro de migração
separadamente se for necessária a reversão para uma versão mais
antiga RenoP.

## Campos de definições guardadas

### Visualizações de armazenamento e documentação

```yaml
storage_path: "storage"
enable_javadoc_preview: true
javadoc_extract_path: ""
max_javadoc_size_mb: 48
enable_cargodoc_preview: true
cargodoc_extract_path: ""
max_cargodoc_size_mb: 128
```

Um caminho de extração vazio utiliza o diretório de cache da
plataforma. A extração valida os caminhos e os limites de
tamanho antes de o conteúdo ser exposto através de `/javadoc` ou
`/cargodoc` .

### `server` rede e segurança

```yaml
server:
  host: "0.0.0.0"
  port: 3000
  ssl_enabled: false
  ssl_cert_path: ""
  ssl_key_path: ""
  domains: ["localhost"]
  cors_origins: []
  file_cache_size_mb: 16
  max_active_requests: 512
  trusted_proxies: []
  cdn_ip_header: "X-Forwarded-For"
  debug_mode: false
  gpg:
    key_servers: ["https://keys.openpgp.org", "https://keyserver.ubuntu.com"]
```

`domains` fornece nomes de host públicos e hosts CORS padrão.
`cors_origins` pode adicionar origens exatas, hosts ou hosts
wildcard; `*` permite todas as origens. Os cabeçalhos IP do
cliente encaminhados são fiáveis ​​apenas quando o peer imediato
corresponde a `trusted_proxies` . O host, a porta, o TLS, o modo
de depuração e algumas alterações de cache requerem
reinicialização.

GitHub OAuth também está armazenado em `server.github_oauth` ;
configure o seu ID de cliente e o segredo apenas de escrita na
UI.

Outros [OAuth fornecedores](../security/oauth-login.md) são
configurados através de `server.oauth_providers` . O editor do
administrador fornece predefinições oficiais, grava as
credenciais sem as devolver e aplica as alterações a novas
autorizações imediatamente.

### Ligação `database`

```yaml
database:
  driver: "sqlite3"
  dsn: "renop.db"
  max_open_conns: 25
  max_idle_conns: 25
  conn_max_lifetime_sec: 300
```

Os drivers suportados são `sqlite3` (ou `sqlite` ), `mysql` ,
`postgres` e nativo `clickhouse` . Consulte
[Configuração da Base de Dados](./database.md) .

### `proxy` encaminhamento de saída

```yaml
proxy:
  selected: ""
  proxies:
    - name: "corp_proxy"
      url: "http://proxy.internal:8080"
      username: ""
      password: ""
```

A lista suporta até 16 proxies HTTP, HTTPS ou SOCKS5. Consulte
[Configuração do proxy de saída](./outbound-proxy.md) .

### Identidade visual `frontend`

```yaml
frontend:
  id: "renop"
  title: "RenoP Package Registry"
  description: "Self-hosted package repository"
  organization_website: ""
  organization_logo: "/svg/logo.svg"
  background_url: ""
  font_preset: "system"
  font_url: ""
  icp_license: ""
  public_security_filing: ""
```

Os URLs de marca são validados antes da sua utilização. As
imagens de fundo devem satisfazer o WebP configurado e a
política de tamanho. `font_preset` aceita `system` , `inter` ,
`noto_sans` , `open_sans` , `source_sans` ou `custom` . As
predefinições utilizam fontes instaladas localmente. Um valor
personalizado pode ser um recurso WOFF2, WOFF ou TTF direto ou
um URL CSS do Google Fonts. É procurado de forma assíncrona e é
ativado apenas após o carregamento da sua família primária, pelo
que não bloqueia a renderização inicial.

### Política `updater`

```yaml
updater:
  channel: "release"
  mode: "manual"
```

`channel` é `release` ou `nightly` . `mode` é `manual` ,
`auto_check` ou `auto_install` . As verificações automáticas são
agrupadas pelo agendador de todo o processo; os resultados da
atualização são entregues aos administradores através do centro
de mensagens.

[Documentos legais e opções de cookies](./legal.md)
