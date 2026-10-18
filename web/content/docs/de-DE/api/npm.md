---
title: npm-Registry-API
order: 7
category: API-Referenz
description: npm-Paketmetadaten, Veröffentlichung, Archive, dist-tags, Teams und Verwaltungsendpunkte
---

# npm-Registry-API

Jedes Repository mit Format `npm` stellt unter `/{repo}/` eine npm-kompatible JSON-Registry bereit. Paketnamen
müssen vor der ersten Veröffentlichung über Verwaltungs-API oder Weboberfläche reserviert werden.

## Registry-Erkennung und Identität

- **Verfügbarkeit**: `GET /{repo}/-/ping`.
- **Aktuelles Konto**: `GET /{repo}/-/whoami`.
- **Suche**: `GET /{repo}/-/v1/search?text={query}&size={limit}&from={offset}`.

Registry-Fehler verwenden JSON mit stabilen Feldern `error` und `reason`:

```json
{
  "error": "not_found",
  "reason": "npm package was not found"
}
```

## Paketmetadaten und Archive

- **Vollständige oder gekürzte Paketmetadaten**: `GET /{repo}/{package}`.
- **Archiv**: `GET /{repo}/{package}/-/{name}-{version}.tgz`.
- **Veröffentlichen oder Metadaten ändern**: `PUT /{repo}/{package}`.

Paketnamen mit Namensbereich können als einzelner Pfadparameter kodiert werden, etwa `%40example%2Flibrary`.
Paketmetadaten unterstützen ETag und Last-Modified. Clients mit `application/vnd.npm.install-v1+json` erhalten
begrenzte gekürzte Metadaten. Private Antworten deaktivieren gemeinsame Zwischenspeicherung.

Ein Veröffentlichungsdokument darf eine semantische Version und einen base64-kodierten Archivanhang enthalten.
Der JSON-Körper ist auf 96 MiB, das komprimierte Archiv auf 64 MiB, entpackter Inhalt auf 512 MiB, Dateieinträge
auf 100000 und `package.json` auf 2 MiB begrenzt. Ein Paket behält höchstens 5000 Versionsdatensätze und 4 MiB
gesamte gespeicherte Versionsmetadaten. Der Server streamt dekodierte Archivbytes in temporären Speicher und
veröffentlicht niemals ein nur teilweise geprüftes Archiv.

## Dist-tags und Lebenszyklus

- **Tags auflisten**: `GET /{repo}/-/package/{package}/dist-tags`.
- **Tag setzen**: `PUT /{repo}/-/package/{package}/dist-tags/{tag}`.
- **Tag löschen**: `DELETE /{repo}/-/package/{package}/dist-tags/{tag}`.
- **Revisionsbezogene Metadatenänderung oder Rücknahme**: `PUT /{repo}/{package}/-rev/{revision}`.
- **Revisionsbezogene Paketlöschung**: `DELETE /{repo}/{package}/-rev/{revision}`.

Versionen sind unveränderlich. Rücknahme und Löschung erzeugen Löschmarkierungen, sodass eine veröffentlichte
semantische Version nicht erneut verwendet werden kann. Revisionskonflikte liefern `409 Conflict`; der Client
muss die aktuellen Paketmetadaten neu abrufen.

## Browser-Verwaltungs-API

Verwaltungsendpunkte derselben Origin verwenden JSON und liefern bei Fehlern den stabilen Header
`X-Renop-Error-Code`.

- `GET /api/npm/repositories/{repo}/packages`
- `POST /api/npm/repositories/{repo}/packages`
- `PUT /api/npm/repositories/{repo}/packages?package={package}`
- `DELETE /api/npm/repositories/{repo}/packages?package={package}`
- `DELETE /api/npm/repositories/{repo}/versions?package={package}&version={version}`
- `GET /api/npm/repositories/{repo}/owners?package={package}`
- `POST /api/npm/repositories/{repo}/owners?package={package}`
- `PUT /api/npm/repositories/{repo}/owners/{user}?package={package}`
- `DELETE /api/npm/repositories/{repo}/owners/{user}?package={package}`
- `GET /api/npm/repositories/{repo}/users/search?package={package}&q={query}`
- `POST /api/npm/repositories/{repo}/invitations/{id}/{accept|reject}`

