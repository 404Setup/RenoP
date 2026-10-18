---
title: HTTP-API-Integration
order: 19
category: API-Referenz
description: Auswahl der API-Familie, protobuf-Medientypen, Zugangsdaten, Fehler, Wiederholungen und Client-Kompatibilität
---

# HTTP-API-Integration

RenoP bedient Verwaltungsendpunkte und mehrere Paketprotokolle unter derselben Origin. Wählen Sie zuerst die
API-Familie und danach Medientyp und Zugangsdaten. Nicht jede Route ist ein JSON-REST-Endpunkt.

## Die richtige API-Oberfläche wählen

| Oberfläche                   | Typische Pfade                              | Vorgesehener Client                                     |
|:-----------------------------|:--------------------------------------------|:--------------------------------------------------------|
| Verwaltungs- und Browser-API | `/api/...`                                  | RenoP-Oberfläche, Verwaltungswerkzeuge, Automatisierung |
| Maven und allgemeine Dateien | `/{repo}/{path}`                            | Maven, Gradle, HTTP-Artefaktprogramme                   |
| Cargo-Sparse-Registry        | `/{repo}/config.json`, `/{repo}/api/v1/...` | Cargo und kompatible Werkzeuge                          |
| npm-Registry                 | `/{repo}/{package}`, `/{repo}/-/...`        | npm-kompatible Clients                                  |
| Docker-/OCI-Distribution     | `/v2/...`, `/v2/token`                      | Docker, Podman, OCI-Clients                             |
| Dokumentationsvorschauen     | `/javadoc/...`, `/cargodoc/...`             | Browser nach Repository-Berechtigungsprüfung            |

Stellen Sie einer nativen Paket-Client-URL kein `/api` voran. Leiten Sie umgekehrt Verwaltungssemantik nicht aus
Methode oder Fehlerform eines Paketprotokolls ab.

## Die angegebene Darstellung verwenden

Schemagestützte Verwaltungs-APIs verwenden binäres protobuf. Senden Sie `Content-Type: application/x-protobuf`.
Anfragen akzeptieren auch `application/protobuf` und `application/octet-stream`; fehlender Content-Type bedeutet
protobuf. JSON-Anfragekörper werden mit endpunktspezifischem `400` oder `415` abgelehnt. Antworten verwenden stets
`application/x-protobuf`; `Accept` aktiviert keine JSON-Ausgabe. Verwenden Sie die Nachrichtendefinitionen aus
`proto/api/v1/api.proto` der bereitgestellten Version.

Steuerungsanfragen bleiben auf 1 MiB begrenzt; kleinere Endpunktgrenzen bestehen fort. JSON-Beispiele zu
protobuf-Nachrichten zeigen dekodierte Felder, kein JSON-Übertragungsformat. Reine JSON-Endpunkte, native
Registry-Protokolle, rohe Upload-Teile, Zustands-Klartext und endpunktspezifische Fehler behalten ihre angegebenen
Darstellungen.

```http
Content-Type: application/x-protobuf
Accept: application/x-protobuf
```

## Zugangsdaten nach Aufrufer wählen

| Zugangsdaten           | Verwendung                                                   | Wichtige Einschränkung                                                  |
|:-----------------------|:-------------------------------------------------------------|:------------------------------------------------------------------------|
| `renop_session`-Cookie | Interaktive Oberfläche und private Kontosicherheitsaktionen  | HttpOnly; nicht extrahieren oder in Skripten wiederverwenden            |
| Bearer-API-Token       | Verwaltungsautomatisierung und unterstützte API-Token-Routen | Wirksame Rechte werden mit aktuellen Konto- und Teamrechten geschnitten |
| HTTP Basic             | Paketprogramme und bestimmte Uploadabläufe                   | Kein allgemeiner Ersatz für Browsersitzung oder Bearer-Token            |
| Docker-Bearer-Token    | Docker-/OCI-Distribution                                     | Über Registry-Anmeldeaufforderung und Token-Austausch erhalten          |

Ein Token-Geheimnis sollte nur bei der Erstellung sichtbar sein. Speichern Sie es in einer Geheimnisverwaltung,
setzen Sie Ablaufzeit, Ziele und Bereiche und widerrufen Sie es bei Stilllegung des Auftrags oder Geräts.
Zugangsdaten in Abfrageparametern und `Authorization: Session` werden abgelehnt.

## Die Basis-URL korrekt aufbauen

Verwenden Sie in Produktion eine kanonische HTTPS-Origin. Erhalten Sie ursprünglichen `Host` und Schema durch den
Reverse-Proxy, damit Cookies, Weiterleitungen, Docker-Anmeldeaufforderungen und erzeugte Repository-URLs auf den
öffentlichen Dienst verweisen.

```bash
curl --fail-with-body https://packages.example.com/api/status/health
```

Ein erfolgreicher Antwortkörper lautet `"UP"`.

Der Zustandsendpunkt eignet sich für Erreichbarkeitsprüfungen, beweist aber keine bestätigten Datenbank- oder
Speicherschreibzugriffe. Verwenden Sie eine getrennte authentifizierte Bereitschaftsprüfung in der
Bereitstellungsautomatisierung, wenn diese Abhängigkeiten geprüft werden müssen.

## Antworten in stabiler Reihenfolge behandeln

