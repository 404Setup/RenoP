---
title: Ticket-API
order: 13
category: API-Referenz
description: Dauerhafte Tickets für Rückmeldungen, Vorschläge, Meldungen, Eigentumsübertragungen und Veröffentlichungsfreigaben; bestehende Prüfungskennungen und offene Veröffentlichungen bleiben erhalten.
---

# Ticket-API

Tickets verbinden Rückmeldungen, Vorschläge, Meldungen, Eigentumsübertragungen und Veröffentlichungsfreigaben in
einem dauerhaften Arbeitsablauf. Die Ticketzentrale ersetzt die frühere Prüfungszentrale; bestehende
Arbeitsablauf-IDs und offene Veröffentlichungen bleiben erhalten.

## Geltungsbereich und Zugangsdaten

Jede Route benötigt ein aktives Browsercookie `renop_session`. Basic-Zugangsdaten, Bearer-API-Tokens und
Sitzungstokens ohne dieses Cookie werden abgelehnt. Öffnen Sie `/account/tickets`; alte Links
`/account/reviews` leiten dorthin weiter.

Repository-Moderatoren sehen jeden Ticketstatus in ihrem Bereich, einschließlich der Teamstufe.
Systemadministratoren sehen alle Bereiche. T3-/T4-Mitglieder bearbeiten nur zugewiesene Eigentums- und
Erstellungsabläufe. Teamfreigabe erfolgt weiterhin vor Repository-Freigabe. Antragstellerhistorie folgt der
unveränderlichen Kontoidentität.

Bearbeitendes Personal sieht andere Personalidentitäten innerhalb berechtigter Tickets. Antragsteller erhalten
niemals `assignee`, `escalated_by` oder `decided_by`. Ein gemeldetes Konto kann seine Meldung auch als Administrator
weder lesen noch bearbeiten. Das gemeldete Ziel erhält weder Melderidentität noch Ticketzugriff.

Offene Hinweise folgen der aktuellen Freigabestufe. Endergebnisse benachrichtigen den Antragsteller über Nachrichten
und, falls aktiviert, E-Mail in seiner Kontosprache. Ein gemeldetes Ziel erhält nur bei Abschluss mit `upheld` einen
getrennten Hinweis mit Ressource und Ergebnis, ohne Ticket-ID, Melder, Personal oder privaten Text. Verwerfung und
Rücknahme benachrichtigen das Ziel nicht. Vorhandene E-Mail-Szenenkennungen bleiben kompatibel.

Audit-Ereignisse zu Meldungen lassen Konto-, Operator-, Sitzungs- und IP-Identität weg. Personalzuordnung bleibt
innerhalb berechtigter Tickets.

## Rückmeldungen, Vorschläge oder Meldungen einreichen

POST /api/tickets akzeptiert `kind` (`feedback`, `suggestion`, `report`), `title` mit 1–160 Zeichen, `body` mit
1–8000 Zeichen und optional `repository`. JSON ist auf 48 KiB begrenzt. Unterstützungsanfragen erlauben je Konto
höchstens 16 offene und 24 neue Anfragen pro 24 Stunden. Alle Abläufe teilen eine globale Grenze von 4096 offenen
Aufgaben.

Eine Meldung erfordert zusätzlich `target` mit `format`, `repository`, `name` und optional `version`. Formate sind
`user`, `superteam`, `maven-domain`, `maven`, `cargo`, `npm` und `docker`. Globale Ressourcen lassen Repository weg.
Paketmeldungen müssen Repository-Format und aktuellem Lesezugriff entsprechen. Melden Sie fremde Konten, sichtbare
Pakete oder Versionen, Veröffentlichungsdomains oder Teams. Eigene Ressourcen, verborgene Ressourcen und doppelte
offene Meldungen werden abgewiesen.

Erstellung liefert `201`, das Ticket und `Location`. Eine Meldung erfasst Zieleigentümer mit unveränderlichen
Konto-IDs. `upheld` sperrt weder automatisch ein Konto noch ein Paket. Wenden Sie die passende bestehende
Moderationsaktion an, bevor Sie ein Sanktionsresultat aufzeichnen.

```json
{"kind":"report","title":"Package report","body":"Please investigate this version.","target":{"format":"npm","repository":"npm","name":"@platform/tool","version":"1.0.0"}}
```

## Übernehmen, eskalieren und abschließen

POST /api/tickets/{id}/action akzeptiert `action`: `claim`, `release`, `escalate`, `process`, `complete` oder
`close`. Personal muss vor Bearbeitung oder Entscheidung übernehmen. Die Übernahme ist atomar; anderes Personal
behält Lesezugriff, aber keine Bearbeitung. Ein Systemadministrator darf mit `force: true` ein Moderatorenticket
übernehmen, aber keinen anderen Administrator verdrängen, der es nicht freigegeben hat.

