---
title: Anmeldungs-API
order: 2
category: API-Referenz
description: Browsersitzungen, Profile, Anmeldemethoden, Wiederherstellungscodes und Sitzungswiderruf
---

# Anmeldungs-API

Browseranmeldung verwendet das HttpOnly-Cookie `renop_session`. Profil- und Sitzungslisten-APIs geben keine
Sitzungsgeheimnisse zurück; Header und URLs akzeptieren sie nicht. Private Sicherheitsendpunkte erlauben nur eine
Browsersitzung, niemals ein Passwort oder API-Token.

Die Anmeldeseite liegt unter `/account/login`. Passwort-, Passkey- und Drittanbieteranmeldung kehren zum lokalen
Pfad im optionalen Abfrageparameter `return_to` zurück; Abfrage und Fragment bleiben nicht erhalten. Externe
Adressen, Anmeldeendpunkte und Werte über 1024 Zeichen fallen auf `/` zurück. Eine abgelaufene Sitzung öffnet die
Anmeldung; verweigerte Berechtigung bei gültiger Anmeldung führt zur Startseite, ohne die Sitzung zu beenden.

[Zwei-Schritt-Verifizierung](../security/two-step-verification.md) beschreibt Authenticator-Einrichtung,
sekundäre Passkeys, offene Anmeldungen und Wiederherstellung. Ein sekundärer Passkey ist keine primäre
Anmeldemethode. Offline-Wiederherstellung entfernt den Authenticator und deaktiviert sekundäre Passkeys;
E-Mail-Passwortwiederherstellung erhält beide Einstellungen.

## Anmeldung mit Passwort oder E-Mail

- **Pfad**: `POST /api/auth/login`.
- **Authentifizierung**: Keine.
- **Körper**: protobuf `LoginRequest`; das Beispiel zeigt JSON-Feldnamen. `name` akzeptiert Benutzername oder
  private Anmelde-E-Mail.

### Anfrage

```json
{
  "name": "admin",
  "secret": "your_password"
}
```

### Sitzungsergebnis

Erfolg setzt `renop_session` mit `HttpOnly`, `SameSite=Lax` und bei erkanntem HTTPS `Secure`. Der protobuf-Körper
`SessionDetails` enthält Kontorechte und Routen, lässt `session_token` aber leer.

## Anmeldung mit Passkey und GitHub

- **Passkey beginnen**: `POST /api/auth/fido/login/begin`.
- **Passkey abschließen**: `POST /api/auth/fido/login/finish`.
- **GitHub starten**: `GET /api/auth/oauth/github/start` (`GET /api/auth/github/start`).
- **GitHub-Rückruf**: `GET /api/auth/github/callback`.
- **GitHub-Verfügbarkeit**: `GET /api/auth/github/status`.

GitHub-Anmeldung erscheint erst nach OAuth-Konfiguration durch einen Administrator. RenoP fordert Lesezugriff auf
Benutzer und Organisationen an, speichert unveränderliche Anbieter-IDs und aktuelle Identitätsschnappschüsse und
bewahrt Anbieterautorisierung für Abmeldung und Widerruf in verschlüsselten Sitzungsdaten auf. Diese Daten werden
an öffentliche Sitzungs-ID und aktuelle Anbieterkonfiguration gebunden authentifiziert. Öffentliche Profile und
Sitzungslisten geben niemals OAuth-Zugangsdaten zurück.

Noch nicht gebundene GitHub-Identitäten erfordern [Kontoregistrierung](../security/registration.md) und ein
Passwort. OAuth fordert `read:user read:org user:email`; Rückrufe erfordern das Browsercookie, das die Autorisierung
begonnen hat.

Microsoft, Google, GitLab, Cloudflare, Stack Exchange und eigene OAuth-Clients verwenden die
[Drittanbieter-Anmeldungs-API](../security/oauth-login.md). Sie unterstützen Kontobindung, erforderliche
Registrierungs-E-Mail-Verifizierung, optionalen Profilimport und dieselbe Zweitfaktorrichtlinie.

