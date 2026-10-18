---
title: Cargo-Registry für Rust
order: 2
category: Anleitungen
description: Cargo-Repository erstellen, Sparse Index konfigurieren und Veröffentlichung, Eigentümerschaft und Cargodoc nutzen
---

# Anleitung zur Cargo-Registry für Rust

Erstellen Sie vor der Clientkonfiguration ein Repository mit dem Format `cargo`. Die Beispiele verwenden den Namen
`crates`. RenoP implementiert das Cargo-Sparse-Index-Protokoll und streamt Crate-Archive ohne Klonen eines Git-Indexes.

## Cargo konfigurieren (`.cargo/config.toml`)

```toml
[registries.renop]
index = "sparse+http://localhost:3000/crates/"

# Optional: replace default crates.io upstream
# [source.crates-io]
# replace-with = "renop"
# [source.renop]
# registry = "sparse+http://localhost:3000/crates/"
```

Verwenden Sie im Produktivbetrieb HTTPS. Die `config.json` des Repositorys nennt Download- und API-Routen.
Ein privates Repository setzt `auth-required` und verlangt Zugangsdaten für Index- und Crate-Lesezugriffe.

## Authentifizierung

Erstellen Sie ein eigenes, befristetes API-Token. Übliche Scopes sind `repository:read`, `repository:publish` und
`package:create` für die Erstveröffentlichung. Ergänzen Sie `package:lifecycle` für Archivierung und Yank-Vorgänge
oder `team:manage` zur Verwaltung der Eigentümer.

```bash
cargo login --registry renop
# Paste your RenoP token when prompted
```

Cargo speichert den Wert in `~/.cargo/credentials.toml`:

```toml
[registries.renop]
token = "your_renop_token"
```

Das Token wird als vollständiger Wert von `Authorization` gesendet. RenoP schränkt seine Scopes und Zielvorgaben
weiterhin auf die aktuellen Repository- und Paketteam-Berechtigungen des Kontos ein.

## Abhängigkeiten und Veröffentlichung

### Abhängigkeit hinzufügen (`Cargo.toml`)

```toml
[dependencies]
my-crate = { version = "0.1.0", registry = "renop" }
```

### Crate veröffentlichen

```bash
cargo publish --registry renop
```

Die erste erfolgreiche Veröffentlichung reserviert den normalisierten Namen und gewährt dem Herausgeber L4.
RenoP weist Namen ab, die lokal oder auf einem einschlägigen aktivierten Spiegel existieren. Ist die Upstream-Prüfung
nicht eindeutig, scheitert die Veröffentlichung sicher mit `503`, ohne das Paket zu reservieren.
Spätere Versionen erfordern die Veröffentlichungsstufe im Paketteam.

Bei aktivierter Veröffentlichungsprüfung antwortet `cargo publish` nach dem Speichern des Archivs mit `202 Accepted`.
Die Crate bleibt dem Sparse Index und dem öffentlichen Katalog fern, bis ein Repository-Moderator oder
Systemadministrator sie genehmigt. Bei `new_packages` gilt dies, solange die Crate noch keine sichtbare Version hat.
Gespiegelte Crates durchlaufen keine Veröffentlichungsprüfung.

### Suche, Yank und Unyank

```bash
# Search crates
cargo search --registry renop my-crate

# Yank a version
cargo yank --registry renop --version 0.1.0 my-crate

# Unyank
cargo yank --registry renop --undo --version 0.1.0 my-crate
```

Paketeigentümer verwalten Mitwirkende der Stufen L0–L4 und Einladungen auf der Paketseite. Gespiegelte Crates
sind als Upstream-Inhalt gekennzeichnet, haben keinen lokalen Eigentümer und erlauben nur Pull-Zugriffe.
Für eine lokale Veröffentlichung muss ein anderer, verfügbarer Name verwendet werden.

## Cargodoc

Beim Hochladen von Dokumentation prüft RenoP rustdoc und entpackt es für eine isolierte Ansicht.
Aktivieren Sie Cargodoc in den Systemeinstellungen und legen Sie dort die Größenlimits fest.

Zugriffs-URL: `http://localhost:3000/cargodoc/{repo}/{crate}/{version}/index.html`

## Ressourcensperren

Administratoren und Repository-Moderatoren können auf der Paketseite ein Paket oder eine einzelne Version sperren
und einen öffentlichen Grund auswählen. Schreibsperren verhindern Änderungen. Lesesperren beschränken zusätzlich
Metadaten auf zuständige Mitarbeiter und Mitwirkende und verhindern sämtliche Dateidownloads und Cargodoc-Vorschauen.
Mitglieder behalten Metadatenzugriff, erhalten aber keine Änderungsrechte an gesperrten Inhalten.
Das Entfernen einer manuellen Sperre lässt vorhandene Systemsperren bestehen. Eine nicht gesperrte Version kann
weiter veröffentlicht werden, wenn eine andere Version gesperrt ist; Vorgänge, die das gesamte Paket umschreiben,
bleiben jedoch blockiert.

Sperranfragen, Gründe und Antwortcodes sind in der [Cargo-API](/api/cargo) beschrieben.