Eskalation gibt das Ticket frei und beschränkt die nächste Übernahme auf Systemadministratoren. Ein Administrator
darf an einen anderen eskalieren. Jedes Ticket erlaubt drei Eskalationen. Danach muss der nächste Bearbeiter
abschließen: Freigabe, weitere Eskalation und erzwungene Übernahme sind deaktiviert. Teamfreigabe gibt die
Zuweisung für die folgende Repository-Stufe frei.

Bei Unterstützungstickets erfasst `process` einen bearbeiteten Zustand ohne Abschlussbenachrichtigung;
`complete` beendet, `close` schließt es. Diese Aktionen benötigen nicht leeres `response` mit höchstens
4096 Zeichen. Rückmeldungen und Vorschläge verwenden `outcome: resolved`, Meldungen `upheld` oder `dismissed`,
Schließen `closed`. Aktions-JSON ist auf 24 KiB begrenzt. Veröffentlichung und Eigentum nutzen nach Übernahme die
unten beschriebene Entscheidungsroute.

Übernahmeberechtigung folgt der aktuellen Rolle des Bearbeiters: Beförderung schützt einen Administrator sofort;
Entzug von Administratorrechten ermöglicht Übernahme vor Erreichen der Eskalationsgrenze.

GET /api/tickets/{id} liefert berechtigte Details und ein aus aktuellen Rechten und Zuweisung abgeleitetes
`actions`-Array. Verwenden Sie es zur Anzeige von Bedienelementen. Zuweisungskonflikte liefern `409` mit
`ticket_claim_required`, `ticket_occupied` oder `ticket_escalation_limit`.

## Übertragungsregeln

Der Antragsteller braucht wirksames L4-Eigentum am Projekt oder an der Veröffentlichungsdomain beziehungsweise
aktuelle Repository- oder Systemverwaltungsrechte. Übertragung in ein globales Team erfordert dessen Mitgliedschaft.
Ein T3-/T4-Verwalter des prüfenden Teams oder Systemadministrator muss zustimmen oder ablehnen. Ein Antragsteller
mit Prüfungsrechten darf über seine eigene Aufgabe entscheiden.

Übertragungen verschieben nur die Eigentumsbindung. Paketmitglieder werden weder kopiert noch entfernt.
Direkte Übertragung zwischen zwei Teams ist unzulässig: Geben Sie ein geeignetes Projekt zuerst in persönliches
Eigentum zurück und stellen Sie anschließend einen getrennten Übertragungsantrag.

Docker-Images mit Namensraum und npm-Pakete mit Bereich können nicht persönlich werden, weil ihre Namen das
unveränderliche Teampräfix reservieren. Gespiegelte Ressourcen können nicht übertragen werden.

## Veröffentlichungsregeln

Maven-Repositorys können Prüfungen deaktivieren, nur die erste Version eines neuen Artefakts oder jede Version
prüfen. Aktivierte Prüfung deaktiviert Wiederveröffentlichung. Lokale Paketdateien werden bestätigt, aber aus dem
öffentlichen Index entfernt, bis ein Repository-Moderator oder Systemadministrator entscheidet. Spiegeldownloads
laufen niemals durch diesen Ablauf.

Bei erforderlichen abgetrennten GPG-Signaturen endet zunächst die Signaturprüfung. Eine gültige Version geht dann
in Veröffentlichungsprüfung. Dateien derselben Version gehören zu einer Aufgabe, einschließlich Prüfsummen,
Signaturen und Maven-Metadaten. Eine fünfsekündige Beruhigungsfrist nach der letzten Datei verhindert Entscheidungen
während laufendem Upload. Eine freigegebene Version wird gegen spätere Dateiergänzungen versiegelt.

Bei npm halten beide Prüfungsrichtlinien den ausdrücklichen Erstellungsantrag fest, ohne den Namen zu reservieren.
T2 beginnt stets mit T3-/T4-Teamfreigabe. Bei aktivierter Repository-Erstellungsprüfung geht dieselbe Aufgabe danach
an einen Repository-Moderator; sonst wird das Paket atomar erstellt. Endfreigabe prüft Repository-Rechte und
aktuelle Teammitgliedschaft erneut und weist dem Antragsteller L4 zu. Unter `new_packages` werden spätere Versionen
normal veröffentlicht. Unter `every_version` verbirgt RenoP auch jedes Archiv und erhält begrenzte Manifest- und
dist-tag-Daten bis zur Freigabe; unveränderliche Version und Tags werden gemeinsam erfasst. Anbieterinhalte
erzeugen niemals Aufgaben.

