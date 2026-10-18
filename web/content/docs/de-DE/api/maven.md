---
title: Maven-Registry-API
order: 4
category: API-Referenz
description: Verifizierte Veröffentlichungsdomains, Domainteams, Artefaktkataloge und Maven-Client-Zugriff
---

# Maven-Registry-API

RenoP-Maven-Repositorys verwenden verifizierte Namensräume in umgekehrter Domainreihenfolge. Ein Herausgeber
reserviert eine Domain einmal im angemeldeten Kontomenü, bevor er in ein Maven-Repository hochlädt. Standardpfade
für Maven 2, Metadaten, abgetrennte Signaturen und Prüfsummenbegleiter bleiben mit Maven und Gradle kompatibel.

Uploads prüfen den ZIP-Inhalt von `.jar`, `.war`, `.ear`, `.aar` und `.zip`, einschließlich jeder Mitgliederprüfsumme
und der abschließenden Archivgrenze.
TAR-Uploads lesen den vollständigen unkomprimierten, gzip-, bzip2- oder XZ-Strom und prüfen Archivabschluss sowie
Kompressionsintegrität.
Gespeicherte Dateien und der gesamte dekodierte Archivinhalt sind auf 512 MiB begrenzt; Archive enthalten höchstens
`100000` Einträge.
ZIP-Verzeichnisse werden vor der Speicherzuweisung innerhalb von 64 MiB geprüft, auch bei ZIP64 und Archiven mit
Vorspann. Gültige komprimierte leere Verzeichnisse in Java-JARs bleiben unterstützt; ihr komprimierter Inhalt wird
ebenfalls geprüft.
POM/XML- und JSON/Gradle-Modulmetadaten müssen innerhalb von 16 MiB vollständig lesbar sein; XML ist auf 256 Ebenen und
`1000000` Token ohne Auflösung externer Entitäten begrenzt.
Beschädigter Inhalt wird vor Veröffentlichungskontingenten, Signaturwarteschlange und Prüfung abgewiesen. Signierte
Originalbytes werden nicht geändert; Signaturen und Prüfsummenbegleiter behalten ihre getrennte Verarbeitung.

## Domainprüfung

Erstellen Sie eine Domain mit `POST /api/maven/domains`. RenoP liefert einen Prüfcode mit hoher Entropie und ein
festes Nachweisziel:

- DNS-Namensräume verwenden einen TXT-Eintrag an der registrierten Wurzel. RenoP liest alle TXT-Werte und akzeptiert
  eine exakte Übereinstimmung.
- `io.github.<account>` verwendet die Bio eines öffentlichen GitHub-Benutzers oder die Beschreibung einer
  öffentlichen GitHub-Organisation.
- `io.gitlab.<account>` verwendet die Bio eines öffentlichen GitLab-Benutzers oder die Beschreibung einer
  öffentlichen GitLab-Gruppe.

Beginnen Sie eine externe Prüfung mit `POST /api/maven/domains/:domain/verify`. Je Domain ist ein Versuch alle
fünf Sekunden erlaubt. Ein Systemadministrator kann `/verify/force` verwenden; der Umgehungsaufruf wird im
Audit-Protokoll erfasst.

Verifizierte Domain und Team gelten global in der RenoP-Instanz. Dieselbe Domain kann ohne neue Verifizierung,
Reservierung oder Einladungsrunde in jedes Maven-Repository veröffentlichen.

Eine aktuelle GitLab.com-Bindung kann einen neuen Namensraum automatisch verifizieren: Das Konto muss den
persönlichen Namensraum oder eine oberste Gruppe besitzen, und der Nachweis muss jünger als eine Stunde sein.
Öffentliche Mitgliedschaft, Untergruppeneigentum und selbst gehostete Instanzen reichen nicht. Siehe
[Drittanbieteranmeldung](../security/oauth-login.md).

## Domainrechte

Maven-Teams sind global an Domains gebunden, nicht an Repositorys oder einzelne Artefakte:

- L0: öffentliche Inhalte lesen.
- L1: Artefakte veröffentlichen.
- L2: Versionen und Beschreibungen verwalten.
- L3: Teammitglieder einladen und verwalten.
- L4: Domain besitzen und übertragen.

Die Mitglieds-API akzeptiert ein bis zwanzig Benutzernamen pro Anfrage. Ergänzungen durch Nichtadministratoren
erzeugen Einladungen in der Nachrichtenzentrale. Bei Übertragung bleibt genau ein L4-Eigentümer erhalten;
ein Eigentümer darf vor Übertragung nicht austreten.

