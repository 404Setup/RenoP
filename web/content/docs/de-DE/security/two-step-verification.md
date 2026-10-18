---
title: Zweistufige Verifizierung
order: 4
category: Sicherheit
description: Passkey als zweiter Faktor, Authenticator-Einrichtung, Wiederherstellung und private Prüf-APIs
---

# Zweistufige Verifizierung

## Verhalten bei der Anmeldung

Konfigurieren Sie die zweistufige Verifizierung in der Kontosicherheitsansicht. Nach erfolgreicher Passwort- oder
Drittanbieteranmeldung verlangt RenoP einen konfigurierten zweiten Faktor, bevor eine Browsersitzung ausgestellt wird.
Sind Authenticator und sekundärer Passkey aktiviert, kann jeder der beiden den Schritt abschließen.
Ein dem zweiten Faktor zugewiesener Passkey kann sich nicht allein anmelden. Auch auf einen primären Passkey
kann noch die Anforderung eines Authenticator-Codes folgen.

Passwort- und primäre Passkey-Anmeldung liefern `409` mit `X-Renop-Error-Code: MFA_REQUIRED`, wenn ein zweiter
Faktor nötig ist. GitHub und andere konfigurierte OAuth-Anbieter kehren zu `/account/login?mfa=1` mit dem lokalen
Ziel `return_to` zurück. Das private HttpOnly-Cookie `renop_mfa` berechtigt nur zur ausstehenden Verifizierung,
nicht als Browsersitzung. Challenges laufen nach zwei Minuten ab, sind einmalig und werden beim Neustart verworfen.
Der Prozess hält höchstens 4096 Challenges und acht pro Konto vor.

Passkey-Anmeldung, Zweitfaktorprüfung und Registrierung zeigen auf der auslösenden Schaltfläche einen Countdown.
Jede native Aufforderung dauert höchstens 60 Sekunden oder die kürzere vom Server verlangte Zeit.
Ein Timeout bricht die Aufforderung und den Anmeldeversuch einschließlich ausstehender Zweitfaktor-Challenge ab;
spät eintreffende Zugangsdaten werden verworfen. Starten Sie zum Wiederholen eine neue Anmeldung.
Wegnavigation bricht offene Aufforderungen ebenfalls ab. Abbruch, fehlende oder abgelehnte Zugangsdaten,
nicht unterstützte oder unsichere Umgebungen, doppelte Registrierungen und unerfüllte Verifizierungsvorgaben
zeigen übersetzte Meldungen, ohne Browserausnahmen offenzulegen.

## Authenticator einrichten

Wählen Sie **Einrichten** neben **Authenticator-App**. Scannen Sie den QR-Code oder tragen Sie den angezeigten
Schlüssel mit zeitbasierten Codes, SHA-1, sechs Ziffern und einem 30-Sekunden-Intervall manuell ein.
RenoP erzeugt das QR-Bild selbst; Einrichtungsmaterial wird keinem externen QR-Dienst übermittelt.
Bestätigen Sie innerhalb von zwei Minuten mit einem App-Code. Eine unbestätigte Einrichtung ändert keine Anmelderegeln.