## Aktuelles Konto und öffentliche Profile

- **Aktuelle Sitzung**: `GET /api/auth/me`.
- **Privates Profil**: `GET /api/auth/profile`.
- **Benutzername oder Spitzname ändern**: `PUT /api/auth/profile`.
- **Passwort ändern**: `PUT /api/auth/profile/password`.
- **Abmelden**: `POST /api/auth/logout`.
- **Öffentliches Profil**: `GET /api/users/:username/profile`.
- **Paketmitgliedschaften**: `GET /api/users/:username/memberships?format=cargo|docker|maven|npm`.

Bei aktiviertem zweiten Faktor erfordert eine Passwortänderung einen frischen konfigurierten TOTP-Code oder
sekundären Passkey-Nachweis. Bei aktivierter E-Mail ist auch ein Code an die aktuelle primäre Adresse möglich.
`PUT /api/auth/profile/password` nimmt binären `UpdatePasswordRequest` mit `factor` (`totp`, `passkey`, `email`)
und Nachweis entgegen: `totp_code`, `challenge_id` mit `passkey_credential` oder `email_code`. Beginnen Sie einen
Passkey-Nachweis mit `POST /api/auth/profile/password/passkey/begin`. Er ist an aktuelle Browsersitzung und
Zugangsdatenzustand gebunden, einmalig verbraucht und widerruft nach Erfolg andere Sitzungen.

Sichtbare Profilrouten verwenden Benutzernamen. Unveränderliche Benutzer-IDs bleiben intern.
`HIDDEN`-Repository-Mitgliedschaften werden ausgelassen; private Mitgliedschaften sehen nur berechtigte Betrachter.

## Kontosicherheit

Kontosicherheitsrouten erfordern die aktuelle Browsersitzung und liefern `Cache-Control: no-store`.

### E-Mail- und Passwort-Anmelderichtlinie

- **Zustand lesen**: `GET /api/auth/profile/security`.
- **E-Mail setzen**: `PUT /api/auth/profile/email`; siehe
  [Sicherheits-E-Mail-Verifizierung](../security/email-verification.md) für eingereihte Bestätigung und GitHub-Prüfung.
- **Passwortanmeldung aktivieren oder deaktivieren**: `PUT /api/auth/profile/password-login`.
- Deaktivierung ist nur erlaubt, wenn ein primärer Passkey oder Drittanbieterkonto gebunden bleibt. Aktivierung
  erfordert ein konfiguriertes Passwort.

### Passwortwiederherstellung per E-Mail

Die eigenständige Seite `/account/forgot-password` prüft die private Kontoadresse. Ist E-Mail deaktiviert, liefern
Seite und Anforderungs-/Bestätigungs-APIs `404`; Anmeldung und Wiederherstellung verbergen entsprechende Links.
Offline-Wiederherstellung unter `/account/recovery` bleibt verfügbar.

- **Verfügbarkeit**: `GET /api/auth/password-reset/status` liefert `{"enabled":true}` oder `{"enabled":false}`.
- **Code senden**: `POST /api/auth/password-reset/request` akzeptiert `{"email":"admin@example.com"}`. Nach
  dauerhafter Einreihung, vor Versand, liefert es `202` mit `{id,status,ticket}`.
- **Zustellung**: `GET /api/auth/mail/:id` akzeptiert das private Ticket in `X-Renop-Mail-Ticket`. Die Seite fragt
  alle drei Sekunden höchstens zehn Minuten ab, beendet dies beim Verlassen und zeigt fehlgeschlagene oder unklare
  Zustellung. Anbieterannahme beweist keine Empfängerzustellung. Tickets gehören weder in URLs noch Browserspeicher.
- **Zurücksetzen**: `POST /api/auth/password-reset/confirm` akzeptiert das folgende JSON. Beide POST-Körper
  erfordern `Content-Type: application/json` und höchstens 4096 Byte; Passwörter benötigen 6–72 UTF-8-Byte.

```json
{"email":"admin@example.com","code":"01234567","new_password":"new_secure_password"}
```

