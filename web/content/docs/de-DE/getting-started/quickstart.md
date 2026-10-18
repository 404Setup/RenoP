---
title: Schnellstart
order: 3
category: Erste Schritte
description: Erster Start, Administratorkonto, Zustandsprüfung und Repository-Erstellung
---

# Schnellstart

## Server starten

Beim ersten Start legt RenoP den Superadministrator `admin` in der Datenbank an. Setzen Sie sein Passwort ausdrücklich:

```bash
# Linux / macOS
RENOP_DEFAULT_ADMIN_PASSWORD='your-admin-password' ./renop

# Windows (PowerShell)
$env:RENOP_DEFAULT_ADMIN_PASSWORD='your-admin-password'
.\renop.exe
```

Ohne diese Variable erzeugt RenoP ein zufälliges Passwort und gibt es einmal auf stdout aus. Speichern Sie es sofort
und öffnen Sie anschließend `http://localhost:3000`. Standardmäßig lauscht der Dienst auf `0.0.0.0:3000`.
Verwenden Sie im Produktivbetrieb TLS oder einen vertrauenswürdigen Reverse Proxy.

## Repositories erstellen

Eine neue Installation beginnt mit einer leeren Repository-Liste. Melden Sie sich als Administrator an und erstellen
Sie jedes Repository ausdrücklich in der Repository-Verwaltung. Wählen Sie Namen, Protokoll, Sichtbarkeit, Speicher
und Veröffentlichungsregeln, bevor Sie Clients konfigurieren. `releases`, `snapshots` und `private` sind Beispiele,
keine automatisch angelegten Pfade. Für Maven, npm, Cargo, Docker, Conan, Conda, APK, apt, rpm/yum und `files`
gilt derselbe ausdrückliche Einrichtungsablauf.

Repository-Definitionen werden in der Anwendungsdatenbank gespeichert. Eine vorhandene `repositories.yaml` wird
nur importiert, wenn diese Datenbank noch keine gespeicherten Repository-Einstellungen enthält, und danach archiviert.
Eine bewusst leer gespeicherte Liste bleibt auch nach einem Neustart leer. Änderungen an der archivierten YAML-Datei
ändern die laufende Konfiguration nicht.

Docker-Images und npm-Pakete müssen vor dem Push auf der jeweiligen Repository-Seite reserviert werden.
Cargo-Namen werden erst nach erfolgreicher Upstream-Namensprüfung angelegt. Für Maven-Veröffentlichungen ist
zusätzlich eine verifizierte Domäne erforderlich, die über das Kontomenü eingerichtet wird.

## Zustand prüfen

```bash
curl -s http://localhost:3000/api/status/health
# Output: "UP"
```

`/api/status/instance` liefert Laufzeitmetriken als Protobuf. Ein erfolgreicher Zustandscheck bestätigt nur, dass der
Prozess antwortet. Prüfen Sie Datenbank und konfigurierten Speicher mit einer echten authentifizierten Operation,
bevor Sie Produktivverkehr zulassen.

## Wichtige Umgebungsvariablen

| Variable                       | Standard            | Zweck                                                                |
|:-------------------------------|:--------------------|:---------------------------------------------------------------------|
| `RENOP_SETTINGS_DB`            | `renop-settings.db` | Pfad der Hauptkonfiguration                                          |
| `RENOP_REPOSITORIES`           | `repositories.yaml` | Pfad für den Altimport; nach Initialisierung der Datenbank ignoriert |
| `RENOP_INDEX`                  | `index.json`        | Pfad des dauerhaft gespeicherten Dateiindex-Snapshots                |
| `RENOP_DEFAULT_ADMIN_PASSWORD` | Einmal erzeugt      | Anfangspasswort für `admin`, wenn das Konto noch nicht existiert     |

Konten, Sitzungen, Teams, API-Tokens, Auditprotokolle und Nachrichten sind Datenbankdaten und haben keine
Umgebungsvariablen für YAML-Pfade.

## Nächste Schritte

- [Konfigurationsübersicht](../configuration/overview.md) — TLS, Datenbank, Proxy, Vorschauen und Updater
- [Repositories und Spiegel](../configuration/repositories.md) — Engines, Sichtbarkeit, Upstreams, Migration und S3
- [Maven und Gradle](../guides/maven-client.md) — Veröffentlichungsdomäne verifizieren und JVM-Clients einrichten
- [Cargo-Registry](../guides/cargo-registry.md) — Cargo-Repository erstellen und Crates veröffentlichen
- [Docker-Registry](../guides/docker-registry.md) — Images vor dem Push anlegen und Docker oder Podman konfigurieren
- [npm-Registry](../guides/npm-registry.md) — Pakete reservieren und npm-kompatible Clients einrichten
