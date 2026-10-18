---
title: Datenbankkonfiguration
order: 3
category: Konfiguration
description: Verbindungen und Verbindungspools für SQLite, MySQL, PostgreSQL und ClickHouse
---

# Datenbankkonfiguration

Die Anwendungsdatenbank speichert Konten, Berechtigungen, API-Token, Sitzungen, Repositoryeinträge, Audit-Protokolle und
Nachrichten. Treiber und Verbindung werden in den Administratoreinstellungen gewählt. Das folgende YAML beschreibt
gespeicherte Felder; es ist keine anzulegende Konfigurationsdatei. Private Einstellungen und Schlüssel bleiben
unabhängig davon in `renop-settings.db`.

## SQLite als Standard

RenoP verwendet ohne externe Konfiguration eine eingebettete SQLite-Datenbank:

```yaml
database:
  driver: "sqlite3"
  dsn: "renop.db"
  max_open_conns: 25
  max_idle_conns: 25
  conn_max_lifetime_sec: 300
```

- `dsn` kann einen relativen oder absoluten Pfad zur Datenbankdatei enthalten.
- Schematabellen werden automatisch initialisiert; für nebenläufige Zugriffe wird der WAL-Modus aktiviert.

## MySQL 8.0 oder neuer

MySQL wählen, wenn die Anwendungsdatenbank als eigener Dienst laufen soll. Dieses Verbindungsbeispiel ist keine
Anleitung für mehrere Instanzen.

```yaml
database:
  driver: "mysql"
  dsn: "renop_user:password@tcp(127.0.0.1:3306)/renop_db?charset=utf8mb4&parseTime=True&loc=Local"
  max_open_conns: 50
  max_idle_conns: 10
  conn_max_lifetime_sec: 600
```

### MySQL-Anforderungen

- MySQL 8.0 oder neuer wird empfohlen.
- Verwenden Sie `utf8mb4` als Zeichensatz mit der Kollation `utf8mb4_unicode_ci` oder `utf8mb4_0900_ai_ci`.
- Schemamigrationen werden bei der ersten Verbindung automatisch ausgeführt.

## PostgreSQL

RenoP unterstützt PostgreSQL über den Treiber `jackc/pgx/v5`:

```yaml
database:
  driver: "postgres"
  dsn: "postgres://renop_user:password@127.0.0.1:5432/renop_db?sslmode=disable"
  max_open_conns: 50
  max_idle_conns: 10
  conn_max_lifetime_sec: 600
```

### DSN-Formate

PostgreSQL unterstützt das URI-Format und das Schlüssel-Wert-Format:

- **URI**: `postgres://username:password@host:port/dbname?sslmode=disable`
- **Schlüssel-Wert**: `host=127.0.0.1 port=5432 user=renop_user password=password dbname=renop_db sslmode=disable`

## ClickHouse 26.9 oder neuer

RenoP verwendet die native API `clickhouse.Open` aus `clickhouse-go/v2`, nicht den `database/sql`-Adapter. Die
Anwendungsdatenbank vor dem Start anlegen:

```yaml
database:
  driver: "clickhouse"
  dsn: "clickhouse://renop_user:password@127.0.0.1:9000/renop_db?compress=lz4"
  max_open_conns: 8
  max_idle_conns: 4
  conn_max_lifetime_sec: 600
```

Der offizielle ClickHouse-Build muss `EmbeddedRocksDB` enthalten. RenoP erstellt veränderbare Schlüssel-Wert-Tabellen
mit materialisierten, kollisionsfreien zusammengesetzten Schlüsseln und setzt Zeilenänderungen als synchrone native
Mutationen um. Da ClickHouse 26.9 keine Transaktionen über mehrere Anweisungen unterstützt, serialisiert RenoP
Schreibvorgänge und speichert dauerhafte Snapshots auf Zeilenebene. Eine unterbrochene Transaktion wird beim nächsten
Start anhand ihres Journals zurückgerollt. ClickHouse Cloud wird von diesem Speichermodus nicht unterstützt. Die
Go-Treiberversion ist in `go.mod` festgelegt. Die gewählte ClickHouse-Version vor der Bereitstellung mit isolierten
Datenbank-Vertragstests prüfen.

## Parameter des Verbindungspools

| Parameter               | Standard | Beschreibung                                                                    |
|:------------------------|:---------|:--------------------------------------------------------------------------------|
| `max_open_conns`        | `25`     | Maximale Anzahl offener Datenbankverbindungen                                   |
| `max_idle_conns`        | `25`     | Maximale Anzahl ungenutzter Verbindungen im Pool                                |
| `conn_max_lifetime_sec` | `300`    | Maximale Lebensdauer in Sekunden, bevor ungenutzte Verbindungen erneuert werden |