Der achtstellige Code verfällt nach zehn Minuten und erlaubt fünf Fehlversuche. Jede Adresse hat zusätzlich zum
IP-Versandlimit eine 60-Sekunden-Ausgabeabkühlzeit. Erfolgreiche Einreihung eines Ersatzes entwertet den alten Code;
fehlgeschlagene Einreihung erhält ihn. Warteschlangeneintrag, Codespeicherung und Ratenabrechnung werden gemeinsam
bestätigt. Höchstens 2048 E-Mail-Nachweise bleiben gespeichert; abgelaufene werden vor Einfügen und periodisch entfernt.

Jede gemäß Empfängerrichtlinie gültige Adresse erhält dieselbe Eigentumsprüfungs-E-Mail, auch ohne Registrierung.
Statusabfragen verraten deshalb keine Kontexistenz. Zurücksetzen verlangt, dass bei Ausgabe erfasste Kontoidentität,
E-Mail, Passwort und Sicherheitsrevision noch gültig sind. Eine spätere Registrierung kann keinen zuvor ausgegebenen
Code verwenden; Stilllegung entwertet vorhandene Codes.

Erfolg verbraucht den Code, setzt das Passwort zurück, aktiviert Passwortlogin und widerruft Browsersitzungen atomar.
Er liefert `{status:"success",username}`, löscht das Browsercookie und führt zur Anmeldung zurück. Andere
Zugangsdaten bleiben gebunden, Sperren wirksam. `ACCOUNT_EMAIL_CODE_INVALID` umfasst ungültige, abgelaufene,
ausgeschöpfte, verbrauchte oder veraltete Nachweise. Ratenlimits liefern `429`, Warteschlangen- oder Dienstfehler
`503`. Alle Antworten verwenden `Cache-Control: no-store`.

### Wiederherstellungscodes

Die eigenständige Seite `/account/recovery` ist über **Konto wiederherstellen** auf der Anmeldeseite erreichbar und
funktioniert ohne E-Mail. Danach löscht der Browser die alte Sitzung, kehrt mit eingetragenem Benutzernamen zur
Anmeldung zurück und erhält ein gültiges lokales `return_to`. Codes und Passwörter werden beim Verlassen gelöscht
und niemals im Browserverlauf gespeichert.

- **Erzeugen**: `POST /api/auth/profile/recovery-codes`.
- **Passwort zurücksetzen**: `POST /api/auth/recovery/password`.
- Erzeugung gibt zwölf Einmalcodes genau einmal aus. RenoP speichert Argon2id-Prüfwerte statt Klartext.
  Wiederherstellung
  verlangt vier unterschiedliche ungenutzte Codes, verbraucht sie atomar, widerruft Sitzungen und aktiviert
  Passwortlogin.

```json
{
  "identifier": "admin@example.com",
  "codes": ["CODE-ONE", "CODE-TWO", "CODE-THREE", "CODE-FOUR"],
  "new_password": "new_secure_password"
}
```

Offline-Code-Wiederherstellung akzeptiert die aktuelle primäre E-Mail oder eine innerhalb von 14 Tagen ersetzte
frühere Primäradresse mit vier ungenutzten Codes. Eine frühere Adresse wird dabei wieder primär; die ersetzte wird
entfernt und das Wiederherstellungsfenster gelöscht. Benutzernamen und gewöhnliche Aliasse identifizieren keine
Wiederherstellungsanfrage. Regulärer Primäradresswechsel sperrt Austausch von Wiederherstellungscodes,
Passkey-Hinzufügen/-Entfernen und Zweitfaktoränderungen für 14 Tage (`ACCOUNT_SECURITY_HOLD`). Bestehende Faktoren
funktionieren weiter; ein erster Wiederherstellungscodesatz darf erstellt werden. Frühere Primäradressen können
währenddessen nicht entfernt werden. Die private Sicherheitsantwort enthält `security_hold_until` und
`previous_primary_emails` mit `email` und `expires_at`.

## Anmeldemethoden verwalten

