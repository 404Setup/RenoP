---
title: API-Tokens und Benutzer
order: 3
category: API-Referenz
description: Feingranularer Token-Lebenszyklus, Anmeldegrenzen und Administrator-Endpunkte für Benutzer
---

# API-Tokens und Benutzer

API-Tokens sind dauerhafte Maschinenzugangsdaten eines Kontos. RenoP speichert nur einen SHA-256-Suchdigest jedes
zufälligen 256-Bit-Geheimnisses. Der Klartext wird einmal bei Erstellung oder Rotation ausgegeben und lässt sich
später nicht wiederherstellen.

Jede Anfrage muss zwei unabhängige Prüfungen bestehen:

- Das Token muss die vom Endpunkt benötigte Fähigkeit enthalten.
- Das Eigentümerkonto muss die Operation an der Zielressource weiterhin ausführen dürfen.

Änderungen an Kontorolle oder Paketteammitgliedschaft wirken deshalb ohne erneute Token-Erstellung.

## Eigene API-Tokens verwalten

Anfrage- und Antwortkörper verwenden binäres protobuf mit `application/x-protobuf`; JSON wird nicht akzeptiert.
Die folgenden JSON-Blöcke zeigen dekodierte Felder, keine Übertragungsdaten. Erstellung und Bearbeitung verwenden
`APITokenRequest`, Erstellung, Bearbeitung und Rotation liefern `APITokenResult`. Listen verwenden `APITokenList`
oder `APITokenScopes`, Zustandsänderungen `APITokenState`. Jeder Zieleintrag enthält ein `values`-Array.

Bei aktiviertem zweiten Faktor benötigt jede Token-Änderung eine frische Prüfung. Ohne Nachweis liefert die
Anfrage HTTP 428 mit `SECURITY_VERIFICATION_REQUIRED`. Senden Sie `SecurityVerificationRequest` an
`POST /api/auth/profile/security/verify` und binden Sie `method`, `path` und ursprüngliche Rohbytes in
`request_body`. Verwenden Sie einen neuen TOTP-Code oder beginnen Sie einen sekundären Passkey-Nachweis über
`POST /api/auth/profile/security/passkey/begin`. Senden Sie beim Wiederholen der ursprünglichen Anfrage die
zurückgegebene `verification_id` in `X-Renop-Security-Verification`. Der Nachweis verfällt nach einer Minute und
gilt genau einmal für dieses Konto, diese Browsersitzung, den Kontosicherheitsstand und die exakte Änderung.

Token-Verwaltungsendpunkte erfordern das HttpOnly-Browsercookie `renop_session`. API-Tokens, Passwörter,
`Authorization: Session` und Zugangsdaten in Abfrageparametern können Token-Geheimnisse nicht verwalten.

### Vergebbare Bereiche auflisten

`GET /api/auth/profile/api-tokens/scopes`

Die Antwort wird nach dem aktuellen Konto gefiltert. Administratorbereiche werden normalen Benutzern nicht angeboten.

```json
{
  "scopes": ["repository:read", "repository:publish", "package:metadata"],
  "target_kinds": {
    "repository:read": "repository",
    "repository:publish": "repository",
    "package:metadata": "package"
  },
  "target_limit": 128
}
```

### Ein Token erstellen

`POST /api/auth/profile/api-tokens`

```json
{
  "name": "CI publishing",
  "scopes": ["repository:read", "repository:publish"],
  "targets": {
    "repository:publish": {"values": ["releases"]}
  },
  "expires_at": 1798761600000
}
```

`expires_at` ist ein optionaler Unix-Millisekunden-Zeitstempel zwischen fünf Minuten und fünf Jahren nach Erstellung.
Ein null-Wert oder fehlendes Feld erstellt ein Token ohne Ablauf. Ein Konto darf höchstens 50 API-Tokens besitzen.

```json
{
  "token": {
    "id": "07cdcf2e-0828-4a29-9817-cf771cc9fb0a",
    "name": "CI publishing",
    "scopes": ["repository:publish", "repository:read"],
    "targets": {"repository:publish": {"values": ["releases"]}},
    "created_at": 1787731200000,
    "expires_at": 1798761600000
  },
  "secret": "rnp_pat_EXAMPLE_REDACTED_COPY_THE_REAL_VALUE_ONCE"
}
```

### Token-Metadaten auflisten