## Artefaktkatalog

`GET /api/maven/repositories/:repo/domains` listet Domains mit Artefakten in einem Repository,
`GET /api/maven/repositories/:repo/packages` durchsucht oder paginiert dessen Katalog.
`GET /api/maven/repositories/:repo/package?group=...&artifact=...` liefert Details und Versionen. L2-Mitglieder
können über zugehörige JSON-Endpunkte Beschreibungen ändern und vollständige Versionen löschen.

Die Detailantwort fasst indexierte Primärdateien, Größen, Änderungszeiten, vorhandene Prüfsummen und Abdeckung
abgetrennter Signaturen zusammen. Sie liefert höchstens 64 Primärdateien pro Version. Ist das neueste indexierte
POM höchstens 2 MiB groß, streamt und liest RenoP Projekt-, Organisations-, Lizenz-, Entwickler-, Quellverwaltungs-,
Fehlerverfolgungs-, Elternprojekt- und direkte Abhängigkeitsmetadaten. Direkte Abhängigkeiten sind auf 128 begrenzt;
Prüfsummen und Signaturen zählen nicht als Primärdateien.

Ein L2–L4-Domainmitglied oder Administrator pflegt über den Artefaktänderungsendpunkt eine getrennte
paketbezogene Markdown-README. Sie ist auf 512 KiB begrenzt, erscheint nur im Detailendpunkt und wird über die
Element- und URL-Positivliste dargestellt. Kurze POM- oder Katalogbeschreibung bleibt ein getrenntes Feld.

Alte Maven-Repositorys werden beim Upgrade in den Domainkatalog importiert. Importierte Domains sind verifiziert,
erhalten aber keine automatischen Teammitglieder. Vor neuer Veröffentlichung muss ein Administrator ausdrücklich
Zugriff vergeben. Konfigurierte Maven-Spiegel lösen fehlende Artefakte weiterhin auf.

## Ansichten und Dateirepositorys

Maven-Repositorys verwenden standardmäßig die Domainkatalog-Oberfläche. Ein Administrator kann auf die klassische
Dateibaumansicht und später zurückschalten. Die klassische Ansicht ändert nur die Darstellung: beliebige Pfade
werden abgewiesen, Veröffentlichung verlangt weiterhin verifizierte Domain und gültigen Maven-Artefakt- oder
Metadatenpfad.

Das getrennte Format `files` dient unstrukturierten Inhalten. Es unterstützt direkten Upload, Ersatz, Löschung,
S3-Speicher und Spiegel. Bewusst erzeugt es weder Prüfsummen noch POM-Dateien und verarbeitet keine
OpenPGP-Signaturen.

## Zugriff mit Maven-Clients

Lesen und Veröffentlichen verwenden `/{repo}/{maven-path}`. Konfigurieren Sie Maven oder Gradle mit einem API-Token
mit `repository:read` und/oder `repository:publish`; Basic lehnt Kontopasswörter ab. Repository-Sichtbarkeit
kontrolliert Lesezugriff, verifizierte Domainmitgliedschaft und L0–L4-Domainstufe des Kontos kontrollieren Änderungen.
Die vollständige Endpunkt- und Schemaliste steht in `web/assets/openapi.yaml`.

## Ressourcensperren

Administratoren und Moderatoren dieses Repositorys verwalten Artefakt- oder Versionssperren mit einer aktiven
Browser-Cookie-Sitzung:

- `PUT /api/maven/repositories/{repo_name}/package/locks?group={group}&artifact={artifact}`
- `DELETE /api/maven/repositories/{repo_name}/package/locks?group={group}&artifact={artifact}`

```json
{"version":"1.2.3","mode":"read","reason":"trojan"}
```

Lassen Sie `version` weg oder verwenden Sie eine leere Zeichenfolge für das ganze Artefakt. DELETE akzeptiert
`{"version":"1.2.3"}` und entfernt nur diese manuelle Sperre. Systemsperren bleiben unabhängig. API-Tokens können
Sperren nicht verwalten. Die Oberfläche lokalisiert öffentliche Gründe: `hold`, `prohibited`, `expired`, `trojan`,
`abuse`, `dmca`, `reup`, `squatting` und `quality`.

