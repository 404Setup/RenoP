---
title: Proxy de saída
order: 4
category: Configuração
description: Proxies HTTP, HTTPS e SOCKS5 nomeados e encaminhamento por espelho
---

# Configuração de proxy de saída

Configure proxies de saída quando RenoP necessitar de atingir
Maven Central, crates.io, registos Docker, GitHub, GitLab ou
servidores de chaves GPG através de um caminho de saída
controlado. O processo partilha transportes HTTP limitados por
política de encaminhamento.

## Esquema de configuração

```yaml
proxy:
  selected: "corp_http"
  proxies:
    - name: "corp_http"
      url: "http://10.0.0.1:8080"
      username: "proxy-user"
      password: "proxy-password"
    - name: "socks_proxy"
      url: "socks5://10.0.0.2:1080"
      username: ""
      password: ""
```

`selected` é a norma global. Um valor vazio significa acesso
direto. São aceites no máximo 16 proxies nomeados. Os nomes
devem ser únicos. Os URLs suportados `http` , `https` ou
`socks5` devem incluir um host e uma porta apropriados e não
devem conter credenciais, caminhos, consultas ou fragmentos.
Coloque as credenciais apenas em `username` e `password` .

## Comportamento de encaminhamento

| Seletor          | Resultado                                 |
|:-----------------|:------------------------------------------|
| `""`             | Herdar o valor global `proxy.selected`    |
| `direct`         | Ignorar todos os proxy                    |
| Um nome de proxy | Utilize este proxy configurado exatamente |

A alteração do proxy ou das credenciais selecionadas invalida os
clientes agrupados relevantes. Um seletor desconhecido é
rejeitado em vez de regressar silenciosamente ao acesso direto.

## Selecção por espelho

Cada espelho do repositório pode substituir a rota global pelo
seu campo `proxy` :

```yaml
repositories:
  releases:
    name: releases
    format: maven
    mirrors:
      - name: "maven-central"
        url: "https://repo1.maven.org/maven2"
        proxy: "corp_http"
      - name: "internal"
        url: "https://mirror.internal/maven"
        proxy: "direct"
      - name: "default-route"
        url: "https://plugins.gradle.org/m2"
        proxy: ""
```

Utilize `direct` para serviços internos que nunca devem passar
pelo proxy global. Mantenha os segredos longe de URLs e registos
espelhados.
