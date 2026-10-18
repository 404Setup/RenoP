---
title: 出站代理
order: 4
category: 配置
description: 命名 HTTP、HTTPS、SOCKS5 代理與映象獨立路由
---

# 出站代理配置

RenoP 需要通過受控出口訪問 Maven Central、crates.io、Docker、GitHub、GitLab 或 GPG 金鑰伺服器時，應配置
出站代理。程序按照路由策略複用有界 HTTP Transport。

## 配置結構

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

`selected` 是全域性預設值，留空表示直接連線。最多配置 16 個名稱唯一的代理。URL 支援 `http`、`https` 與
`socks5`，必須包含適用的主機和埠，不可包含憑據、路徑、查詢引數或片段。憑據只能寫入 `username` 和
`password`。

## 路由行為

| 選擇器   | 結果                        |
|:---------|:----------------------------|
| `""`     | 繼承全域性 `proxy.selected` |
| `direct` | 繞過全部代理                |
| 代理名稱 | 使用精確匹配的代理配置      |

修改選中代理或憑據後，相關共享客戶端會立即失效。未知代理名稱會被拒絕，不會靜默回退到直接連線。

## 映象獨立選擇

每個儲存庫映象可通過 `proxy` 覆蓋全域性路由：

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

必須繞過全域性代理的內部服務使用 `direct`。不得在映象 URL 或日誌中寫入金鑰。