`GET /api/auth/profile/api-tokens`

Die Antwort enthält nicht geheime Metadaten und die Kontogrenze. Sie enthält niemals ein Token-Geheimnis.

```json
{
  "tokens": [
    {
      "id": "07cdcf2e-0828-4a29-9817-cf771cc9fb0a",
      "name": "CI publishing",
      "scopes": ["repository:publish", "repository:read"],
      "targets": {"repository:publish": {"values": ["releases"]}},
      "created_at": 1787731200000,
      "expires_at": 1798761600000,
      "disabled": false
    }
  ],
  "limit": 50
}
```

### Ein Token bearbeiten

`PUT /api/auth/profile/api-tokens/{token_id}`

Ändern Sie Anzeigename, Bereiche oder Zielbeschränkungen eines bestehenden Tokens, ohne sein Geheimnis zu ändern.

```json
{
  "name": "CI publishing updated",
  "scopes": ["repository:read", "repository:publish", "package:metadata"],
  "targets": {
    "repository:publish": {"values": ["releases"]}
  }
}
```

Der Endpunkt liefert die aktualisierten Token-Metadaten:

```json
{
  "token": {
    "id": "07cdcf2e-0828-4a29-9817-cf771cc9fb0a",
    "name": "CI publishing updated",
    "scopes": ["package:metadata", "repository:publish", "repository:read"],
    "targets": {"repository:publish": {"values": ["releases"]}},
    "created_at": 1787731200000,
    "expires_at": 1798761600000
  }
}
```

### Ein Token rotieren

`POST /api/auth/profile/api-tokens/{token_id}/rotate`

Erzeugen Sie ein neues Geheimnis unter Erhaltung von Name, Bereichen und Zielbeschränkungen. Das vorige Geheimnis
funktioniert sofort nicht mehr.

```json
{
  "token": {
    "id": "07cdcf2e-0828-4a29-9817-cf771cc9fb0a",
    "name": "CI publishing updated",
    "scopes": ["package:metadata", "repository:publish", "repository:read"],
    "targets": {"repository:publish": {"values": ["releases"]}},
    "created_at": 1787731200000,
    "expires_at": 1798761600000
  },
  "secret": "rnp_pat_NEW_REGENERATED_SECRET_VALUE_COPY_ONCE"
}
```

### Token-Zustand ändern

`PUT /api/auth/profile/api-tokens/{token_id}/state`

Deaktivieren oder reaktivieren Sie ein API-Token vorübergehend, ohne es zu widerrufen.

```json
{
  "disabled": true
}
```

Der Endpunkt bestätigt den aktualisierten Zustand:

```json
{
  "disabled": true
}
```

### Ein Token widerrufen

`DELETE /api/auth/profile/api-tokens/{token_id}`

Erfolgreicher Widerruf liefert HTTP 204 No Content und macht zwischengespeicherte Anmeldung sofort ungültig.

## Aktive Sitzungen und IP-Sperren verwalten

Prüfen Sie aktive Browsersitzungen, Basic-Anfragen und API-Token-Zugriffe. Verfolgen Sie zuletzt verwendete
IP-Adressen und sperren Sie nicht vertrauenswürdige Clients direkt.

### Aktive Sitzungen auflisten

`GET /api/auth/profile/sessions`

Liefert aktive Sitzungen nach Gerät zusammengefasst. Jede Sitzung enthält höchstens zehn zuletzt verwendete IPs.

```json
{
  "sessions": [
    {
      "public_id": "a1b2c3d4",
      "username": "alice",
      "ip": "192.168.1.100",
      "user_agent": "Mozilla/5.0 (Windows NT 10.0 Win64 x64)",
      "created_at": 1787731200000,
      "last_active": 1787734800000,
      "expires_at": 1788940800000,
      "current": true,
      "login_method": "password+totp",
      "recent_ips": ["192.168.1.100", "192.168.1.101"]
    }
  ]
}
```

### Aktive Sitzungen widerrufen

`DELETE /api/auth/profile/sessions/{session_id}`

Widerrufen Sie eine einzelne Sitzung anhand ihrer Kennung. Um alle anderen Sitzungen zu widerrufen und das aktuelle
Gerät aktiv zu halten, verwenden Sie:

`POST /api/auth/profile/sessions/revoke-others`

Beide Endpunkte liefern bei Erfolg HTTP 200 mit StatusOk.

