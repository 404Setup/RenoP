---
title: Kontoregistrierung
order: 6
category: Sicherheit
description: Registrierung, E-Mail-Bestätigung und Kontoerstellung über GitHub aktivieren
---

# Kontoregistrierung

## Registrierungseinstellungen

Registrierung ist standardmäßig deaktiviert. Ein Administrator kann sie in den Diensteinstellungen aktivieren.
Ist sie deaktiviert, liefern `/account/register` und Registrierungsvorgänge `404`;
der öffentliche Statusendpunkt bleibt erreichbar. Die folgenden Einstellungen zeigen die Standardwerte:

```yaml
registration:
  enabled: false
  default_permissions: [base]
  ip_limit: 1
  ip_interval: {value: 3, unit: week}
  provider_cooldown: {value: 12, unit: hour}
```

Die Einstellung **Standardberechtigungsgruppe** gewährt bei der Kontoerstellung die gewählten System- und
Repository-Berechtigungen, auch bei Drittanbieterregistrierung. Standard ist `default_permissions: [base]`.
Änderungen wirken nicht auf bestehende Konten. Ältere Einstellungsclients, die `default_permissions` auslassen,
erhalten die konfigurierten Rechtevergaben.

Nur erfolgreiche Registrierungen verbrauchen das IP-Kontingent. Standardmäßig ist ein Konto je drei Wochen erlaubt,
gerechnet ab der ersten erfolgreichen Registrierung. Gleichwertige IPv4- und IPv6-Schreibweisen teilen dasselbe Limit.
Kontostilllegung stellt das Kontingent nicht wieder her. Limits bleiben über Neustarts hinweg erhalten.
Anzahlen müssen zwischen 1 und 10.000 liegen; Zeiträume müssen positiv sein, `minute`, `hour`, `day`, `week`
oder `month` verwenden und höchstens 365 Tage umfassen. Ein Monat entspricht 30 Tagen.

## Konto erstellen

Öffnen Sie die Registrierungsseite von der Anmeldung aus. Benutzernamen bestehen aus 4–18 ASCII-Buchstaben,
Ziffern oder Unterstrichen und werden kleingeschrieben gespeichert. Optionale Anzeigenamen erlauben
36 Unicode-Zeichen. Passwörter sind erforderlich und umfassen 6–72 UTF-8-Bytes.

Bei aktiviertem E-Mail-Versand sind E-Mail-Adresse und achtstelliger Bestätigungscode erforderlich.
Codes laufen nach zehn Minuten ab und erlauben fünf falsche Versuche. Verwenden Sie während der Bestätigung
denselben Browser und dieselbe IP-Adresse. Der Versand nutzt die bestehende serielle E-Mail-Warteschlange,
Empfängerrichtlinien, Kontingente und Ratenlimits. Die Seite zeigt den Zustellstatus.
Bei manueller Registrierung ohne E-Mail-Versand ist die Adresse optional. Melden Sie sich nach erfolgreicher
Registrierung mit den neuen Zugangsdaten an. Bei aktiviertem E-Mail-Versand wird eine Erfolgsnachricht eingereiht.

## Über GitHub registrieren

Eine noch nicht verknüpfte GitHub-Anmeldung öffnet die Bestätigungsseite. RenoP fordert `read:user read:org user:email`
an, wählt eine verifizierte echte Kontaktadresse und schließt No-reply-Adressen aus. Ein E-Mail-Code ist nicht nötig.
Die Autorisierung ist an ein zehn Minuten gültiges HttpOnly-Browser-Cookie gebunden; jeder Callback-State ist einmalig.

Bestätigen Sie innerhalb von zehn Minuten und setzen Sie ein Passwort. Vor der Bestätigung existiert kein nutzbares
Konto.
Ein Ablauf entfernt ausstehende personenbezogene Daten und hindert dieselbe GitHub-Identität für die konfigurierte
Wartezeit am erneuten Start; standardmäßig zwölf Stunden nach Ablauf. Wählen Sie, ob Benutzername, Anzeigename
und Avatar importiert werden sollen. Lokale Namenslimits gelten weiterhin; einen belegten Benutzernamen müssen Sie
manuell ersetzen. Fehlende optionale Daten oder ein Avatar oberhalb von Größen- oder Kontingentlimits verhindern
die Registrierung nicht.

## Registrierungs-API

Öffentliche JSON-Anfragen verlangen `Content-Type: application/json` und sind auf 4096 Bytes begrenzt.
Die Bestätigung benötigt zusätzlich das private HttpOnly-Registrierungs-Cookie. Speichern Sie Passwort, Code
oder E-Mail-Ticket niemals im Browserspeicher.

- `GET /api/auth/registration/status`: Verfügbarkeit und E-Mail-Anforderungen lesen.
- `GET /api/auth/registration/pending`: Ausstehende Bestätigung dieses Browsers lesen.
- `POST /api/auth/registration/code`: Code einreihen; liefert `202` mit privatem Versandbeleg.
- `POST /api/auth/registration`: Registrierung bestätigen.
- `GET /api/settings/registration`, `PUT /api/settings/registration`: Registrierungseinstellungen lesen oder ändern
  (Administrator).

```json
{
  "username": "new_user",
  "nickname": "New User",
  "email": "user@example.com",
  "password": "a unique long password",
  "code": "12345678"
}
```

Verwenden Sie bei Bestätigung einer ausstehenden GitHub-Registrierung `provider: "github"`, behalten Sie die
verifizierte
E-Mail-Adresse bei und lassen Sie `code` weg. `import_avatar: true` fordert Avatarimport an. Erfolg liefert `201`
mit `username` und `avatar_imported`, ohne eine Anmeldesitzung anzulegen. Konflikte liefern `409`, abgelaufene
oder ungültige Bestätigungen `400`, erschöpfte IP-Limits oder Anbieterwartezeiten `429`.
Konto, E-Mail, Anbieterbindung, IP-Abrechnung und Verbrauch der Bestätigung werden gemeinsam übernommen.

Andere konfigurierte Dienste folgen den [Regeln zur Drittanbieterregistrierung](./oauth-login.md).
Senden Sie ihre Anbieterkennung sowohl für Codeausstellung als auch für Bestätigung.
Eine fehlende oder nicht verifizierte Anbieter-E-Mail verlangt immer einen RenoP-Bestätigungscode;
diese Registrierung kann ohne verfügbaren E-Mail-Versand nicht abgeschlossen werden.
Verifizierte Anbieter-E-Mail-Adressen benötigen keinen zusätzlichen Code.
