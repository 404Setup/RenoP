---
title: Ausgehender Proxy
order: 4
category: Konfiguration
description: Benannte HTTP-, HTTPS- und SOCKS5-Proxys sowie Routing pro Spiegel
---

# Ausgehenden Proxy konfigurieren

Konfigurieren Sie ausgehende Proxys, wenn RenoP Maven Central, crates.io, Docker-Registries, GitHub, GitLab oder
GPG-Schlüsselserver über einen kontrollierten Netzwerkweg erreichen muss. Der Prozess teilt begrenzte HTTP-Transports
entsprechend der jeweiligen Routingrichtlinie.

## Konfigurationsschema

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

`selected` bestimmt den globalen Standard. Ein leerer Wert bedeutet direkten Zugriff.
Es werden höchstens 16 benannte Proxys angenommen; die Namen müssen eindeutig sein.
URLs unterstützen `http`, `https` und `socks5`, benötigen einen passenden Host und Port und dürfen keine
Zugangsdaten, Pfade, Abfragen oder Fragmente enthalten. Zugangsdaten gehören ausschließlich in `username` und
`password`.

## Routingverhalten

| Auswahl       | Ergebnis                                          |
|:--------------|:--------------------------------------------------|
| `""`          | Den globalen Wert von `proxy.selected` übernehmen |
| `direct`      | Alle Proxys umgehen                               |
| Ein Proxyname | Genau den konfigurierten Proxy verwenden          |

Eine Änderung des ausgewählten Proxys oder seiner Zugangsdaten macht die betreffenden gepoolten Clients ungültig.
Eine unbekannte Auswahl wird abgewiesen, statt unbemerkt auf direkten Zugriff zurückzufallen.

## Auswahl pro Spiegel

Jeder Repository-Spiegel kann die globale Route mit seinem Feld `proxy` überschreiben:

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

Verwenden Sie `direct` für interne Dienste, deren Verkehr niemals über den globalen Proxy laufen darf.
Halten Sie Geheimnisse aus Spiegel-URLs und Protokollen heraus.
