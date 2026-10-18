---
title: Cargo-Registry-API
order: 5
category: API-Referenz
description: Sparse-Index, Veröffentlichung, Downloads und Ressourcensperren für Cargo
---

# Cargo-Registry-API

## Sparse-Index-Konfiguration

- **Pfad**: `GET /{repo}/config.json` oder `GET /{repo}/index/config.json`
- **Authentifizierung**: Bei privaten Registries erforderlich.

### JSON-Antwort

```json
{
  "dl": "http://localhost:3000/{repo}/api/v1/crates",
  "api": "http://localhost:3000/{repo}",
  "auth-required": false
}
```

---

## Sparse-Index-Eintrag

- **Pfad**: `GET /{repo}/index/{prefix}/{crate_name}`
- **Beschreibung**: Liefert Crate-Metadaten als zeilenweise JSON-Datensätze nach den üblichen Cargo-Regeln zur
  Aufteilung von Paketnamen auf Indexpfade.

---

## Crate veröffentlichen

- **Pfad**: `PUT /{repo}/api/v1/crates/new`
- **Authentifizierung**: Token erforderlich (`Authorization: <token>`).
- **Anfragekörper**: 4 Byte JSON-Länge in Little-Endian-Reihenfolge, JSON-Metadaten, 4 Byte Archivlänge in
  Little-Endian-Reihenfolge und anschließend der binäre `.crate`-Inhalt.
- **Namenskonflikte**: Die Erstveröffentlichung liefert `409 Conflict`, wenn der normalisierte Name lokal oder auf
  einem einschlägigen aktivierten Spiegel bereits vorhanden ist. Eine nicht eindeutig beantwortbare Prüfung beim
  vorgelagerten Anbieter liefert `503 Service Unavailable`.

Bei lokalen Veröffentlichungen liest RenoP die Angabe `package.readme` aus der geprüften `Cargo.toml` und extrahiert
die entsprechende Datei, ohne das gesamte Crate im Speicher zu halten. Paketdetails enthalten höchstens 512 KiB
Markdown. Der Browser verwendet dafür die gemeinsame Positivliste für Elemente und URLs. Katalog- und Suchseiten
laden keine README-Inhalte.

---

## Crate herunterladen

- **Pfad**: `GET /{repo}/api/v1/crates/{crate_name}/{version}/download`
- **Antwort**: Binäres `.crate`-Archiv (`application/x-tar`).

---

## Zurückziehen und wieder freigeben

- **Zurückziehen**: `DELETE /{repo}/api/v1/crates/{crate_name}/{version}/yank`
- **Wieder freigeben**: `PUT /{repo}/api/v1/crates/{crate_name}/{version}/unyank`
- **Authentifizierung**: Crate-Eigentümer oder Administrator.

## Ressourcensperren

Administratoren und Moderatoren dieses Repositorys verwenden `PUT /{repo}/api/v1/crates/{crate_name}/locks` mit dem
Cookie einer aktiven Browsersitzung. API-Tokens und Zugangsdaten für Paketprotokolle können Sperren nicht verwalten.

```json
{"version":"1.2.3","mode":"read","reason":"trojan"}
```

Lassen Sie `version` weg oder verwenden Sie `""`, um das gesamte Paket zu sperren. Die Modi heißen `write` und `read`.
Öffentliche, lokalisierte Gründe sind `hold`, `prohibited`, `expired`, `trojan`, `abuse`, `dmca`, `reup`, `squatting`
und `quality`. Erfolgreiche Änderungen liefern `{"ok":true}`. Zum Entfernen genau der manuellen Sperre senden Sie
`DELETE /{repo}/api/v1/crates/{crate_name}/locks` mit `{"version":"1.2.3"}`.

Schreibsperren verhindern Änderungen und Aktualisierungen vom vorgelagerten Anbieter, lassen vorhandene Downloads
aber zu. Lesesperren verhindern zusätzlich sämtliche Dateidownloads und Dokumentationsvorschauen, auch für das
Personal. Metadaten bleiben für Administratoren, Repository-Moderatoren, Eigentümer und Mitwirkende sichtbar,
einschließlich L0-Mitgliedern und Mitgliedern gebundener globaler Teams. Andere Betrachter sehen das gesperrte Paket
oder die gesperrte Version weder in Metadaten, Sparse-Indizes, Suchergebnissen, Profilen noch Team-Ressourcenlisten.

Paket- und Versionsmetadaten enthalten öffentliche `locks`-Datensätze mit `mode`, `reason`, `source` und `locked_at`.
System- und manuelle Sperren sind unabhängig; das Entfernen einer manuellen Sperre hebt Systembeschränkungen nicht
auf. Änderungen liefern `423` mit `X-Renop-Error-Code: resource_locked`, verweigerte Lesezugriffe `404`. Eine gesperrte
Version verhindert Archivierung, Abkündigung und Löschung des gesamten Pakets; andere Versionen können weiterhin
veröffentlicht werden. Solange Ressourcensperren bestehen, sind Änderungen und Löschung des Repositorys gesperrt.