Codes folgen [RFC 6238](https://www.rfc-editor.org/info/rfc6238/) und erlauben einen Zeitschritt vor oder nach
der Serverzeit. Halten Sie Server- und Geräteuhren synchron. Ein erfolgreich benutzter Zähler ist nicht erneut
verwendbar, auch nicht der Einrichtungscode; warten Sie gegebenenfalls auf den nächsten Code.
Fünf abgewiesene Codes innerhalb eines fünfminütigen Kontofensters blockieren weitere Versuche bis zu dessen Ende.
Neue Anmelde-Challenges setzen dieses Limit nicht zurück.

## Passkey als zweiter Faktor

Registrieren Sie vor Aktivierung von **Passkey als zweiter Faktor** einen Passkey im Konto.
Passwortanmeldung oder ein verknüpftes Drittanbieterkonto muss als primäre Methode verfügbar bleiben.
RenoP verhindert das Deaktivieren dieser letzten primären Methode oder das Löschen des letzten sekundären Passkeys,
solange die Option aktiv ist. Deaktivieren Sie sie, bevor Sie den letzten Passkey entfernen.
Sekundäre Assertions verlangen WebAuthn-Benutzerverifizierung.

## Verifizierungs-API

Die folgenden JSON-Anfragekörper für Anmeldung und Authenticator-Einrichtung verlangen
`Content-Type: application/json` und sind auf 4096 Bytes begrenzt. Änderungen an Sicherheitseinstellungen
benötigen das aktuelle Browser-Cookie. Ohne MFA muss die Anmeldung innerhalb der letzten zwei Minuten erfolgt sein;
ältere Sitzungen erhalten `MFA_REAUTH_REQUIRED`. Mit MFA ist für jede Änderung ein frischer zweiter Faktor nötig.
Erfolgreiche Einstellungsänderungen widerrufen andere Browsersitzungen. Die Antwort enthält `totp_enabled`
und `passkey_second_factor`, niemals den Authenticator-Schlüssel.

Änderungen an API-Tokens und das Entfernen von Authenticators, Passkeys, Anbieterkonten oder Signaturschlüsseln
verlangen bei aktivierter MFA einen einmaligen Nachweis. Senden Sie binäres `SecurityVerificationRequest` an
`POST /api/auth/profile/security/verify`, gebunden an Methode, Pfad und genaue Anfragebytes.
Beginnen Sie eine sekundäre Passkey-Assertion mit `POST /api/auth/profile/security/passkey/begin`
oder verwenden Sie einen aktuellen, unbenutzten TOTP-Code. Wiederholen Sie die Mutation mit der erhaltenen
`verification_id` in `X-Renop-Security-Verification`. Der Nachweis ist an Browsersitzung und Sicherheitssnapshot
gebunden, läuft nach einer Minute ab und ist nicht wiederverwendbar. Fehlt er, folgt HTTP 428 mit
`SECURITY_VERIFICATION_REQUIRED`.

| Methode | Pfad                                 | JSON-Anfragekörper oder Ergebnis                                                  |
|---------|--------------------------------------|-----------------------------------------------------------------------------------|
| GET     | `/api/auth/mfa`                      | `{totp,passkey,expires_at}`                                                       |
| DELETE  | `/api/auth/mfa`                      | `204`                                                                             |
| POST    | `/api/auth/mfa/totp`                 | `{"code":"012345"}`                                                               |
| POST    | `/api/auth/mfa/passkey/begin`        | `{}` → `{options}`                                                                |
| POST    | `/api/auth/mfa/passkey/finish`       | `{credential}` → Sitzung                                                          |
| POST    | `/api/auth/profile/mfa/totp/begin`   | `{}` → `{id,secret,uri,qr,expires_at}`                                            |
| POST    | `/api/auth/profile/mfa/totp/confirm` | `{"id":"setup-id","code":"012345"}` → Sicherheitsdaten                            |
| PUT     | `/api/auth/profile/mfa`              | `{"passkey_second_factor":true}` oder `{"totp_enabled":false}` → Sicherheitsdaten |

```json
{"totp_enabled":true,"passkey_second_factor":true}
```

Codes, QR-Bilder, Einrichtungsschlüssel und Challenge-Cookies dürfen nicht in URLs, Protokollen oder Browserspeicher
stehen. Prüfungsfehler verwenden `MFA_INVALID`, Dienstfehler `MFA_UNAVAILABLE`; ein alleiniger sekundärer Passkey
liefert `MFA_PRIMARY_REQUIRED`. Eine erfolgreiche Verifizierung liefert binäres Protobuf `SessionDetails`
(`application/x-protobuf`) und setzt das normale HttpOnly-Browsersitzungs-Cookie.
JSON-Anfragekörper ändern das Format der erfolgreichen Sitzungsantwort nicht.

## Wiederherstellung und Betrieb

Vier unbenutzte Offline-Wiederherstellungscodes setzen das Passwort zurück, entfernen den Authenticator,
deaktivieren Passkey als zweiten Faktor und widerrufen alle Browsersitzungen in einer Transaktion.
Registrierte Passkeys bleiben verknüpft und stehen zur primären Anmeldung bereit. Passwortwiederherstellung
per E-Mail erhält die Einstellungen des zweiten Faktors. Bewahren Sie Offlinecodes sicher auf und konfigurieren
Sie die zweistufige Verifizierung nach einer Kontowiederherstellung neu.

Konten mit einem zweiten Faktor müssen für Paketclients und Automatisierung API-Tokens verwenden;
Kontopasswörter werden auf den Protokollauthentifizierungspfaden abgewiesen. Vorhandene eingeschränkte Tokens
und migrierte Uploadtokens folgen weiterhin ihren Berechtigungen. Das Deaktivieren der zweistufigen Verifizierung
stellt Protokollzugriff per Passwort wieder her, sofern Passwortanmeldung aktiviert ist.

RenoP erzeugt beim Start den privaten Konfigurationsschlüssel `mfa_encryption_key` auf oberster Ebene.
Authenticator-Schlüssel werden mit AES-GCM verschlüsselt und an unveränderliche Konto-IDs gebunden;
der Schlüssel wird aus Einstellungsantworten ausgeschlossen. Sichern Sie Konfiguration und Datenbank gemeinsam
und erhalten Sie diesen Schlüssel beim Umzug der Instanz. Sein Verlust verhindert Authenticator-Prüfungen;
verwenden Sie Offline-Wiederherstellungscodes, um erneut Zugriff zu erhalten.

Bei aktiviertem zweiten Faktor verlangt eine Passwortänderung einen frischen konfigurierten TOTP-Code oder
eine sekundäre Passkey-Assertion. Bei aktiviertem E-Mail-Versand ist auch ein Code an die primäre E-Mail verfügbar.
`PUT /api/auth/profile/password` nimmt binäres `UpdatePasswordRequest` mit `factor` (`totp`, `passkey`, `email`)
und Nachweis (`totp_code`, `challenge_id` samt `passkey_credential` oder `email_code`) an.
Beginnen Sie einen Passkey-Nachweis mit `POST /api/auth/profile/password/passkey/begin`.
Er ist an die aktuelle Browsersitzung und den Zustand der Zugangsdaten gebunden, wird einmal verbraucht,
und nach Erfolg werden andere Sitzungen widerrufen.
