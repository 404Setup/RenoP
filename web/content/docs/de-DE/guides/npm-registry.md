---
title: npm-Registry
order: 4
category: Anleitungen
description: Pakete reservieren und RenoP mit npm, pnpm, Yarn oder Bun nutzen
---

# Anleitung zur npm-Registry

Erstellen Sie ein Repository mit dem Format `npm` und reservieren Sie jedes Paket vor der Veröffentlichung auf
der Repository-Seite. RenoP erlaubt Clients keine implizite Erstellung von Paketnamen. Die Beispiele verwenden
das Repository `javascript` und das Paket `@example/library`.

## Client konfigurieren

Erstellen Sie ein befristetes API-Token mit Scopes zum Lesen und Veröffentlichen im Repository.
Ergänzen Sie Paketlebenszyklus oder Teamverwaltung nur, wenn die Automatisierung diese Vorgänge benötigt.
Für eine ausschließlich genutzte Registry tragen Sie Folgendes in die projekt- oder benutzerspezifische `.npmrc` ein:

```ini
registry=https://packages.example.com/javascript/
//packages.example.com/javascript/:_authToken=${RENOP_NPM_TOKEN}
always-auth=true
```

Soll nur ein Scope über RenoP laufen, behalten Sie die Standardregistry bei und konfigurieren den Scope separat:

```ini
@example:registry=https://packages.example.com/javascript/
//packages.example.com/javascript/:_authToken=${RENOP_NPM_TOKEN}
always-auth=true
```

Verwenden Sie außerhalb eines vertrauenswürdigen lokalen Entwicklungsnetzes HTTPS. Verwenden Sie ein API-Token für
npm-Automatisierung und als Basic-Passwort; Basic lehnt Kontopasswörter ab.

## Paket vorbereiten und veröffentlichen

Der reservierte Name und das Feld `name` in `package.json` müssen genau übereinstimmen.
Versionen verwenden semantische Versionierung und sind nach erfolgreicher Veröffentlichung unveränderlich.

```json
{
  "name": "@example/library",
  "version": "1.0.0",
  "description": "Example library",
  "publishConfig": {
    "registry": "https://packages.example.com/javascript/"
  }
}
```

Veröffentlichen und installieren Sie das Paket mit einem beliebigen kompatiblen Client:

```bash
npm publish
npm install @example/library
pnpm add @example/library
yarn add @example/library
bun add @example/library
```

RenoP prüft das größenbegrenzte gzip-Tararchiv, verlangt die Übereinstimmung von `package/package.json`
mit der Anfrage und berechnet npm-kompatible SHA-1- und SHA-512-Integritätswerte.
Das Archiv wird erst nach erfolgreicher Prüfung übernommen.

Bei beiden Veröffentlichungsprüfregeln antwortet die Paketerstellung mit `202 Accepted` und reserviert den Namen
erst nach Genehmigung. Unter `new_packages` läuft späteres `npm publish` normal ab. Unter `every_version` wird
auch eine erfolgreiche Veröffentlichung zur Prüfung angenommen, während die Version in Packuments und Tarball-Routen
unsichtbar bleibt. Ein Repository-Moderator oder Systemadministrator prüft unveränderliches Manifest,
Dist-Tags und Tarball gemeinsam.

## Sichtbarkeit und Paketteams

Öffentliche Pakete folgen der Repository-Sichtbarkeit. Private Pakete benötigen einen Scope und eine ausdrückliche
Paketmitgliedschaft oder Administratorzugriff. L0 liest, L1 veröffentlicht Versionen, L2 verwaltet Versionen und
Metadaten, L3 verwaltet das Paketteam, und L4 besitzt das Paket. Das Entfernen oder Herabstufen von Mitgliedern
darf kein Paket ohne L4-Eigentümer zurücklassen.

Laden Sie auf der Paketseite vorhandene RenoP-Konten ein. Einladungen sind dauerhaft gespeicherte Aktionen im
Nachrichtencenter. Ein gespiegeltes Paket hat kein lokales Team, ist mit seiner Upstream-Herkunft gekennzeichnet
und erlaubt nur Pull-Zugriffe.

## Dist-Tags, Abkündigung und Unpublish

Übliche npm-Befehle verwalten Distributionstags und Abkündigungsmetadaten:

```bash
npm dist-tag add @example/library@1.0.0 stable
npm deprecate @example/library@1.0.0 "Use version 2"
npm unpublish @example/library@1.0.0
```

Unpublish kennzeichnet die Version dauerhaft als gelöscht und entfernt ihren Tarball; die Versionsnummer kann
jedoch nicht erneut verwendet werden. Das Löschen eines Pakets markiert alle Versionen als gelöscht
und hält den Paketnamen weiterhin reserviert.

## Upstream-Spiegel

Ein npm-Repository kann eine nach Priorität geordnete Upstream-Registry als Proxy verwenden.
Exakte Paketnamen und `@scope/*`-Regeln begrenzen den Spiegelzugriff. Aktualisierte Packuments sind größenbegrenzt;
gleichzeitige Aktualisierungen werden zusammengeführt. Lokale Tarball-URLs ersetzen Upstream-URLs,
und auf dem Upstream verschwundene Versionen werden aus dem lokalen Katalog entfernt.
Durch Spiegelung erkannte Pakete nehmen keine lokalen Pushes an.

## Ressourcensperren

Paket- und Versionsseiten zeigen übersetzte öffentliche Sperrgründe. Administratoren und Repository-Moderatoren
können dort manuelle Sperren verwalten. Schreibsperren verhindern Änderungen. Lesesperren beschränken zusätzlich
Metadaten auf Mitarbeiter und aktuelle Mitwirkende und blockieren jeden Dateidownload.
Das Entfernen einer manuellen Sperre lässt systembedingte Einschränkungen bestehen.

Gesperrte Versionen behalten ihre zugeordneten Tags und verhindern Lebenszyklusänderungen des gesamten Pakets.
Veröffentlichen Sie andere Versionen mit einem separaten Tag, wenn der bestehende Tag auf eine gesperrte Version zeigt.
Spiegelaktualisierungen erhalten gesperrte gespeicherte Inhalte. Endpunkte und Antwortcodes stehen in der
[npm-API](/api/npm).

Bei der Navigation werden veraltete Paketantworten und Sperraktualisierungen verworfen, damit sie keine andere
Paketseite überschreiben.