Cargo speichert und verbirgt das Crate-Archiv, ohne Sparse-Index oder öffentlichen Katalog zu ändern. Freigabe
trägt die unveränderliche Version in beide Metadatenspeicher ein, bevor das Archiv sichtbar wird. Ablehnung entfernt
das verborgene Archiv. Unter `new_packages` bleibt das Crate neu, bis die erste sichtbare Version freigegeben ist.
Gespiegelte Crates umgehen die Prüfung.

Docker-T2-Erstellung folgt denselben geordneten Team- und optionalen Repository-Stufen wie npm. Endfreigabe prüft
lokale und vorgelagerte Namen sowie Repository- und aktuelle Teamrechte erneut, bevor das Image reserviert wird.
Unter `new_packages` erscheinen spätere Manifeste normal. Unter `every_version` bleibt jedes exakte Manifest bis
Freigabe eine begrenzte virtuelle Datei; Referenz und Tag gelangen nicht in Speicher oder Katalogtabellen. Ein
neuer Tag kann so keinen bestehenden Tag desselben Digests verbergen. Freigabe erfasst Manifest, Blob-Verbindungen,
Tag und Entscheidung atomar. Spiegelimporte umgehen die Prüfung.

## Aufgaben auflisten

GET /api/tickets liefert eine begrenzte Seite. `view` erlaubt `reviewer` oder `requested`; `status` erlaubt
`unprocessed`, `in_progress`, `processed`, `closed`, `completed` oder `all`. `limit` beträgt 1–100, `offset`
ist nichtnegativ. Der kommagetrennte Filter `types` akzeptiert Arbeitsablauf-Ressourcentypen sowie `support`,
`user`, `superteam`, `maven-domain`, `maven`, `cargo`, `npm` und `docker`.

`ticket_status` ist der gemeinsame Lebenszyklus. Das vorhandene Feld `status` behält das Ablaufresultat
`pending`, `approved`, `rejected` oder `cancelled`. Bestehende Datensätze erhalten bei der ersten Übernahme
Ticketzustand.

Die Antwort enthält `tasks`, `total`, `limit`, `offset` und aufgelöstes `view`. Aufgaben erhalten Quell- und
Zielteampräfix, aktuelles Prüferteam, Antragsteller-Anzeigename, Zeiten, Zustand und abgeschlossene Entscheidungsdaten.
Nicht leeres `review_team_prefix` weist an dessen T3-/T4-Mitglieder zu. Teamfreigabe einer T2-Paketerstellung löscht
es, erhält aber `target_team_prefix` und `pending` für die Repository-Prüfung. Veröffentlichungsaufgaben enthalten
zusätzlich `resource_version`, `file_count`, `total_size` und neueste Dateizeit. Ausdrückliche npm-/Docker-Erstellung
nutzt den reservierten Wert `@create` für `resource_version` und stellt die begrenzte JSON-Anfrage über dieselbe
Datei-API bereit.

## Übertragung beantragen

POST /api/tickets/super-team-transfers akzeptiert `resource_type`, `repository`, `resource_key` und
`target_team_prefix`. Maven-Veröffentlichungsdomains lassen `repository` weg. Maven-Artefakte verwenden
`groupId:artifactId` als Schlüssel. Leeres Ziel beantragt Rückkehr zu persönlichem Eigentum.

Je Ressource darf unabhängig vom Ziel nur eine Eigentumsübertragung offen sein. Erstellung liefert
`201 Created`, den Aufgabenkörper und deren API-Adresse.

## Prüfdateien

GET /api/tickets/{id}/files liefert höchstens 256 repositoryrelative Dateien mit stabiler Dateikennung, Größe,
Uploadzeit und Markierung kritischer Dateien. GET /api/tickets/{id}/files/{file_id} streamt eine verborgene Datei.
Zugriff haben nur Antragsteller, T3-/T4-Mitglieder des aktuell zugewiesenen Teams, zuständige Repository-Moderatoren
oder Systemadministratoren mit Browsersitzung.

Die Web-Prüfungszentrale lädt Dateien mit höchstens vier adaptiven Arbeitern und wiederholt jeden Fehler zweimal.
Nach vollständigem Erfolg erstellt sie im Browser ein ZIP mit Standard-Repository-Pfaden. Scheitert eine Datei
weiterhin, öffnet sie kritische Dateien einzeln statt ein unvollständiges Archiv bereitzustellen.

## Entscheiden oder zurücknehmen

