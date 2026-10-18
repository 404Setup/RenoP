---
title: Fehlerbehebung
order: 5
category: Anleitungen
description: Statusorientierte Diagnose von Start-, Anmelde-, Proxy-, Protokoll-, Spiegel- und Speicherfehlern
---

# Fehlerbehebung

Beginnen Sie mit HTTP-Status, exakter URL, Repository-Format und -Sichtbarkeit sowie Zugangsdatenart. Ändern Sie nicht
mehrere Einstellungen gleichzeitig: Ein Paketprogramm kann die ursprüngliche Serverantwort hinter einer eigenen
allgemeinen Meldung verbergen.

## Die nötigen Nachweise sammeln

Erfassen Sie vor Neustart oder Zustandslöschung:

- RenoP-Version und Startzeit;
- Anfragezeitpunkt, Methode, bereinigte URL und Antwortstatus;
- Repository-Name, Format, Sichtbarkeit und etwaige Spiegel oder Veröffentlichungsprüfungen;
- Client-Name und -Version, Befehl und ausführliches Protokoll ohne Geheimnisse;
- relevante Serverprotokollzeilen und gegebenenfalls `X-Renop-Error-Code`;
- Erreichbarkeit von Datenbank und Speicher, freien Platz und jüngste Konfigurationsänderungen.

Fügen Sie niemals Sitzungscookies, API-Token-Geheimnisse, Passwörter, S3-Schlüssel, OAuth-Geheimnisse oder vollständige
Autorisierungsheader in Fehlerberichte oder Chatprotokolle ein.

## Der Prozess startet nicht

Prüfen Sie zunächst konfigurierte Pfade und Arbeitsverzeichnis. Relative Pfade für `renop-settings.db`,
SQLite-Datenbank, `index.json` und lokalen Speicher werden in der Arbeitsumgebung des Dienstes aufgelöst, die von
einer interaktiven Shell abweichen kann.

Häufige Ursachen sind ein belegter Port, fehlerhaftes YAML, eine unerreichbare Datenbank-DSN, fehlende Schreibrechte,
ungültige TLS-Dateien oder ein Dienstkonto ohne Zugriff auf Geheimnisse. Das anfängliche Administratorpasswort wirkt
nur bei der Kontoeinrichtung; eine Änderung von `RENOP_DEFAULT_ADMIN_PASSWORD` setzt einen bestehenden
Administrator nicht zurück.

## Zustandsprüfung erfolgreich, Anwendung fehlerhaft

```bash
curl -i https://packages.example.com/api/status/health
```

`"UP"` bestätigt, dass der Prozess die Zustandsroute bedient. Es prüft weder Anmeldung, Datenbankschreibzugriffe,
lokalen oder S3-Speicher, Spiegelzugriff noch Veröffentlichungsrichtlinien. Fahren Sie mit einer angemeldeten
Browseranfrage und einem Testpaket auf dem betroffenen Backend fort.

Meldet die Weboberfläche eine neuere verfügbare Oberfläche, laden Sie sie vor der Diagnose von protobuf-Dekodierung
oder fehlenden Routen neu. Andernfalls kann ein Reverse-Proxy oder Browsercache JavaScript einer anderen
Serverversion weiterverwenden.

## Status vor Meldung auswerten

| Status | Zuerst prüfen                                                                                                                          |
|:-------|:---------------------------------------------------------------------------------------------------------------------------------------|
| `400`  | Fehlerhaftes protobuf/JSON, ungültiger Pfad oder Name, Pflichtfeld fehlt, Operation nicht unterstützt                                  |
| `401`  | Fehlende, abgelaufene, fehlerhafte oder unzulässige Zugangsdaten; Cookie nicht über HTTPS/Proxy zurückgesendet                         |
| `403`  | Kontorechte, Token-Bereich oder -Ziel, Teamstufe, Repository-Sichtbarkeit, Debug-Modus oder Prüfungsrolle                              |
| `404`  | Falsches Repository oder falscher Pfad, verborgene Ressource, fehlende Version, Spiegel fehlt oder absichtlich verdeckte private Daten |
| `409`  | Unveränderliche Version oder Tag kollidiert, bestehende Reservierung, Zustandsübergang oder gleichzeitige Entscheidung                 |
| `413`  | Proxy- oder Server-Uploadgrenze; Schicht- oder Artefaktgröße und Pufferung prüfen                                                      |
| `429`  | Raten- oder Parallelitätsgrenze; Wiederholhinweise beachten und parallele Arbeit verringern                                            |
| `5xx`  | Datenbank-, Speicher-, Anbieter-, Signatur-, Entpack- oder interner Fehler; Serverprotokoll prüfen                                     |

Fehlersätze im Klartext sind für Menschen bestimmt und können sich ändern. Verwenden Sie Status, protokolleigenen
strukturierten Antwortkörper und, soweit vorhanden, den stabilen Fehlerheader.

## Anmeldung und Browsersitzungen

Die Verwaltungsoberfläche verwendet das HttpOnly-Cookie `renop_session`. Private Kontosicherheitsendpunkte
akzeptieren weder Passwort, Bearer-Token, `Authorization: Session` noch einen Sitzungswert in der URL. Prüfen Sie,
dass die öffentliche Origin HTTPS verwendet, der Proxy ursprüngliches Schema und Host weitergibt und der Browser
das Cookie an dieselbe Origin zurückgeben darf.

Verwenden Sie für Automatisierung ein begrenztes Bearer-API-Token. Sein wirksamer Zugriff ist die Schnittmenge aus
Token-Bereichen, Zielbeschränkungen, aktuellen Kontorechten, Repository-Richtlinien und Paketteammitgliedschaft.
Ein breiteres Token behebt keine fehlenden Konto- oder Teamrechte.

