---
title: Downloadstatistik-API
order: 14
category: API-Referenz
description: Begrenzte Downloadabrechnung, hierarchische Abfragen, Repository-Steuerung und API-Token-Anforderungen
---

# Downloadstatistik-API

RenoP aggregiert erfolgreiche Paketdownloads, ohne für jede Anfrage eine eigene Datenbankzeile zu speichern.
Zähler enthalten Downloadanzahl, logische Bytes und Zeitpunkt der letzten Aktualisierung.
Die Benutzerzuordnung ist an die unveränderliche Kontoidentität gebunden, sodass eine Umbenennung den Verlauf nicht
aufteilt.

Maven-, npm-, Cargo- und Docker-Repositories zählen standardmäßig. Die unstrukturierte `files`-Engine wird ausdrücklich
aktiviert. Anfragen für Prüfsummen, abgetrennte Signaturen, Maven-Metadaten und begleitendes Javadoc sind ausgenommen.
`HEAD`, `304`, fehlgeschlagene Anfragen und spätere Range-Segmente werden nicht gezählt.
Docker erfasst einen Pull bei Rückgabe eines Manifests, statt jeden Blob einzeln zu zählen.

## Kontoabfragen

`GET /api/statistics` liefert Statistiken für den Eigentümer des API-Tokens.
`GET /api/statistics/users/:username` verwendet dieselbe Kontogrenze; eine Abfrage für ein anderes Konto
verlangt ein Token eines Systemadministrators.

Beide Endpunkte erfordern ein Bearer-API-Token mit `statistics:read`. Browsersitzungs-Cookies und Basic-Zugangsdaten
werden abgewiesen. Vor einer Abfrage werden ausstehende Speicherzähler geschrieben, sodass eine erfolgreiche
Antwort bereits vom aktuellen Serverprozess angenommene Downloads enthält.

## Systemabfragen

`GET /api/statistics/system` verlangt ein Systemadministratorkonto und den Scope `admin:statistics`.
Gruppiert werden kann nach `user`, `repository`, `namespace`, `package` oder `version`.
Kontoendpunkte unterstützen alle Gruppierungen außer `user`.

Optionale genaue Filter sind `username` nur für Systemabfragen sowie `repository`, `format`, `namespace`,
`package` und `version`. Die Seitennavigation verwendet `limit` von 1 bis 100 und einen nullbasierten
`offset` bis 1.000.000. Jede Seite liefert außerdem aggregierte `count` und `bytes` für das vollständige
gefilterte Ergebnis sowie die Gesamtzahl gruppierter Datensätze.

## Repository-Steuerung

Administratoren lesen wirksame Schalter mit `GET /api/settings/repositories/download-statistics`
und ändern einen Schalter mit `PUT /api/settings/repositories/:name/download-statistics`.
Der JSON-Anfragekörper ist `{"enabled": true}` oder `{"enabled": false}`.

`DELETE /api/settings/repositories/:name/download-statistics` entfernt gespeicherte und ausstehende Zähler dauerhaft.
Bei Docker-Repositories wird auch der kompatible Pull-Zähler auf Image-Seiten zurückgesetzt.
Das Entfernen eines Repositorys löscht seine Statistik automatisch.

Vollständige Antwortschemas und Parametergrenzen stehen in `web/assets/openapi.yaml`.
