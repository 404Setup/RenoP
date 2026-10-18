---
title: Checkliste für den Produktionsbetrieb
order: 4
category: Bereitstellung
description: Prüfungen für Sicherheit, Persistenz, Proxy, Repositorys, Überwachung und Rückfall vor der Freigabe
---

# Checkliste für den Produktionsbetrieb

Verwenden Sie diese Liste nach dem ersten erfolgreichen Start, bevor Paketprogramme oder nicht vertrauenswürdige
Netzwerke auf den Dienst zugreifen dürfen. Eine erfolgreiche Zustandsprüfung ist notwendig, beweist aber nicht,
dass Anmeldung, Datenbank, Speicher, Spiegel und Veröffentlichungsrichtlinien durchgängig funktionieren.

## Dienstgrenzen festlegen

Dokumentieren Sie öffentlichen Hostnamen, Listener, Reverse-Proxy, Datenbank, Speicherbackends und
Repository-Eigentümer. Betrachten Sie RenoP als einen gemeinsam koordinierten Dienst. Eine externe Datenbank oder
ein S3-kompatibles Backend ersetzt eine lokale Zustandskomponente, ermöglicht aber allein keine sichere
Aktiv-Aktiv-Koordination.

- Bestimmen Sie einen Betriebsverantwortlichen und einen Sicherheitskontakt.
- Erfassen Sie RenoP-Version, Konfigurationspfade, Dienstkonto, Arbeitsverzeichnis und Updatekanal.
- Entscheiden Sie vor der Ausgabe von Client-Konfigurationen, welche Repositorys öffentlich, verborgen oder privat
  sind.
- Betreiben Sie Verwaltungsoberfläche und Paketendpunkte unter derselben kanonischen HTTPS-Origin, sofern nicht das
  gesamte Proxy- und Cookie-Verhalten auf jeder veröffentlichten Origin geprüft wurde.

## Ersteinrichtung und Kontowiederherstellung absichern

Setzen Sie `RENOP_DEFAULT_ADMIN_PASSWORD` nur zur ersten Erstellung des Kontos `admin`. Hat RenoP das Passwort
erzeugt, entnehmen Sie es dem ersten Startprotokoll und ändern Sie es sofort.

- Erstellen Sie namentliche Administratorkonten statt `admin` für Routineaufgaben gemeinsam zu nutzen.
- Registrieren Sie einen Passkey oder richten Sie eine andere geprüfte Anmeldemethode ein, bevor Sie Passwortlogin
  deaktivieren.
- Erzeugen Sie Wiederherstellungscodes, bewahren Sie sie offline auf und prüfen Sie die E-Mail-Adresse des Kontos.
- Verwenden Sie eigene ablaufende API-Tokens für CI-Aufgaben und gewähren Sie nur die benötigten Bereiche und
  Repository-Ziele.
- Verwahren Sie Datenbank-, S3-, OAuth-, SMTP-, Signatur- und Proxy-Zugangsdaten in einer Geheimnisverwaltung oder
  geschützten Dienstumgebung.

## Über HTTPS veröffentlichen

Binden Sie RenoP an eine Loopback- oder private Adresse, wenn ein Reverse-Proxy TLS terminiert. Konfigurieren Sie den
öffentlichen Host und ausschließlich die Proxy-Adressen, die Client-IP-Header liefern dürfen.

```yaml
server:
  host: "127.0.0.1"
  port: 3000
  domains:
    - "packages.example.com"
  trusted_proxies:
    - "127.0.0.1"
  cdn_ip_header: "X-Forwarded-For"
```

Der Proxy muss `Host`, ursprüngliches Schema und Client-Adresskette erhalten. Deaktivieren Sie Anfragepufferung für
große Uploads, entfernen Sie unbeabsichtigte Größenobergrenzen und wählen Sie Lese- und Schreibzeitlimits passend
zu Image-Schichten und großen Artefakten. Vertrauen Sie Weiterleitungsheadern beliebiger Clients nicht. Siehe
[Reverse-Proxy-Einrichtung](./reverse-proxy.md).

## Datenbank und Artefaktspeicher schützen

Wählen Sie eine zur Installation passende Datenbank und prüfen Sie eine echte authentifizierte Schreiboperation.
Bei SQLite muss die Datenbank auf dauerhaftem lokalem Speicher liegen; Dienstkonto, Datei und Verzeichnis benötigen
passende Eigentumsrechte. Externe Datenbanken sollten, soweit unterstützt, verschlüsselte Übertragung verwenden
und nur für RenoP erreichbar sein.

Bestätigen Sie für jedes Repository lokales oder S3-kompatibles Backend, Bucket oder Verzeichnis, Präfix,
Zugangsdaten und Downloadmodus. Eine vorsignierte Weiterleitung muss für Clients erreichbar und vertrauenswürdig
sein. Proxy-Streaming hält den Bucket privat, leitet Artefaktverkehr aber durch RenoP.

Bereiten Sie eine Sicherung vor, die Konfiguration, Repository-Definitionen, Datenbank und nicht rekonstruierbare
Artefaktdaten als gemeinsam wiederherstellbaren Satz erfasst. Führen Sie danach eine Wiederherstellungsprobe durch.
Siehe [Sicherung, Wiederherstellung und Migration](./backup-and-recovery.md).