- **Passkeys auflisten**: `GET /api/auth/profile/fido`.
- **Passkey registrieren**: `POST /api/auth/profile/fido/register/begin`, dann
  `POST /api/auth/profile/fido/register/finish`.
- **Passkey löschen**: `DELETE /api/auth/profile/fido/:device_id`.
- **Gebundene GitHub-Identität lesen**: `GET /api/auth/profile/github`.
- **GitHub trennen**: `DELETE /api/auth/profile/oauth/github` (`DELETE /api/auth/profile/github`).

Die letzte funktionierende Anmeldemethode darf weder entfernt noch deaktiviert werden.

## Browsersitzungen

- **Auflisten**: `GET /api/auth/profile/sessions`.
- **Eine widerrufen**: `DELETE /api/auth/profile/sessions/:session_id`.
- **Alle anderen widerrufen**: `POST /api/auth/profile/sessions/revoke-others`.

Listen zeigen öffentliche ID, Anmeldemethode, Zeitstempel, IP und User-Agent, niemals das Cookie-Geheimnis.

## Dauerhafte Kontoschließung

`GET /api/auth/profile/retirement` liefert den Schließungsplan des aktuellen Kontos. Diese Route und
`DELETE /api/auth/profile/retirement` erfordern eine Browsersitzung. GET und blockierte DELETE-Antworten verwenden
protobuf `AccountRetirementPlan`; DELETE nimmt `AccountRetirementRequest` mit höchstens 1 KiB entgegen.
Dekodierte Felder:

```json
{"confirmation":"alice"}
```

Die Bestätigung muss zum aktuellen Benutzernamen passen. Erfolgreiche Schließung liefert `204 No Content`, falsche
Bestätigung `400` mit `ACCOUNT_RETIREMENT_CONFIRMATION`. Offene Anforderungen liefern `409` mit
`ACCOUNT_RETIREMENT_BLOCKED` und dem aktuellen Plan. Er enthält `eligible`, `protected_role`,
`super_team_owner_count`, `maven_domain_owner_count`, `package_owner_count` und `pending_review_count`.

Systemadministratoren und Repository-Moderatoren dürfen ihre Konten nicht schließen. Das Konto darf keine globale
T4-Teamrolle, aktive Maven-Domain, nicht abgekündigtes L4-Paket oder offenen Prüfantrag besitzen. Übertragen Sie
Eigentum, schließen Sie Veröffentlichungsdomains oder kündigen Sie Pakete dauerhaft ab, bevor Sie erneut versuchen.

Schließung sperrt Konto und Benutzername dauerhaft, entfernt alle Teammitgliedschaften, gibt alle
Drittanbieterbindungen frei und entfernt Passkeys, Sitzungen, API-Tokens, Profilfoto, Wiederherstellungscodes und
Nachrichten. Anmeldung liefert `ACCOUNT_DELETED`. Die private E-Mail bleibt 14 Tage reserviert, Aktivitäten 30 Tage.
Begrenzte periodische Bereinigung gibt abgelaufene Reservierungen frei. Veröffentlichte Pakete bleiben herunterladbar.

Eine freigegebene Drittanbieteridentität kann sofort an ein anderes aktives Konto gebunden werden. Das gibt weder
den stillgelegten Benutzernamen frei noch verkürzt es die E-Mail-Reservierung oder stellt Ressourcenrechte wieder her.

Systemadministratoren lesen Fristen mit `GET /api/tokens/:name/retention`, geben E-Mail vorzeitig mit
`DELETE /api/tokens/:name/retention/email` frei und löschen Aktivitäten vorzeitig mit
`DELETE /api/tokens/:name/retention/audit`. Frist- und Abschlussfelder verwenden Unix-Millisekunden:
`deleted_at`, `email_release_at`, `email_released_at`, `audit_purge_at` und `audit_purged_at`.
Administrator-`DELETE /api/tokens/:name` folgt denselben dauerhaften Schließungsanforderungen.

[Rechtsdokumente und Cookie-Auswahl](../configuration/legal.md)

[Sicherheitsprüfung](../security/captcha.md)

