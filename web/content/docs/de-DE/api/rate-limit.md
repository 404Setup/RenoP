---
title: Ratenbegrenzung und Schutz
order: 12
category: API-Referenz
description: Ratenlimits, Anomalieerkennung und IP-Schutzrichtlinien
---

# Ratenbegrenzung und Schutz

RenoP verwendet mehrstufige Ratenlimits und Maßnahmen gegen Anomalien, um Dienste vor Brute-Force-Angriffen,
Denial of Service und automatisiertem Auslesen zu schützen.

## Ratenlimits für anonyme Zugriffe

Für nicht authentifizierte Client-IP-Adressen begrenzt ein Token-Bucket-Algorithmus mit gleitendem Zeitfenster die
Anfragen:

- **Öffentliche Artefaktdownloads**: Großzügige Ratenlimits.
- **Suche und Metadaten**: Strengere Limits; bei Überschreitung wird `429 Too Many Requests` zurückgegeben.

## Wiederholte Authentifizierungsfehler und IP-Sperren

- Ungültige Zugangsdaten oder Anmeldeversuche mit `401 Unauthorized` oder `403 Forbidden` werden pro IP gezählt.
- Nach zehn Fehlern liefern weitere Anfragen `403 Forbidden`. Der Zähler läuft fünf Minuten nach dem letzten
  gezählten Fehler ab; abgewiesene Anfragen verlängern diesen Zeitraum nicht.
- Anonyme Berechtigungsaufforderungen und Berechtigungsverweigerungen bei gültigen Sitzungen zählen nicht mit.
  Frontend-Seiten und statische Assets bleiben erreichbar.

## Nebenläufigkeitsgrenze (`max_active_requests`)

Konfigurieren Sie `server.max_active_requests` in den Systemeinstellungen; Standard ist 512:

- Erreichen gleichzeitig aktive Anfragen diese Grenze, erhalten neue Anfragen `503 Service Unavailable`.

## Vertrauenswürdige Proxys

Setzen Sie beim Betrieb hinter Reverse Proxys oder CDNs `server.trusted_proxies` und `server.cdn_ip_header`
in den Systemeinstellungen, damit Ratenlimits die tatsächlichen Client-IP-Adressen auswerten
und nicht die Adressen der Proxys.