## Repository- und Veröffentlichungsrichtlinien festlegen

- Wählen Sie für jedes Repository das richtige Format; Client-Protokolle sind nicht austauschbar.
- Prüfen Sie Sichtbarkeit, Lese- und Veröffentlichungsrechte, Teammitgliedschaft, Namensraumeigentum, Kontingente
  und Prüfungsrichtlinien.
- Konfigurieren Sie Spiegel bewusst. Passen Sie Zeitlimits, Cache-Dauer, Negativcache und Positivlisten an den
  vorgelagerten Anbieter an, statt eine öffentliche Registry automatisch als vertrauenswürdig zu behandeln.
- Verifizieren Sie Maven-Veröffentlichungsdomains, reservieren Sie bei Bedarf npm-Pakete und Docker-Image-Namen
  und prüfen Sie die Verfügbarkeit von Cargo-Namen, bevor Sie einen Veröffentlichungspfad bekanntgeben.
- Legen Sie fest, wer Veröffentlichungen prüfen und Eigentumsübertragungen bearbeiten darf.

## Mit nativen Clients prüfen

Testen Sie genau den Hostnamen, die Zugangsdaten, den Repository-Namen und den Proxy-Pfad, die Benutzer erhalten.
Prüfen Sie mindestens einen Lese- und einen berechtigten Schreibzugriff je aktiviertem Format. Sind
Lebenszyklusrechte aktiviert, prüfen Sie außerdem Löschen, Zurückziehen, Archivieren oder Tag-Änderungen an einem
Testpaket.

```bash
curl --fail-with-body https://packages.example.com/api/status/health
```

Der erwartete Antwortkörper lautet `"UP"`.

Prüfen Sie auch, dass anonyme Anfragen kein privates Repository lesen können, ein unzureichend berechtigtes Token
abgewiesen wird, ein verborgenes Repository nicht in der Übersicht erscheint und eine zu große oder unzulässige
Veröffentlichung keine sichtbaren Teilzustände hinterlässt.

## Betrieb und Überwachung einrichten

- Überwachen Sie Prozessverfügbarkeit, Speicherkapazität, Datenbankzustand, Zertifikatsablauf, Latenz vorgelagerter
  Anbieter und wiederholte Anmelde- oder Veröffentlichungsfehler.
- Bewahren Sie Dienstprotokolle außerhalb des Anwendungsarbeitsverzeichnisses auf und schützen Sie sie als
  möglicherweise sensible Daten.
- Prüfen Sie Audit-Protokoll und interne Nachrichten regelmäßig; beide ersetzen keine externe Alarmierung.
- Testen Sie das gewählte stabile oder nächtliche Updateverfahren außerhalb der Produktion, bevor Sie es
  automatisieren.
- Legen Sie Wartungsfenster und Zuständigkeiten für den Widerruf von Sitzungen, Tokens und kompromittiertem
  Paketeigentum fest.

## Freigabecheckliste

- [ ] Der kanonische HTTPS-Hostname wird aus allen erforderlichen Client-Netzwerken aufgelöst.
- [ ] Proxy-Größenlimits, Pufferung, Zeitlimits und Weiterleitungsheader wurden mit einem großen Upload geprüft.
- [ ] Administrator-Wiederherstellungsmethoden und Offline-Wiederherstellungscodes sind verfügbar.
- [ ] CI verwendet begrenzte ablaufende Tokens statt eines persönlichen Passworts.
- [ ] Datenbank und jedes Artefaktbackend haben einen Schreib-/Lese-/Löschtest bestanden.
- [ ] Repository-Sichtbarkeit, Eigentum, Kontingente, Spiegel und Prüfungsrichtlinien wurden geprüft.
- [ ] Private Repositorys bleiben auch über direkte und weitergeleitete URLs privat.
- [ ] Sicherungen liegen in einem unabhängigen Ausfallbereich; eine Wiederherstellungsprobe war erfolgreich.
- [ ] Kapazitäts- und Zertifikatswarnungen haben benannte Empfänger.
- [ ] Aktuelle Binärdatei, Konfiguration und Rückfallverfahren sind dokumentiert.

## Rückfall vor Produktionsänderungen vorbereiten

Behalten Sie die zuvor funktionierende Binärdatei, Konfiguration und Datenbank-/Speichersicherung, bis die neue
Version die Client-Prüfung bestanden hat. Stellen Sie die vorige Anwendung gemeinsam mit einem kompatiblen
Datenstand wieder her. Nehmen Sie nicht an, dass eine durch eine neuere Version geänderte Datenbank immer mit einer
älteren Binärdatei funktioniert. Erfassen Sie für jeden Rückfall Grund, Zeitstempel und betroffene Repositorys.

Zur protokollspezifischen Prüfung folgen Sie den Anleitungen für [Maven](../guides/maven-client.md),
[Cargo](../guides/cargo-registry.md), [npm](../guides/npm-registry.md) und
[Docker/OCI](../guides/docker-registry.md).