Katalogantworten verwenden Seitennavigation mit `limit` von 1 bis 100 und begrenztem `offset`. Private Pakete
fehlen ohne Paketmitgliedschaft oder Administratorzugriff. Teamdetails werden nur L3-/L4-Mitgliedern und
Administratoren geliefert.

Die Paketdetailantwort enthält begrenzte README-, Autoren-, Mitwirkenden-, Betreuer-, Lizenz-, Laufzeit-,
Schlagwort- und Projektlink-Metadaten der gewählten veröffentlichten Version. Der Browser stellt README-Markdown
über eine Element- und URL-Positivliste dar; paketgesteuertes HTML und unsichere Links werden niemals aktiviert.

## Anmeldung und Berechtigung

npm-Clients verwenden ein API-Token als Basic-Passwort oder als `_authToken`. Basic lehnt Kontopasswörter ab.
Bearer-API-Token-Bereiche werden mit aktuellen Kontorechten und optionalen exakten Repository-, Paket-
oder Teamzielen geschnitten. Veröffentlichung benötigt weiterhin ein vorhandenes Paket und mindestens L1;
Metadatenänderung und Rücknahme L2, Teamänderung L3, Eigentumsänderung oder Paketlöschung L4.

## Ressourcensperren

Administratoren und Repository-Moderatoren verwalten Sperren mit einem aktuellen Browser-Sitzungscookie:

- `PUT /api/npm/repositories/{repo}/locks?package={package}`
- `DELETE /api/npm/repositories/{repo}/locks?package={package}`

```json
{"version":"1.2.3","mode":"read","reason":"trojan"}
```

Lassen Sie `version` weg oder verwenden Sie `""` für das gesamte Paket. Modi sind `write` und `read`.
Öffentliche lokalisierte Gründe sind `hold`, `prohibited`, `expired`, `trojan`, `abuse`, `dmca`, `reup`, `squatting`
und `quality`. DELETE akzeptiert `{"version":"1.2.3"}` und entfernt ausschließlich diese manuelle Sperre.
Systemsperren bleiben unabhängig. API-Tokens können Sperren nicht verwalten. Paket- und Versionsdetails enthalten
öffentliche `locks`-Datensätze.

Beide Modi verhindern Änderungen. Lesesperren beschränken zusätzlich Metadaten auf Administratoren,
Repository-Moderatoren, Eigentümer und Mitwirkende, einschließlich L0 und gebundener globaler Teammitglieder.
Dateidownloads werden allen verweigert. Andere Betrachter sehen eingeschränkte Versionen oder deren Tags weder in
vollständigen oder gekürzten Paketmetadaten, Suchergebnissen, Profilen noch Teamressourcen. Gefilterte Metadaten
deaktivieren Cache-Nutzung und liefern niemals ein veraltetes `304`.

Versionssperren verhindern auch zugehörige dist-tag-Änderungen sowie Archivierung, dauerhafte Abkündigung und
Löschung des gesamten Pakets. Vollständige Paketdokumente dürfen unveränderte gesperrte Metadaten wiederholen.
Andere Versionen können mit Tags veröffentlicht werden, die keinen Tag einer gesperrten Version verschieben.
Jede Sperre verhindert den Ersatz vorgelagerter Paketmetadaten. Betroffene zwischengespeicherte Archive verfallen
nicht und werden nicht neu befüllt. Gesperrte Repositorys können nicht umkonfiguriert oder gelöscht werden.

Verweigerte Änderungen liefern `423` mit `X-Renop-Error-Code: resource_locked`, verweigerte Lesezugriffe `404`.