### Gesperrte IP-Adressen verwalten

Kontobezogene IP-Sperren verhindern, dass bestimmte IP-Adressen sich an diesem Konto anmelden.

Aktuell gesperrte IP-Adressen auflisten:

`GET /api/auth/profile/ip-bans`

```json
{
  "ips": ["203.0.113.195"]
}
```

Eine neue IP-Adresse sperren:

`POST /api/auth/profile/ip-bans`

```json
{
  "ip": "203.0.113.195"
}
```

Eine IP-Adresse entsperren:

`DELETE /api/auth/profile/ip-bans/{ip}`

## Bereichsreferenz

| Bereich               | Fähigkeit                                                                              |
|:----------------------|:---------------------------------------------------------------------------------------|
| `repository:read`     | Repository-Kataloge, Metadaten, Dateien, Images und Versionen lesen                    |
| `repository:publish`  | Über Maven, npm, Cargo, Docker, Dateien oder Teilupload-Protokolle veröffentlichen     |
| `repository:delete`   | Repository-Dateien, Paketversionen, Tags oder Images löschen                           |
| `package:create`      | Neue npm-/Cargo-Pakete oder Docker-Images nach Repository-Prüfung reservieren          |
| `package:metadata`    | Paketbeschreibungen und weitere Paketmetadaten aktualisieren                           |
| `package:lifecycle`   | Pakete und Versionen archivieren, wiederherstellen, zurückziehen oder wieder freigeben |
| `team:manage`         | npm-, Cargo-, Docker- und Maven-Domainteams sowie Einladungen einsehen und verwalten   |
| `domain:read`         | Private Maven-Veröffentlichungsdomain-Konfiguration lesen                              |
| `domain:create`       | Maven-Veröffentlichungsdomains erstellen                                               |
| `domain:verify`       | Prüfung des Maven-Domaineigentums anfordern oder erzwingen                             |
| `domain:lifecycle`    | Maven-Veröffentlichungsdomains schließen oder zurückfordern                            |
| `messages:read`       | Nachrichtenzentrale des Kontos lesen, markieren und bereinigen                         |
| `account:read`        | Private Kontodaten und persönliche Audit-Historie lesen                                |
| `account:write`       | Öffentliches Kontoprofil über die API ändern                                           |
| `statistics:read`     | Für das Konto verfügbare Downloadstatistiken abfragen                                  |
| `admin:users`         | Benutzerkonten und deren Anmeldegeräte verwalten                                       |
| `admin:repositories`  | Repositorys verwalten und deren Indizes neu aufbauen                                   |
| `admin:settings`      | Systemeinstellungen und Diagnosen verwalten                                            |
| `admin:audit`         | Für Administratoren sichtbare Audit- und Statusdaten lesen oder löschen                |
| `admin:notifications` | Administratorbenachrichtigungen erstellen                                              |
| `admin:updates`       | Systemupdates prüfen, hochladen, installieren und neu starten                          |
| `admin:statistics`    | Systemweite Downloadstatistiken abfragen                                               |

`admin:*`-Bereiche können nur Administratoren erstellen. Sie erlauben Administratoraktionen nicht mehr, sobald das
Eigentümerkonto diese Rolle verliert.

## Ein Token verwenden

Verwenden Sie das Token allein als Bearer-Zugangsdaten für begrenzte API-Automatisierung:

```http
Authorization: Bearer rnp_pat_REDACTED
```

Paketprogramme müssen Basic mit einem API-Token als Passwort verwenden. Kontopasswörter werden bei Basic nicht
akzeptiert. Berechtigungen folgen strikt den auf dem Token konfigurierten Bereichen.

```http
Authorization: Basic YWxpY2U6cm5wX3BhdF9SRURBQ1RFRF9UT0tFTg==
```

npm sendet das Token als `_authToken` oder über Basic. Cargo sendet es im Authorization-Header. Docker tauscht
Zugangsdaten bei `GET /v2/token` gegen kurzzeitig gültigen Zugriff.

## Kompatible Endpunkte

Administratoroperationen für Benutzer stehen unter `GET /api/tokens` bereit. Der alte Endpunkt
`POST /api/auth/profile/token` bleibt zur Abwärtskompatibilität verfügbar. Neue Integrationen sollten die
feingranularen Profilendpunkte verwenden.