1. Lesen Sie den HTTP-Status.
2. Prüfen Sie den Antwort-`Content-Type`.
3. Lesen Sie gegebenenfalls `X-Renop-Error-Code`.
4. Dekodieren Sie den protokolleigenen Körper nur mit dem passenden Decoder.
5. Protokollieren Sie einen Zuordnungszeitpunkt und bereinigten Anfragekontext, niemals die Zugangsdaten.

Verwaltungsfehler können kurze Klartexterklärungen enthalten. Docker Distribution, Cargo und npm behalten ihre
eigenen strukturierten Fehlerformen. Verzweigen Sie nicht anhand eines vollständigen englischen Satzes.

## Status auf Client-Verhalten abbilden

| Status      | Client-Aktion                                                                                                    |
|:------------|:-----------------------------------------------------------------------------------------------------------------|
| `200`–`204` | Entsprechend dem dokumentierten Antworttyp dekodieren; eine leere Erfolgsantwort ist zulässig, wo angegeben      |
| `202`       | Als angenommen, aber nicht zwingend sichtbar behandeln; Veröffentlichungsprüfung kann noch offen sein            |
| `302`       | Nur bei dokumentierten Downloads folgen, etwa berechtigter vorsignierter S3-Weiterleitung                        |
| `400`       | Anfrage korrigieren; automatische Wiederholung reproduziert meist denselben Fehler                               |
| `401`       | Erst zulässige Zugangsdatenart prüfen, dann Zugangsdaten erneuern oder ersetzen                                  |
| `403`       | Nicht blind wiederholen; Bereiche, Ziele, Kontorechte, Teamstufe, Richtlinie oder Debug-Modus müssen sich ändern |
| `404`       | Pfad und Sichtbarkeit prüfen; private oder verborgene Daten können absichtlich verdeckt sein                     |
| `409`       | Zustand erneut lesen, bevor über Änderung der unveränderlichen oder gleichzeitigen Operation entschieden wird    |
| `413`       | Nutzdaten nur sinnvoll verkleinern, sonst Proxy-/Servergrenzen korrigieren                                       |
| `429`       | Wiederholhinweise beachten, Zufallsstreuung hinzufügen und Parallelität senken                                   |
| `5xx`       | Nur begrenzte sichere Operationen wiederholen; ursprünglichen Fehler erhalten und Dienstabhängigkeiten prüfen    |

## Nur bei zulässiger Semantik wiederholen

GET und HEAD können nach Übertragungsfehlern meist sicher wiederholt werden. Bei Änderungen bestimmen Sie, ob
Endpunkt oder Paketprotokoll idempotent ist und ob der Server die Anfrage vor Verbindungsverlust bereits bestätigt
haben könnte. Verwenden Sie begrenzte exponentielle Wartezeiten mit Zufallsstreuung und einer Gesamtablauffrist.

Wiederholen Sie eine unveränderliche Veröffentlichung niemals durch stilles Ändern der Version, Löschen von Daten
oder Erweitern der Zugangsdaten. Setzen Sie Teil- oder Registry-Uploads über deren eigenen Upload-Zustand fort,
statt unzusammenhängende Schritte erneut abzuspielen.

## Endpunktspezifische Seitennavigation und Filter beachten

Listenendpunkte teilen kein allgemeingültiges Cursor- oder Seitenmodell. Verwenden Sie die dokumentierten
Parameter, erhalten Sie stabile Serverkennungen und beenden Sie die Abfrage, wenn die zurückgegebene Seite das Ende
anzeigt. Wenden Sie unterstützte Filter serverseitig an, aber nehmen Sie nicht an, dass ein Oberflächenfilter
Berechtigung oder Repository-Sichtbarkeit verändert.

## Verträge derselben Version verwenden

`web/assets/openapi.yaml` / `proto/api/v1/api.proto`

Verwenden Sie OpenAPI- und protobuf-Definitionen der bereitgestellten Version. Dekodieren Sie binäre Antworten
mit dem passenden Nachrichtentyp; native Paketprogramme verwenden weiterhin ihre eigenen Protokolldarstellungen.

Prüfen Sie vor Produktionsupgrades Anmeldung, Token-Berechtigung, Repository-Listen, je einen repräsentativen
Lese- und Schreibzugriff pro aktiviertem Format, Seitennavigation, Fehlerdekodierung und Reverse-Proxy-Verhalten
mit Vertragstests gegen eine Nichtproduktionsinstanz.

## Integrationscheckliste

- [ ] Richtige API-Familie und Repository-Basispfad gewählt.
- [ ] HTTPS-Origin, Proxy-Host und Schema sind kanonisch.
- [ ] Anfrage- und Antwortmedientypen sind ausdrücklich gesetzt.
- [ ] Zugangsdatenart ist auf der Zielroute zulässig.
- [ ] Token-Bereich, Ziel, Ablauf und Eigentümerrechte sind minimal und aktuell.
- [ ] Status wird vor Antworttext ausgewertet.
- [ ] Wiederholungen sind begrenzt, zufällig gestreut und für die Operation sicher.
- [ ] Protokolle verschleiern Cookies, Passwörter, Tokens und signierte URLs.
- [ ] OpenAPI- und protobuf-Dateien entsprechen der bereitgestellten Version.
- [ ] Ein protokolleigener Ende-zu-Ende-Test läuft vor der Bereitstellung.

Siehe [Anmeldungs-API](./authentication.md), [API-Tokens und Benutzer](./tokens.md) und
[Fehlerbehebung](../guides/troubleshooting.md) für Routendetails und Fehlerdiagnose.
