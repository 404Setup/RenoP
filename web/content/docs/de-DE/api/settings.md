---
title: Einstellungs-API
order: 8
category: API-Referenz
description: Bereichsbezogene Diensteinstellungen, Repository-Verwaltung und Indexneuaufbau
---

# Einstellungs-API

Alle Einstellungsrouten erfordern ein Administratorkonto oder ein API-Token mit `admin:settings` beziehungsweise
`admin:repositories`, abhängig von der Operation. Antworten verwenden protobuf, soweit in
`proto/api/v1/api.proto` definiert.

## Einstellungsbereiche ermitteln

- **Pfad**: `GET /api/settings/domains`.
- **Antwort**: Stabile Namen der aktuell unterstützten Bereiche, darunter `server`, `proxy`, `storage`, `updater`
  und `frontend`.

## Einstellungsseiten im Browser

Die Oberfläche hat für jeden der 13 angekündigten Bereiche eine eigene Seite. Auf dem Desktop stehen Abschnitte
neben dem Formular, auf kleineren Bildschirmen gibt es eine Abschnittsauswahl. Vorherige-/Nächste-Bedienelemente
folgen derselben Reihenfolge. Das Öffnen einer Seite lädt nur deren Konfiguration statt sämtlicher
Dienstkonfigurationen.

Jede Seite behält ihren ungespeicherten Entwurf beim Abschnitts- oder Sprachwechsel. Speichern aktualisiert nur
die aktive Seite und verhindert vorübergehend Bearbeitung oder Seitenwechsel. Fehler erhalten den Entwurf;
Verwerfen lädt die Seite nach Bestätigung neu. Offene Änderungen sind in der Navigation markiert. Neuladen oder
Schließen des Browsers warnt bei ungespeicherten Änderungen. Entwürfe liegen jedoch nur im Speicher und werden bei
Abmeldung oder Kontowechsel gelöscht. Gespeicherte nur schreibbare Zugangsdaten bleiben verborgen; eingegebene
Geheimnisse werden nach erfolgreichem Speichern aus dem Entwurf entfernt.

GPG bleibt Teil der Dienstkonfiguration. Globale Teamgrenzen, Veröffentlichungskontingente, Registrierung,
Cache, E-Mail, OAuth-Anbieter und Veröffentlichungsdomain-Sicherheit haben getrennte Seiten. Rechtsdokumente und
einheitliche OAuth-Einstellungen verwenden binäres protobuf; andere Seiten behalten ihre dokumentierten Formate.
Beschriftungen und Hinweise bleiben den Steuerelementen zugeordnet; Navigation setzt den Fokus auf die
Seitenüberschrift.

Ausgewählte Abschnitte, Änderungsmarkierungen und gedämpfter Text verwenden in hellem und dunklem Modus die
gemeinsamen Designfarben.

## Einen Bereich lesen und ändern

- **Lesen**: `GET /api/settings/domain/:name`.
- **Ändern**: `PUT /api/settings/domain/:name`.
- **Verhalten**: Anfrage- und Antwortschema hängen von `:name` ab. Unbekannte Felder und ungültige Werte werden
  abgelehnt. Host, Port, TLS, Datenbank und bestimmte Laufzeitänderungen können einen Dienstneustart erfordern.

**Drittanbieteranmeldung**: `GET /api/settings/oauth-providers` liefert binäres `OAuthSettings` mit eingebautem
GitHub-Eintrag, geschützten Client-Angaben und Vorlagen. `PUT /api/settings/oauth-providers` verlangt
`replace_providers: true` und eine `providers`-Liste und speichert beide Gruppen atomar innerhalb von 128 KiB.
Neben GitHub werden höchstens 12 weitere Clients unterstützt. Fehlendes GitHub erhält dessen Eintrag; deaktivieren
Sie ihn und verwenden Sie `clear_client_secret`, um Zugangsdaten zu entfernen. Eine leere Liste entfernt nur die
anderen Clients. `revocation_secret` ist nur schreibbar; leer erhält es für denselben Client,
`clear_revocation_secret` löscht es. Die Kompatibilitätsendpunkte `GET /api/settings/github-oauth` und
`PUT /api/settings/github-oauth` behalten JSON und verwalten dieselbe GitHub-Konfiguration.

[OAuth](../security/oauth-login.md)

## Repository-Einstellungen

Bevorzugen Sie die allgemeinen Routen `/api/settings/repositories`. Aliasse mit Maven-Präfix bleiben zur
Kompatibilität erhalten.