Beide Modi verhindern Änderungen. `write` erhält gespeicherte Downloads; `read` beschränkt zusätzlich Metadaten auf
Administratoren, Repository-Moderatoren, Domaineigentümer und Mitwirkende einschließlich L0 sowie Mitglieder der
gebundenen globalen Teams. Dateiinhalt, POM-Downloads, Signaturen und Prüfsummen sind für alle gesperrt. Berechtigte
Betrachter sehen Katalogdetails und ausgewertetes `maven-metadata.xml`. Andere können das Artefakt oder die Version
weder über Katalog, Suche, Verzeichnisse, Versions-API noch Statistiken entdecken. Gemeinsame XML-Metadaten lassen
verborgene Versionen weg und passen latest-/release-Werte an, ohne die gespeicherte Datei zu ändern.

Sperren erfassen beliebige Begleitdateien und zeitgestempelte SNAPSHOT-Dateien. Eingefrorene Bytes verfallen nicht
und werden nicht aus Spiegeln neu befüllt. Gemeinsame Metadaten sind bei gesperrter Version nicht überschreibbar;
auch vollständige Artefaktabkündigung und Repository-Umkonfiguration oder -Löschung sind gesperrt. Details zeigen
öffentliche `locks`, `moderator`, `member` und `version_locked`. Änderungen liefern `423` mit
`X-Renop-Error-Code: resource_locked`, verweigerte Lesezugriffe `404`.

Versionslöschung prüft jedes Koordinatensegment vor Speicheränderungen; Pfadtrenner und Punktverzeichnis-Aliasse
werden abgewiesen.

Globale Teamsperren werden von gebundenen Artefakten und Veröffentlichungsdomains geerbt. Domainantworten enthalten
öffentliche `locks`. Eine Domainsperre verhindert Prüfung, Mitgliedschaft, Eigentumsübertragung, Schließung und
neue Veröffentlichung einschließlich nicht katalogisierter Dateien und Metadaten. Lesesperren erhalten Metadaten
für vorhandene Mitwirkende und berechtigte Moderatoren, sperren aber sämtliche Bytes. Eine unabhängig verifizierte
Unterdomain behält ihre Zuständigkeit. Team- und Domainrechte bleiben gespeichert und werden nach Entfernung aller
anwendbaren Einschränkungen wieder wirksam.

Systemadministratoren und globale Moderatoren verwalten Veröffentlichungsdomains über alle Repositorys mit einer
aktiven Browsersitzung:

- `PUT /api/maven/domains/{domain}/locks`
- `DELETE /api/maven/domains/{domain}/locks`

```json
{"mode":"write","reason":"hold"}
```

PUT akzeptiert den unten dargestellten Körper, DELETE `{}`. Beide liefern `204`. API-Tokens und auf Repositorys
beschränkte Moderatoren können globale Domains nicht verwalten. Entfernen einer manuellen Domainsperre erhält
System- und geerbte Teamsperren. Domaindetails enthalten `moderator` für die aktuelle Anfrage; öffentliche,
Konto- und Repository-Domainseiten teilen dieselben Bedienelemente. Repository-Änderung, Migration und Löschung
prüfen auch gesperrte Namensräume, die nur auf Datenträger oder im Dateiindex vorliegen.

## Domainzustand und Wiederfreigabe