## Öffentliche Profillinks

`PUT /api/auth/profile/links` akzeptiert binäres protobuf `UserProfileLinks` mit höchstens 10 KiB und liefert
dasselbe Schema. Das dekodierte JSON-Beispiel zeigt Website-, Discord- und eigene Links sowie `visibility.github`
und `visibility.gitlab`. Beide Schalter sind standardmäßig falsch. GitHub-URLs und `providers` sind nur lesbar:
Links stammen aus aktuellen Bindungen; GitLab-Bindungen müssen zur konfigurierten Dienstidentität passen.
Sichtbarkeitswünsche sieht nur der Eigentümer. GitHub-URLs globaler Teams bleiben bearbeitbar.

```json
{"website":"https://example.com","visibility":{"github":true,"gitlab":false}}
```

## Anbieterabmeldung und Widerruf

`POST /api/auth/logout` entfernt die lokale Browsersitzung vor Kontakt zum Anbieter. Ohne Anbieterautorisierung
liefert es `204`, sonst binäres protobuf `LogoutResponse` mit `local_revoked`, `provider` und `provider_status`
(`revoked`, `failed`, `unavailable`, `unsupported`). Anbieterfehler stellen die lokale Sitzung nicht wieder her.
`POST /api/auth/oauth/:provider/revoke` führt nach Prüfung der zum Anbieter gehörenden Cookie-Sitzung dieselbe
Operation aus. API-Tokens können die Route nicht aufrufen.

`POST /api/auth/oauth/:provider/backchannel-logout` akzeptiert das Standardformularfeld `logout_token`. Das
signierte OIDC-JWT benötigt konfigurierten Aussteller und Empfänger, `iat`, `exp`, `jti` und das Backchannel-Logout-
Ereignis. Es muss `sub`, `sid` oder beides identifizieren und darf kein `nonce` enthalten. Ereignisse älter als
zehn Minuten werden abgelehnt.

`POST /api/auth/oauth/:provider/revoked` akzeptiert binäres protobuf `ProviderRevocationRequest`. Konfigurieren
Sie ein nur schreibbares `revocation_secret` von mindestens 32 Byte und senden Sie
`X-Renop-Signature-256: sha256=<hex HMAC-SHA256 of the exact request bytes>`. Die Nachricht enthält `event_id`,
`subject`, `session_id`, Unix-Millisekunden-`issued_at` und bei OIDC den geprüften `issuer`. Reine OAuth-Clients
lassen `issuer` leer. Andere Webhook-Formate benötigen einen vertrauenswürdigen Adapter; native Körper werden
hier nicht akzeptiert.

Rückrufe liefern `200` bei gültigen und wiederholten Ereignissen, `400` bei ungültigen oder veralteten Angaben,
`401` bei falschem HMAC und `429`/`503` bei fehlender Zulassung oder Persistenz. Sie widerrufen nur ältere passende
Sitzungen innerhalb der konfigurierten Identitätsgrenze. Identitätsbindungen und API-Tokens bleiben erhalten.
Wiederholung oder verzögerter MFA-Nachweis können widerrufene Sitzungen nicht neu erstellen.

## Kontosperren

Administratoren können Konten direkt auf deren öffentlicher Benutzerseite sperren oder freigeben.
`GET /api/tokens/:name/ban` liest aktuellen Schutz und Zustand. `PUT /api/tokens/:name/ban` akzeptiert JSON mit
`reason_code`, eigenem `reason`, optionalem Unix-Millisekunden-`expires_at` und `ban_ip`.
`DELETE /api/tokens/:name/ban` stellt Zugriff wieder her. Administratoren und Moderatoren müssen zuvor geschützte
Rollen verlieren. Vorgegebene Gründe verwenden folgende Codes und werden in der Oberfläche übersetzt.
Leeres `reason_code` verwendet eigenen Text, der nie übersetzt wird.

`harassment_abuse`, `spam_misleading`, `automation`, `alternate_accounts`, `security_rules`, `harmful_content`,
`terms_violation`, `impersonation`, `copyright`.
