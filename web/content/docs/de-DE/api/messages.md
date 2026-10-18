---
title: API der Nachrichtenzentrale
order: 7
category: API-Referenz
description: Kontobenachrichtigungen, ungelesene Nachrichten, Arbeitsabläufe und Administratorankündigungen
---

# API der Nachrichtenzentrale

Nachrichtenrouten erfordern eine Anmeldung. Erfolgreiche Antworten verwenden binäres protobuf und werden nicht
zwischengespeichert. Ein API-Token benötigt `messages:read`; zum Erstellen von Administratorankündigungen sind
zusätzlich `admin:notifications` und die Administratorrolle des Kontos erforderlich.

Erfolgreiche Antworten verwenden `application/x-protobuf`. Senden Sie Ankündigungen als binären
`SendNotificationRequest`. Die folgenden JSON-Beispiele zeigen dekodierte Felder, nicht das Übertragungsformat.

## Nachrichten auflisten oder bereinigen

- **Auflisten**: `GET /api/messages?limit=30&cursor=...`
- **Erledigte Nachrichten löschen**: `DELETE /api/messages`
- `limit` liegt zwischen 1 und 100. `cursor` ist der undurchsichtige `next_cursor` der vorangegangenen Seite.
- Die Bereinigung löscht keine Nachricht, deren zugehörige Aktion noch `pending` ist.

### Beispiel einer dekodierten Antwort

```json
{
  "messages": [
    {
      "id": "00000000-0000-4000-8000-000000000001",
      "kind": "announcement",
      "severity": "info",
      "title": "Maintenance",
      "body": "Maintenance starts at 02:00 UTC.",
      "action_status": "",
      "created_at": 1787731200000,
      "read_at": 0
    }
  ],
  "unread_count": 1,
  "next_cursor": ""
}
```

## Anzahl ungelesener Nachrichten abrufen

- **Pfad**: `GET /api/messages/unread-count`
- **Dekodierte Antwort**: `{"unread_count":3}`

## Nachrichten markieren oder löschen

### Einzelne Nachricht

- **Als gelesen markieren**: `POST /api/messages/:id/read`
- **Löschen**: `DELETE /api/messages/:id`
- Das Löschen einer Nachricht eines anderen Kontos liefert `404`. Eine noch offene Aktionsnachricht liefert beim
  Löschen `409`.

### Alle Nachrichten

- **Alle als gelesen markieren**: `POST /api/messages/read-all`
- Die Antwort enthält die Anzahl aktualisierter Zeilen.

## Administratorankündigung senden

- **Empfänger suchen**: `GET /api/messages/admin/users?q=alice` liefert höchstens acht Namen.
- **Senden**: `POST /api/messages/admin`
- Setzen Sie `all` auf `true`, um alle Konten anzusprechen, oder geben Sie einen oder mehrere exakte `recipients` an.
  Der Server begrenzt Titel, Inhalt, Schweregrad und Empfängerzahl.

```json
{
  "recipients": ["alice", "bob"],
  "all": false,
  "severity": "warning",
  "title": "Scheduled maintenance",
  "body": "The service will restart at 02:00 UTC."
}
```

Einladungen und Systemergebnisse werden von den jeweils zuständigen Diensten erstellt. Nachrichten über das Entfernen
aus einem Paketteam nennen Repository und Paket beziehungsweise Maven-Domain, geben jedoch nicht das ausführende
Mitglied preis. Prüfaufgaben senden deduplizierte `review_pending`-Nachrichten an berechtigte Prüfer. Die erste
Entscheidung entfernt alle verbleibenden Prüferkopien und sendet dem Antragsteller genau ein lokalisiertes
`review_result`, ohne die Identität des Prüfers offenzulegen.

## Benachrichtigungen für eine bestimmte Sitzung

Setzen Sie `session_id` auf die öffentliche ID einer Browsersitzung und geben Sie genau einen Empfänger mit
`all: false` an. Eine leere ID erhält die Zustellung an alle Zugangsdaten dieses Kontos. Der Server prüft erneut,
ob die Sitzung noch aktiv ist und zum Empfänger gehört. Ein widerrufenes oder abgelaufenes Ziel liefert `409`.

`GET /api/messages/admin/sessions?username=alice&cursor=...` listet aktive Sitzungen mit höchstens 100 Einträgen pro
Seite. Folgen Sie `next_cursor`, um weitere Sitzungen abzurufen. Die Antwort enthält öffentliche IDs, Geräteangaben
und Zeitstempel, niemals Sitzungsgeheimnisse. Für API-Token-Aufrufe sind Administratorrechte und
`admin:notifications` erforderlich.

Listen, Ungelesen-Zähler und einzelne oder gesammelte Lese- und Löschaktionen bleiben auf die angemeldete Sitzung
beschränkt. Andere Sitzungen und API-Tokens können eine sitzungsbezogene Nachricht weder abrufen noch verändern,
auch wenn ihre ID bekannt ist oder die API-Anfrage zusätzlich das Ziel-Cookie enthält. Solche Nachrichten werden
nicht per E-Mail versendet. Der Browsereditor zeigt bei genau einem Empfänger eine animierte eigene Sitzungsauswahl
und verwendet standardmäßig alle Sitzungen.

```json
{"recipients":["alice"],"all":false,"session_id":"00000000-0000-4000-8000-000000000001","severity":"info","title":"Session notice","body":"Only this browser session can read this notification."}
```
