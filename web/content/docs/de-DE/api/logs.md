---
title: Globale Protokolle und Kontoaktivitäten
order: 13
category: API-Referenz
description: Betriebsdiagnosen durchsuchen und Kontoaktivitäten filtern
---

# Globale Protokolle und Kontoaktivitäten

## Zugriff

Öffnen Sie **Globale Protokolle** im Administratorbereich. Der globale Endpunkt erfordert aktuell gültige
Systemadministratorrechte; API-Tokens benötigen außerdem `admin:audit`. Repository-Moderatoren erhalten dadurch
keinen Zugriff. Persönliche Aktivitäten bleiben auf das aktuelle Konto beschränkt. Ein Administrator kann die
Aktivitäten eines anderen Kontos einsehen.

Der Initiator ist das Konto, das die Aktion angefordert hat; der Operator ist das Konto oder der Hintergrundprozess,
das beziehungsweise der sie ausgeführt hat. Vorhandene direkte Aktionen und historische Zeilen verwenden den
Operator auch als Initiator. Beide Identitätsfelder unterliegen in persönlichen Ansichten denselben Maskierungs-
und Filterregeln. Die Quelle bleibt in `trigger`. Umbenennung und Bereinigung stillgelegter Konten berücksichtigen
beide Identitäten.

```http
GET /api/auth/logs?kind=system&severity=error&trigger=http&page=1&page_size=20
GET /api/auth/profile/audit-logs?action=LOGIN&from=1788739200000&until=1788825599999
GET /api/auth/users/alice/audit-logs?operator=admin&trigger=web
```

## Filter

Filter werden mit UND verknüpft. Textfilter vergleichen exakte Werte; ein leerer Wert entfernt den Filter.
Zeitsteuerelemente verwenden die lokale Browserzeit und senden Unix-Millisekunden. Ungültige Filter liefern `400`
mit `LOG_FILTER_INVALID`. Aktion und Quelle sind auf 64 Byte begrenzt, Konto und Operator auf 255 Byte.

| Parameter           | Werte                                                                      |
|---------------------|----------------------------------------------------------------------------|
| `kind`              | `audit`, `system`                                                          |
| `action`            | Exakte Aktions-ID, etwa `LOGIN`, `SYSTEM_LOG`, `SYSTEM_HTTP_ERROR`         |
| `operator`          | Exakter Benutzername; die eigene Ansicht akzeptiert auch `@administrator`  |
| `initiator`         | Exakter Benutzername; die eigene Ansicht akzeptiert auch `@administrator`  |
| `username`          | Betroffenes Konto, nur in der globalen Ansicht                             |
| `trigger`           | Exakte Quelle: `web`, `api`, `http`, `system`, `unknown`                   |
| `severity`          | `info`, `warning`, `error`                                                 |
| `from`, `until`     | Einschließliche Grenzen in Unix-Millisekunden; jede Grenze kann entfallen  |
| `page`, `page_size` | Standardwerte `1`, `20`; Seitengröße `1`–`200`; Offset höchstens `1000000` |

## Sichtbarkeit

Antworten verwenden das vorhandene protobuf `AuditLogList` mit den ergänzten Feldern `kind`, `trigger`, `initiator`
und `severity`. Persönliche und kontobezogene Aktivitätsendpunkte beschränken `kind` stets auf `audit`. Persönliche
Ansichten zeigen andere Operatoren maskiert als Administrator an; `operator=@administrator` wählt diese sichtbare
Gruppe aus. Das Erraten eines anderen Operatornamens liefert `400`, auch bei unbekannten Namen. Filter können daher
keinen verborgenen Administrator offenlegen. `username` kann den Geltungsbereich eines Kontoendpunkts nicht erweitern.

## Systemdiagnosen

Prozessprotokolle werden nach dem Start der Hintergrunddienste erfasst. Fehler des HTTP-Servers werden aufgezeichnet,
ohne öffentliche Aufrufer mit Diagnosedetails zu versorgen. Übliche Muster für Passwörter, Zugangsdaten-Header,
Tokens und Zugangsdaten in URLs werden vor der Speicherung unkenntlich gemacht. Datensätze sind auf 4096 Byte
begrenzt. Bestehende Erzeuger leiten die Quelle aus der Anmeldemethode ab; migrierte historische Zeilen verwenden
`unknown`. Unstrukturierte Prozessmeldungen erhalten einen anhand von Schlüsselwörtern bestimmten Schweregrad;
strukturierte HTTP-Fehler verwenden `error`.

## Aufbewahrung und Zustellung

Ein einzelner Verbraucher schreibt Aktivitäts- und Systemdatensätze. Beim regulären Herunterfahren wird die
ursprüngliche Prozessprotokollierung wiederhergestellt und die Warteschlange abgearbeitet. Sie fasst 500 Datensätze.
Ist sie voll, verwenden Aktivitäten den bestehenden synchronen Ersatzpfad. Prozessmeldungen bleiben in der
ursprünglichen Ausgabe, erhöhen den Fehlerzähler und erzeugen einen Überlaufdatensatz, sobald wieder Platz besteht.
Speicherfehler werden nur in das ursprüngliche Prozessprotokoll geschrieben, um Rekursion zu verhindern.
Aktivitäten behalten die konfigurierte `audit_log`-Aufbewahrung und Zeilengrenze. Systemdatensätze haben eine eigene
Grenze von höchstens 30 Tagen und 10000 Zeilen; niedrigere konfigurierte Grenzen bleiben wirksam. Die Bereinigung
läuft alle zehn Minuten. Aufbewahrung nach Kontostilllegung und Regeln zur endgültigen Audit-Löschung gelten auch
für zugehörige Systemdatensätze. Historische Prozessprotokolle werden nicht importiert.
