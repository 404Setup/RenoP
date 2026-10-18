---
title: Konfigurationsübersicht
order: 1
category: Konfiguration
description: Konfigurationsdateien, Servereinstellungen, Speicher, Proxys, Erscheinungsbild und Updates
---

# Konfigurationsübersicht

RenoP speichert Systemeinstellungen in der privaten SQLite-Datenbank `renop-settings.db`, deren Pfad über
`RENOP_SETTINGS_DB` gewählt wird. Bearbeiten Sie sie auf den Einstellungsseiten für Administratoren, einschließlich
Listener-IP und -Port sowie Verbindung zur Anwendungsdatenbank. Listener-Änderungen verlangen einen Neustart.
Rechtliche Dokumente gehören zum Frontend, Indexsteuerung zum Speicher. Die folgenden Beispiele beschreiben
gespeicherte Felder; erstellen oder bearbeiten Sie keine YAML-Konfigurationsdatei.

Die Einstellungsnavigation gruppiert Erscheinungsbild und Richtlinien, Konten und Anmeldung, Veröffentlichung,
Speicher und Cache, Dienst und Netzwerk sowie E-Mail. Unterseiten behalten unabhängige Entwürfe und Speichervorgänge.

Nur beim ersten Start wird eine vorhandene `config.yaml` beziehungsweise `RENOP_CONFIG` importiert und nach dem
Commit archiviert. Spätere Starts verwenden ausschließlich den Datenbanksnapshot. Sichern Sie Einstellungsdatenbank
und Anwendungsdatenbank; die Verschlüsselungsschlüssel liegen in der Einstellungsdatenbank.

## Konfigurationsdateien

| Datei               | Abweichende Einstellung | Zweck                                                                      |
|:--------------------|:------------------------|:---------------------------------------------------------------------------|
| `renop-settings.db` | `RENOP_SETTINGS_DB`     | Server, Datenbank, Vorschauen, Proxy, Frontend, Audit und Updater          |
| Datenbank           | Datenbank-DSN           | Repository-Engines, Sichtbarkeit, Spiegel, Maven-Richtlinien und S3        |
| `index.json`        | `RENOP_INDEX`           | Dauerhafter Dateiindex-Snapshot, bei Bedarf aus dem Speicher neu aufgebaut |

Konten, API-Tokens, Sitzungen, Teams, Auditprotokolle und Nachrichten sind Datenbankdatensätze und werden nicht
in YAML konfiguriert. Einstellungs- und Datenbanksicherungen dürfen nur vom Dienstkonto gelesen werden,
da sie Zugangsdaten enthalten können.

Repository-Definitionen gehören zur Datenbanksicherung. Alte YAML-Dateien werden nur importiert, wenn die Datenbank
noch keine Repository-Konfiguration enthält; sie können einen vorhandenen Snapshot nicht überschreiben.
Bewahren Sie Migrationsarchive getrennt auf, falls ein Rollback auf eine ältere RenoP-Version nötig ist.

## Gespeicherte Einstellungsfelder

### Speicher und Dokumentationsvorschauen

```yaml
storage_path: "storage"
enable_javadoc_preview: true
javadoc_extract_path: ""
max_javadoc_size_mb: 48
enable_cargodoc_preview: true
cargodoc_extract_path: ""
max_cargodoc_size_mb: 128
```

Bei leerem Entpackpfad wird das Cache-Verzeichnis der Plattform verwendet. Beim Entpacken werden Pfade
und Größenlimits geprüft, bevor Inhalte über `/javadoc` oder `/cargodoc` bereitgestellt werden.

### Netzwerk und Sicherheit unter `server`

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

`domains` liefert öffentliche Hostnamen und die standardmäßigen CORS-Hosts. `cors_origins` kann genaue Origins,
Hosts oder Wildcard-Hosts ergänzen; `*` erlaubt jede Origin. Weitergeleiteten Client-IP-Headern wird nur vertraut,
wenn der unmittelbare Verbindungspartner zu `trusted_proxies` passt. Host, Port, TLS, Debugmodus und einige
Cache-Änderungen erfordern einen Neustart.

GitHub OAuth wird ebenfalls unter `server.github_oauth` gespeichert. Konfigurieren Sie Client-ID und das
nur schreibbare Geheimnis über die Oberfläche.

Andere [OAuth-Anbieter](../security/oauth-login.md) werden über `server.oauth_providers` eingerichtet.
Der Administratoreditor stellt offizielle Vorlagen bereit, schreibt Zugangsdaten, ohne sie zurückzugeben,
und wendet Änderungen sofort auf neue Autorisierungen an.

### Datenbankverbindung unter `database`

```yaml
database:
  driver: "sqlite3"
  dsn: "renop.db"
  max_open_conns: 25
  max_idle_conns: 25
  conn_max_lifetime_sec: 300
```

Unterstützte Treiber sind `sqlite3` beziehungsweise `sqlite`, `mysql`, `postgres` und natives `clickhouse`.
Siehe [Datenbankkonfiguration](./database.md).

### Ausgehendes Routing unter `proxy`

```yaml
proxy:
  selected: ""
  proxies:
    - name: "corp_proxy"
      url: "http://proxy.internal:8080"
      username: ""
      password: ""
```

Die Liste unterstützt bis zu 16 HTTP-, HTTPS- oder SOCKS5-Proxys.
Siehe [Konfiguration ausgehender Proxys](./outbound-proxy.md).

### Erscheinungsbild unter `frontend`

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

URLs für das Erscheinungsbild werden vor der Nutzung geprüft. Hintergrundbilder müssen die konfigurierten
WebP- und Größenrichtlinien erfüllen. `font_preset` akzeptiert `system`, `inter`, `noto_sans`, `open_sans`,
`source_sans` oder `custom`. Vorlagen verwenden lokal installierte Schriftarten. Ein eigener Wert kann direkt
auf WOFF2, WOFF oder TTF oder auf eine Google-Fonts-CSS-URL verweisen. Die Schrift wird asynchron geladen
und erst nach Verfügbarkeit der Hauptschriftfamilie aktiviert; sie blockiert die erste Darstellung nicht.

### Updater-Richtlinie unter `updater`

```yaml
updater:
  channel: "release"
  mode: "manual"
```

`channel` ist `release` oder `nightly`. `mode` ist `manual`, `auto_check` oder `auto_install`.
Automatische Prüfungen werden vom prozessweiten Scheduler zusammengeführt; Ergebnisse gehen über
das Nachrichtencenter an Administratoren.

[Rechtliche Dokumente und Cookie-Auswahl](./legal.md)