## Maven und Gradle

- Prüfen Sie, dass die Repository-URL beim RenoP-Repository-Namen endet, nicht bei `/api`.
- Stimmen Sie Maven-`<server><id>` mit der in `distributionManagement` oder im Abhängigkeitsrepository verwendeten
  Repository-ID ab.
- Verwenden Sie den Kontonamen als Basic-Benutzernamen und ein begrenztes API-Token als Passwort.
- Prüfen Sie, dass `groupId` unter einer vom Konto kontrollierten Veröffentlichungsdomain liegt und die erforderliche
  Teamstufe vorliegt.
- Laden Sie bei signierten Repositorys die erforderliche abgetrennte Signatur hoch und prüfen Sie den
  Signaturdatensatz im Backend, statt sich allein auf einen Dateinamen zu verlassen.
- Erneute Release-Veröffentlichung und andere unveränderliche Veröffentlichungen sollen fehlschlagen. Umgehen Sie
  das nicht durch Löschen von Serverdateien.

## Cargo

- Verwenden Sie eine Sparse-URL mit Repository-Pfad und abschließendem Schrägstrich, etwa
  `sparse+https://packages.example.com/crates/`.
- Führen Sie `cargo login --registry <name>` aus und speichern Sie den vollständigen von Cargo erwarteten
  RenoP-Token-Wert.
- Unterscheiden Sie `repository:publish`, `package:create`, Lebenszyklus- und Teamverwaltungsbereiche.
- Eine Erstveröffentlichung kann sicher fehlschlagen, wenn die vorgelagerte Namensprüfung nicht verfügbar ist.
  Wiederholen Sie nach Wiederherstellung der Verbindung, statt den Namen als reserviert anzunehmen.
- Während eine Veröffentlichungsprüfung offen ist, erscheint das angenommene Archiv noch nicht im Sparse-Index
  oder öffentlichen Katalog.

## npm

- Setzen Sie die Registry auf den Repository-Pfad statt nur auf den Host. Konfigurieren Sie bei Bedarf eine getrennte
  Registry für den Paketnamensbereich.
- Prüfen Sie den exakten Token-Eintrag in Benutzer- oder CI-`.npmrc` und committen Sie ihn nicht mit dem Projekt.
- Reservieren Sie ein Paket vor der Erstveröffentlichung, wenn die Repository-Richtlinie das verlangt.
- Versionsveröffentlichungen sind unveränderlich. Mehr Parallelität behebt keine Versionskollision.
- Klären Sie bei einem gespiegelten Paket, ob die gewünschte Version vom Anbieter stammt oder lokal verwaltet wird,
  bevor Sie Team- oder dist-tag-Einstellungen ändern.

## Docker und OCI

- Melden Sie sich am Registry-Host an; Image-Namen und Repository-Pfade werden separat an `pull`, `push` oder Podman
  übergeben.
- Verwenden Sie ein vom Client vertrautes Zertifikat. Unsichere Registries gehören ausschließlich in isolierte
  Testumgebungen.
- Erstellen oder reservieren Sie das von RenoP verlangte Image beziehungsweise den Namensraum vor dem ersten Push.
- Erhalten Sie `/v2/`-Anmeldeaufforderung und `/v2/token`-Austausch im Reverse-Proxy. Das Entfernen von `Authorization`
  oder Umschreiben der Pfade unterbricht den Bearer-Ablauf.
- Bestimmen Sie bei fehlgeschlagenem Push, ob Blob, Manifest oder Tag abgewiesen wurde, und vergleichen Sie Digest
  und Medientyp mit der Serverantwort.

## Spiegel, Speicher und Reverse-Proxys

Ein Spiegelfehler kann durch vorgelagertes `404`, Negativcache, Positivlistenverweigerung, abgelaufene Zugangsdaten,
Proxy-Fehler oder lokalen Commit-Fehler entstehen. Vergleichen Sie eine direkte Anbieteranfrage vom RenoP-Host mit
derselben Anfrage über RenoP, ohne in Produktion Berechtigungsprüfungen zu umgehen.

Prüfen Sie bei S3-kompatiblem Speicher Endpunkt, Region, Pfadstil, Bucket, Präfix, Uhrzeitsynchronisierung,
TLS-Vertrauen und Lese-/Schreib-/Listen-/Löschrechte. Testen Sie vorsignierte Weiterleitungen aus dem Client-Netzwerk.
Bei lokalem Speicher prüfen Sie Eigentumsrechte, freien Platz, Kapazität für temporäre Dateien und atomare
Umbenennungen des Dateisystems.

Deaktivieren Sie für große Uploads Anfragepufferung, entfernen Sie Größenobergrenzen und verlängern Sie Lese- und
Schreibzeitlimits. Vertrauen Sie Weiterleitungsheadern nur von konfigurierten Proxys; andernfalls lassen sich
Ratenbegrenzung und Audit-IP-Adressen fälschen.

## Mit einem reproduzierbaren Fall eskalieren

Reduzieren Sie den Fehler auf ein Repository, ein Testpaket und einen Befehl. Liefern Sie bereinigte
Konfigurationsabschnitte, erwarteten und tatsächlichen Status sowie das Ergebnis eines direkten Zugriffs auf RenoP
ohne Reverse-Proxy. Nennen Sie bereits versuchte Wiederherstellungsmaßnahmen. Löschen Sie vor der Beweissicherung
weder Datenbank, Speicherpräfix noch Paketeigentum, nur um das Symptom verschwinden zu lassen.

Für API-spezifisches Client-Verhalten siehe [HTTP-API-Integration](../api/client-integration.md). Zur
Bereitstellungsprüfung dient die [Checkliste für den Produktionsbetrieb](../deployment/production-checklist.md).