Der aktuelle Akteur muss das Ticket in dieser Stufe übernommen haben. POST /api/tickets/{id}/decision akzeptiert
`approved` oder `rejected`. Freigabe einer T2-Paketerstellung erstellt das Paket oder gibt dieselbe Aufgabe bei
Repository-Prüfung als `pending` mit leerem `review_team_prefix` zurück. Ablehnung einer Eigentumsübertragung
verlangt einen nicht leeren Grund mit höchstens 512 Zeichen. Veröffentlichungsablehnung erfordert `reason_code`:
`invalid_metadata`, `quality`, `policy_violation`, `copyright`, `malware` oder `custom`. Ein eigener Grund ist auf
505 Zeichen begrenzt. Freigabe speichert Versionsmetadaten vor Dateisichtbarkeit; Ablehnung löscht verborgene
Dateien. Beide behalten den dauerhaften atomaren Entscheidungsvergleich.

DELETE /api/tickets/{id} erlaubt dem Antragsteller, offene Unterstützungs-, Eigentumsübertragungs- oder
Maven-Wiederherstellungsanfragen zurückzunehmen. Es schließt das Ticket und verhindert spätere Entscheidungen.
Veröffentlichungsaufgaben können darüber nicht abgebrochen werden. Gleichzeitige Endentscheidungen können die
Ressource nicht zweimal ändern.

## Fehlerbehandlung

Fehler enthalten stabilen `X-Renop-Error-Code`. `400` bedeutet fehlerhafte Filter, Ressourcenidentitäten oder
Entscheidungen. `403` bedeutet fehlendes Eigentum, Zielteammitgliedschaft oder Prüfungsrechte. `404` bedeutet
fehlende Aufgabe oder Prüfdatei. `409` umfasst doppelte offene Anträge, abgeschlossene Aufgabe, geändertes Eigentum,
eingeschränkte Übertragung oder weiterhin hochgeladene Veröffentlichungsdateien.

Clients müssen registrierte Codes lokalisieren und dürfen den Antwortkörper nicht direkt anzeigen.

## Ein zurückgefordertes Maven-Artefakt wiederherstellen

`POST /api/tickets/maven-restorations` erfordert das aktive Cookie `renop_session` des aktuellen
L4-Veröffentlichungsdomain-Eigentümers:

```json
{"resource_type":"maven_artifact","repository":"releases","resource_key":"com.example:demo"}
```

Die Route liefert eine `maven_restore`-Aufgabe mit `pending` und HTTP `201`; ein gleichwertiger offener Antrag
liefert `409`. Repository-Moderatoren und Systemadministratoren sehen die Aufgabe. Bestehende Entscheidungs- und
Abbruchrouten gelten. Freigabe prüft Domainanspruch, aktuelle Eigentumsrechte und unabhängige Sperren atomar erneut,
bevor Veröffentlichung und aktuelle Domain-Teambindung wiederhergestellt werden. Geänderter Anspruch beendet
den veralteten Antrag. Ablehnung oder Abbruch erhält Einschränkung und Downloads. Offene Anträge sind auf 64 je
Konto und 4096 insgesamt begrenzt. Diese Aufgaben haben kein herunterladbares Prüfarchiv.

Der Meldungseditor bietet bearbeitbare Betreffzeilen für Spam, Missbrauch, Malware, Urheberrecht, Identitätsanmaßung
und weitere Anliegen. Meldung des eigenen Profils bleibt verborgen; der Server verweigert Selbstmeldungen unabhängig
anhand unveränderlicher Konto-IDs. Ticketkategorie und Geltungsbereich verwenden dieselben beschrifteten
Steuerelemente wie Einstellungen.

## Gesprächsnachrichten und Anfragegrenzen

Die erste Liste verwendet `status=all`; Öffnen der Ticketzentrale setzt alte Filter zurück.

GET /api/tickets/{id}/messages liefert die neuesten 50 Nachrichten in chronologischer Reihenfolge. `limit`
akzeptiert 1–100; verwenden Sie `X-Renop-Next-Cursor` als `before`, um ältere Nachrichten zu lesen.
POST /api/tickets/{id}/messages akzeptiert `body` mit höchstens 16384 Zeichen in einer 24-KiB-JSON-Anfrage.
Sitzungs- und Ticketrechte werden bei Bestätigung erneut geprüft. Geschlossene Tickets verweigern neue Kommentare.
Je Konto sind 20 Kommentare pro Minute und 200 pro Stunde erlaubt, je Ticket höchstens 1000. Unterstützungserstellung
erlaubt zusätzlich sechs Anfragen je zehn Minuten. Zulassung hat getrennte Lese- und Schreibbudgets;
Verweigerungen liefern `429` und `review_limit`.
