---
title: API-Überblick
order: 1
category: API-Referenz
description: Pfade, Zugangsdaten, binäres Protobuf und Antwortverarbeitung
---

# RenoP-HTTP-API

RenoP bietet Verwaltungs-APIs, Paketprotokolle und OAuth-Autorisierung. Die lokale Standardadresse ist
`http://localhost:3000`.

Zuerst in der [Clientintegration](./client-integration.md) Zugangsdaten und Kodierung auswählen. Endpunkte stehen in
der [API-Referenz](/api); die [OpenAPI-Spezifikation](/assets/openapi.yaml) ist als Download verfügbar.

## Struktur der API-Routen

| Routenpräfix                      | Zweck                                                                         |
|:----------------------------------|:------------------------------------------------------------------------------|
| `/api/*`                          | Verwaltungs-APIs für Anmeldung, Tokens, Einstellungen, Status und Nachrichten |
| `/{repo}/*`                       | Maven-/Dateispeicher oder formatspezifisches Paketprotokoll                   |
| `/{npm-repo}/*`                   | npm-Paketmetadaten, Archive, Veröffentlichung, dist-tags und Suche            |
| `/index/*` oder `/{repo}/index/*` | Endpunkte des Cargo-Sparse-Index                                              |
| `/v2/*`                           | Docker- und OCI-Distribution-v2-Endpunkte                                     |
| `/javadoc/*`                      | Online-HTML-Vorschau für Javadoc                                              |
| `/cargodoc/*`                     | Online-HTML-Vorschau für Cargodoc                                             |

## Übertragungsformate und protobuf

### Dokumentationskonvention

Jede Endpunktreferenz nennt HTTP-Methode und Pfad, Zugangsdatenart, Berechtigung beziehungsweise Bereich, begrenzte
Anfrage- und Antwortnachricht, Erfolgs- und Fehlerstatus sowie Auswirkungen auf dauerhaft gespeicherten Zustand.
Codeblöcke nennen eine Sprache: `http Request` und `http Response` für Header, `protobuf` für Schemas,
`json Decoded protobuf` für menschenlesbare Nachrichtenfelder und `bash` für ausführbare Client-Befehle.
Ein dekodiertes JSON-Beispiel ändert niemals das angegebene Übertragungsformat. Verwenden Sie keine Sitzungscookies
oder echten Geheimnisse in Beispielen. Ausnahmen für Paketökosysteme nennen ausdrücklich ihr eigenes Format.

Sicherheitsrichtlinien und zugehörige protobuf-Nachrichten finden Sie unter
[Anmelde- und Token-Sicherheit](./login-security.md).

Schemagestützte Verwaltungs-APIs verwenden binäres protobuf. Senden Sie `Content-Type: application/x-protobuf`.
Anfragen akzeptieren auch `application/protobuf` und `application/octet-stream`; ohne Content-Type wird protobuf
angenommen. JSON-Anfragekörper werden mit endpunktspezifischen Fehlern `400` oder `415` abgelehnt. Antworten
verwenden stets `application/x-protobuf`; `Accept` aktiviert keine JSON-Ausgabe. Verwenden Sie die Definitionen aus
`proto/api/v1/api.proto` für die bereitgestellte Version.

Steuerungsanfragen sind weiterhin auf 1 MiB begrenzt; kleinere Endpunktgrenzen bleiben bestehen. JSON-Beispiele zu
protobuf-Nachrichten zeigen dekodierte Felder, kein JSON-Übertragungsformat. Reine JSON-Endpunkte, native
Registry-Protokolle, rohe Upload-Teile, Zustands-Klartext und endpunktspezifische Fehler behalten ihre angegebenen
Darstellungen.

Die Verwaltungszulassung prüft den Anfragekörper, bevor ein Handler ihn puffern kann, auch ohne `Content-Length`.
Zu große Anfragen liefern `413`. Einstellungen für Rechtsdokumente behalten ihre größeren Dokumentgrenzen.
Avatar-, Updater-, MMDB- und rohe Teilupload-Endpunkte haben eigene Uploadgrenzen. Docker-Blobs werden in temporäre
Dateien gestreamt; fehlgeschlagene Lese- oder Schreibzugriffe verwerfen den unvollständigen Upload statt Erfolg
zu melden.

## Übertragung von Zugangsdaten

- **Browser-Cookie**: `renop_session=<session_id>`; das HttpOnly-Sitzungsgeheimnis wird nicht in Headern oder URLs
  akzeptiert.
- **Bearer-API-Token**: `Authorization: Bearer <token>`; Endpunktbereiche werden mit Kontorechten geschnitten.
- **Basic Auth für Paketprotokolle**: `Authorization: Basic <base64(user:api_token)>`.

Basic-Zugangsdaten können Verwaltungs-APIs nicht aufrufen. Zugangsdaten in Abfrageparametern und
`Authorization: Session` werden abgelehnt.

## HTTP-Statuscodes

| Code                      | Bedeutung         | Beschreibung                                            |
|:--------------------------|:------------------|:--------------------------------------------------------|
| `200 OK`                  | Erfolg            | Anfrage erfolgreich, Antwortkörper vorhanden            |
| `201 Created`             | Erstellt          | Ressource oder Upload-Aufgabe erfolgreich initialisiert |
| `204 No Content`          | Erfolg            | Anfrage erfolgreich, ohne Antwortkörper                 |
| `400 Bad Request`         | Ungültige Anfrage | Ungültige Parameter oder falsches Körperformat          |
| `401 Unauthorized`        | Nicht angemeldet  | Fehlende oder ungültige Zugangsdaten                    |
| `403 Forbidden`           | Verboten          | Unzureichende Rechte oder vorübergehend gesperrte IP    |
| `404 Not Found`           | Nicht gefunden    | Ressource nicht vorhanden                               |
| `409 Conflict`            | Konflikt          | Artefakt vorhanden und nicht überschreibbar             |
| `429 Too Many Requests`   | Ratenbegrenzt     | Anfragerate überschreitet konfigurierte Grenzen         |
| `503 Service Unavailable` | Überlastet        | Höchstzahl aktiver gleichzeitiger Anfragen erreicht     |

## Verzeichnis der API-Referenzen

### Einstieg

- [HTTP-API-Integration](./client-integration.md)

### Identität und Sicherheit

- [Anmeldungs-API](./authentication.md)
- [API-Tokens und Benutzer](./tokens.md)
- [Anmelde- und Token-Sicherheit](./login-security.md)
- [OAuth-Autorisierungsserver](./oauth-server.md)

### Paketprotokolle

- [Speicher- und Upload-API](./storage.md)
- [Maven-Registry-API](./maven.md)
- [Cargo-Registry-API](./cargo.md)
- [npm-Registry-API](./npm.md)
- [Docker-/OCI-Registry-v2-API](./docker.md)
- [GPG-Kryptografie-API](./gpg.md)

### Serverbetrieb

- [Einstellungs-API](./settings.md)
- [Status- und Telemetrie-API](./status.md)
- [API für Updates am Installationsort](./updater.md)
- [Globale Protokolle und Kontoaktivitäten](./logs.md)
- [Downloadstatistik-API](./statistics.md)
- [Ratenbegrenzung und Schutz](./rate-limit.md)

### Teams, Nachrichten und Kontingente

- [Globale Teams](./global-teams.md)
- [Ticket-API](./tickets.md)
- [API der Nachrichtenzentrale](./messages.md)
- [Verkehrspools und Rücksetzkarten](./traffic.md)
- [Veröffentlichungskontingente](./publication-quotas.md)