RenoP prüft Registry-Domains über RDAP mit dem [IANA-Bootstrap](https://data.iana.org/rdap/dns.json).
Es prüft jede Minute höchstens 16 fällige Domains. Erfolgreiche Prüfungen folgen im Abstand von sechs Stunden;
nicht verfügbare Prüfungen werden nach 15 Minuten wiederholt.

| Registry-Zustand                                                                                     | Öffentlicher Sperrgrund |
|------------------------------------------------------------------------------------------------------|-------------------------|
| `serverHold`, `clientHold`                                                                           | `hold`                  |
| `pendingDelete`, `restorable`, `redemptionPeriod`, `pendingRestore` oder überschrittenes Ablaufdatum | `expired`               |
| `clientRenewProhibited`, `serverRenewProhibited`, `renew prohibited`                                 | `prohibited`            |

RDAP-Entsprechungen mit Leerzeichen werden akzeptiert. Ein Anbieterausfall entfernt keine Beschränkung und
verlängert keinen bekannten Ablauf. Eine nicht verfügbare Registry kann keine frische Zustandsprüfung abschließen.
Nachweisprüfung und Administratorfreigabe eines Anspruchs verlangen ein gesundes Ergebnis.

Bei `io.github.<account>` und `io.gitlab.<account>` prüft RenoP das öffentliche Konto statt Registry-Ablauf.
Verifizierung erfasst unveränderliche numerische ID und Art Benutzer oder Organisation/Gruppe. Fehlendes Konto
friert Veröffentlichung ein; geänderte ID oder Kontoart gilt auch bei gleichem Anmeldenamen als Streitfall.
Alte verifizierte Anbieternamensräume ohne ID benötigen einen frischen Nachweis vor Wiederherstellung ihrer Rechte.

Eine Zustandssperre friert Domain und Inhalt ein, erhält aber Downloads und Mitgliedschaften. Die erste Sperre
rotiert den Prüfcode. Nach externer Wiederherstellung muss der aktuelle L4-Eigentümer den neuen Nachweis
veröffentlichen und **Wiederfreigabe beantragen** wählen. Das ruft `POST /api/maven/domains/{domain}/redeem` mit
aktivem Cookie `renop_session` auf. Ein Versuch je fünf Sekunden ist zulässig. Eine gesunde Hintergrundprüfung
allein stellt Kontrolle niemals wieder her. Wiederfreigabe entfernt nur die Zustandssperre; manuelle, System-
und Teamsperren bleiben unabhängig. Antworten enthalten `health` mit Zustand, Prüf- und Ablaufzeiten,
Anbieteridentität, Sperr- und Freigabezeit.

## Artefakte freigegebener Domains

Sicherheitssperren reservieren Namen standardmäßig zwei Kalenderjahre. [Domaineinstellungen](settings.md)
konfigurieren 1–100 Monate oder Jahre; Änderungen gelten für künftige Sperren. Freiwillige Schließung behält ihre
getrennte 31-Tage-Reservierung. Nach Freigabe muss ein neuer Anspruchsteller Eigentum beweisen und
Administratorfreigabe mit frischer Zustandsprüfung erhalten.

Historische Artefakte einschließlich zuvor nicht katalogisierter indexierter Dateien bleiben nach Rückforderung
herunterladbar, aber schreibgesperrt. Neue Artefaktnamen dürfen nach Domainfreigabe veröffentlichen. Der aktuelle
Domaineigentümer beantragt auf der alten Artefaktseite Zugriff mit `POST /api/tickets/maven-restorations`.
Repository-Moderator oder Systemadministrator müssen zustimmen. Freigabe prüft aktuellen Anspruch und Eigentümer
und stellt nur dieses Artefakt wieder her, gebunden an das aktuelle Domainteam. Gespiegelte und dauerhaft
abgekündigte Artefakte sind nicht wiederherstellbar. Siehe [Tickets und Prüfungen](tickets.md).

Anspruchsvorbereitung streamt Disk- oder S3-Metadaten mit einer Minute Frist. Speicherfehler oder Zeitüberschreitung
lassen den bisherigen Anspruch unverändert. Offene Veröffentlichungen bleiben im vorhandenen Prüfablauf und werden
nicht in den öffentlichen Katalog importiert.

Paketseiten bieten Administratoren und L3-/L4-Mitwirkenden eine Aktion zur Domainteamverwaltung. Sie öffnet die
bestehende Veröffentlichungsdomain-Teamseite. Mitgliedschaftsänderungen gelten für alle Pakete dieser Domain,
auch importierte Altpakete. Lange Koordinaten umbrechen getrennt von Aktionsknöpfen. Artefakt- und neueste
POM-Angaben nutzen die volle Inhaltsbreite. Abhängigkeitsformate unterstützen animierten Wechsel und Tastaturbedienung.

Der Sperrdialog bietet für eine manuelle Sperre der gewählten Ressource direkt deren Entfernung an. Geerbte
Beschränkungen müssen an Veröffentlichungsdomain oder globalem Team geändert werden; Systemsicherheitssperren
behalten ihre Wiederfreigabe- und Wiederherstellungsabläufe.

Maven-Katalog- und Detailantworten enthalten Paket-Sperrzustand einschließlich geerbter Beschränkungen. Die
Oberfläche zeigt Sperrmarkierung und ausdrückliche Entsperraktion für die manuelle Sperre der gewählten Ressource.
Entsperren entfernt nur diese manuelle Sperre, keine übergeordneten oder Systembeschränkungen.

Jede Sperr-API akzeptiert außerdem `reason: custom` mit nicht leerem `reason_text` von höchstens 256 Zeichen.
Text ist für berechtigte Ressourcenbetrachter sichtbar, wird als Klartext dargestellt und darf keine Steuerzeichen
enthalten. Lassen Sie bei vorgegebenen Gründen `reason_text` weg.

```json
{"mode":"write","reason":"custom","reason_text":"Awaiting source verification"}
```