Repository-Änderungen werden in der Datenbank bestätigt, bevor die aktive Konfiguration ersetzt wird. Das Löschen
des letzten Repositorys erhält eine leere Menge über Neustarts hinweg. Alte YAML-Dateien sind nur eine anfängliche
Migrationsquelle.

### Repositorys auflisten

- **Pfad**: `GET /api/settings/repositories`.
- **Alias**: `GET /api/settings/maven/repositories`.

### Erstellen, ändern, löschen oder migrieren

- **Erstellen oder ändern**: `PUT /api/settings/repositories/:name`.
- **Löschen**: `DELETE /api/settings/repositories/:name`.
- **Maven/Dateien migrieren**: `POST /api/settings/repositories/:name/migrate/:target`; `:target` ist `maven` oder
  `files`. Gespeicherte Objekte bleiben am Ort; bei Rückkehr zu Maven wird der Maven-Katalog neu aufgebaut.

## Suchindex neu aufbauen

- **Pfad**: `POST /api/settings/index/rebuild`.
- **Verhalten**: Beauftragt einen zusammengefassten Hintergrundneuaufbau. Gleichzeitige Aufrufe starten keinen
  zweiten Neuaufbau.

## Reservierung von Veröffentlichungsdomains

`GET /api/settings/maven-domains` und `PUT /api/settings/maven-domains` verwenden JSON.
Die Bereichserkennung enthält `maven_domains`. Der Standardwert lautet:

```json
{"release_value":2,"release_unit":"year"}
```

`release_value` ist eine Ganzzahl von 1 bis 100. `release_unit` akzeptiert `month` oder `year` und verwendet
UTC-Kalenderarithmetik. Die Einstellungsdatenbank speichert dieselben Felder unter `maven_domains`. Eine gespeicherte
Änderung gilt für neue Sicherheitssperren, ohne vorhandene Freigabedaten oder die getrennte freiwillige
31-Tage-Schließungsfrist zu verändern. Siehe [Maven-Domainzustand](maven.md).

[Rechtsdokumente und Cookie-Auswahl](../configuration/legal.md)

Einstellungsnavigation, Anbietereditoren und abhängige Felder verwenden abbrechbare Übergänge und respektieren
reduzierte Bewegung. Leere Anbieter- oder Kontolisten verwenden den gemeinsamen Hinweisstil. Geschlossene
Auswahllisten halten weder Optionsmenüs noch Dokument-Ereignisempfänger aktiv; sie werden bei Bedarf beim Öffnen
erzeugt.

Eingebettete Dateien werden aus der Binärdatei gestreamt. RenoP speichert Medientyp, Länge und ETag im Cache, ohne
jede Bundle- und Kompressionsvariante zusätzlich im Go-Heap zu behalten. Vorabkomprimierungsaushandlung und
bedingte Anfragen bleiben unterstützt.

[Sicherheitsprüfung](../security/captcha.md)

`capacity_limit_bytes` begrenzt installierte Bytes je Repository; `0` bedeutet unbegrenzt. Die Oberfläche bearbeitet
den Wert in MiB. Disk- und S3-Commits zählen Artefakte, erzeugte Prüfsummen, offene Prüfobjekte und
Spiegel-Cache-Inhalte, aber keine temporären Kopien. Kapazität wird vor Commits reserviert, sodass gleichzeitige
Uploads dieselbe Grenze teilen. Zu große Schreibzugriffe liefern `507` mit `repository_capacity_exceeded`.
Eine gültige Spiegelantwort kann weitergestreamt werden, ohne im Cache zu landen. Vorhandene Dateien bleiben
lesbar, wenn die Grenze unter den Verbrauch sinkt. Bauen Sie nach externen Speicheränderungen den Index neu auf
oder starten Sie neu, um den Verbrauch erneut zu messen. Fehlendes optionales Feld erhält für ältere Clients
die bestehende Grenze.

Rechtsdokumente werden unter Frontend bearbeitet und atomar mit dem Erscheinungsbild gespeichert. Fehlendes
`legal` erhält bisherige Dokumente. Indexsteuerung liegt unter Speicher. Kompatibilitätsendpunkte für Recht und
Index bleiben verfügbar. Servereinstellungen enthalten Listener-IP und -Port, TLS, Datenbank und Leistungsoptionen.
Listener- und Datenbankänderungen erfordern einen Neustart.
