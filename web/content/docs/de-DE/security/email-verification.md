---
title: Sicherheits-E-Mail-Verifizierung
order: 5
category: Sicherheit
description: Eine private Konto-E-Mail mit zugestelltem Code oder GitHub verifizieren
---

# Sicherheits-E-Mail-Verifizierung

## Eine Adresse ändern

Bearbeiten Sie die private E-Mail unter **Kontosicherheit**. Bei aktiviertem Versand stellt Speichern eine
Prüfungsnachricht für die neue Adresse in die Warteschlange. Geben Sie deren achtstelligen Code ein, um die Änderung
anzuwenden. Die aktuelle Adresse bleibt bis zur erfolgreichen Prüfung gültig. Ohne Versand wird die Adresse
direkt übernommen.

Konfigurierte E-Mail-Sperr- oder Positivlisten gelten für beide Verfahren, auch ohne Versand. Regeln vergleichen
ein vollständiges Postfach, einen exakten @domain-Anbieter oder ein .suffix einschließlich Unterdomains.
Sperrlisten dürfen zusätzlich die eingebaute Liste temporärer Anbieter verwenden; Positivlisten ignorieren sie.
Unicode- und Punycode-Schreibweisen derselben internationalisierten Domain treffen dieselbe Regel. Bereits
zugeordnete oder durch stillgelegte Konten reservierte Adressen können nicht beansprucht werden.

## Anmeldealiase

Primäre und sekundäre E-Mail-Adressen teilen einen Kontoeigentumsdatensatz. Anbieterbindung scheitert, wenn
Identität oder eine zurückgegebene Kontaktadresse einem anderen Konto gehört, auch bei Reservierung nach
Stilllegung. Bindung, Adressreservierungen und Sicherheitsänderungen werden gemeinsam bestätigt; Fehler erhalten
den bestehenden Kontozustand. E-Mails führen niemals Konten zusammen.

**Weitere Anmelde-E-Mails** listet private sekundäre Adressen für Passwort- oder Passkey-Anmeldung mit der
bestehenden Zweitfaktorrichtlinie. Sie können weder Passwort zurücksetzen noch Konto wiederherstellen.
Benachrichtigungen und E-Mail-Passwortwiederherstellung verwenden nur die aktuelle Primäradresse. Je Konto sind
höchstens 128 Adressen einschließlich Primäradresse erlaubt.

Offline-Code-Wiederherstellung akzeptiert die aktuelle primäre E-Mail oder eine innerhalb von 14 Tagen ersetzte
frühere Primäradresse mit vier ungenutzten Codes. Eine frühere Adresse wird dabei wieder primär, die ersetzte wird
entfernt und das Wiederherstellungsfenster gelöscht. Benutzername und gewöhnliche Aliasse identifizieren keine
Wiederherstellungsanfragen. Regulärer Primäradresswechsel sperrt Codeaustausch, Passkey-Hinzufügen/-Entfernen und
Zweitfaktoränderungen für 14 Tage (`ACCOUNT_SECURITY_HOLD`). Bestehende Faktoren funktionieren weiter; ein erster
Codesatz darf erzeugt werden. Frühere Primäradressen sind währenddessen nicht entfernbar. Die private Antwort
enthält `security_hold_until` und `previous_primary_emails` mit `email` und `expires_at`.

Ein Anbieter muss eine zurückgegebene Adresse verifizieren, oder sie muss bereits dem angemeldeten Konto gehören.
Andernfalls verifizieren Sie sie beim Anbieter oder verwenden vor der Bindung **Verifizierte E-Mail hinzufügen**.
Dafür benötigt RenoP E-Mail-Versand und den bestehenden Codedialog. Anbieterregistrierung mit ungeprüfter E-Mail
muss diese Anbieteradresse bestätigen; eine andere Adresse genügt nicht. GitHub-No-Reply-Adressen sind ausgeschlossen.

Trennen eines Anbieters erhält dessen Aliasse. Entfernen eines Alias gibt die Adresse frei; spätere
Anbieterautorisierung kann sie erneut hinzufügen. Die Primäradresse ist nicht als Alias entfernbar. Sperren
bewahren alle Adressen, Stilllegung reserviert alle 14 Tage lang, auch ohne Primäradresse. Vorzeitige Freigabe
durch Administratoren betrifft den gesamten erhaltenen Adresssatz.

| Methode | Pfad                            | Anfrage oder Antwort                                                  |
|---------|---------------------------------|-----------------------------------------------------------------------|
| GET     | `/api/auth/profile/security`    | Ergänzt `email_aliases` neben `email`                                 |
| PUT     | `/api/auth/profile/email`       | `{"email":"alias@example.com","alias":true}`; `202` mit Prüfungsbeleg |
| DELETE  | `/api/auth/profile/email/alias` | `{"email":"alias@example.com"}`; aktualisierte Kontosicherheit        |

Aliasbestätigung nutzt den bestehenden Endpunkt. Ihr Zweck wird mit dem Prüfwert gespeichert und kann nicht durch
die Bestätigungsanfrage verändert werden. Entfernen verlangt Browseranmeldung innerhalb der letzten fünf Minuten.
Fehler liefern `409` mit `ACCOUNT_EMAIL_PROOF_REQUIRED`, `ACCOUNT_EMAIL_LIMIT` oder `ACCOUNT_EMAIL_PRIMARY`;
eine ältere Sitzung erhält `MFA_REAUTH_REQUIRED`.

Upgrades ergänzen vorhandenes Primäradresseigentum. Bereits gebundene Anbieter ergänzen Aliasse bei der nächsten
Autorisierung, weil ältere Installationen diese nicht gespeichert haben. Sitzungspersistenz prüft Sperren und
Kontoablauf innerhalb der Kontotransaktion erneut, bevor eine Browsersitzung ausgegeben wird.

## Verifizierungs-API

Diese Operationen benötigen das aktuelle Browsercookie. JSON-Körper erfordern `Content-Type: application/json`
und sind auf 4096 Byte begrenzt.

| Methode | Pfad                              | Anfrage oder Antwort                                                                                      |
|---------|-----------------------------------|-----------------------------------------------------------------------------------------------------------|
| GET     | `/api/auth/profile/security`      | Enthält `email` und `email_verification_required`                                                         |
| PUT     | `/api/auth/profile/email`         | `{"email":"new@example.com"}`; eingereiht `202` mit `{id,status,ticket}`, sonst `200` mit Kontosicherheit |
| POST    | `/api/auth/profile/email/confirm` | E-Mail und Code; `200` mit aktualisierter Kontosicherheit                                                 |
| GET     | `/api/auth/mail/:id`              | Zustellstatus; anforderndes Konto oder `X-Renop-Mail-Ticket` berechtigt den Zugriff                       |

```json
{"email":"new@example.com","code":"01234567"}
```

Codes verfallen nach zehn Minuten, erlauben fünf Fehlversuche und gehören zur anfordernden Browsersitzung.
Ein neuer Code ist nach 60 Sekunden unter dem konfigurierten IP-Versandlimit möglich. Erfolgreich eingereihter
Ersatz entwertet den vorherigen Code; misslungene Einreihung erhält ihn. Codespeicherung, Einreihung und
IP-Ratenabrechnung werden gemeinsam bestätigt.

Falscher, abgelaufener, verbrauchter oder veralteter Code liefert `400` mit `ACCOUNT_EMAIL_CODE_INVALID`;
der Browser bleibt angemeldet. Belegte Adresse liefert `409` mit `ACCOUNT_EMAIL_CONFLICT`. Verstoß gegen
Empfängerrichtlinie liefert `400` mit `mail_recipient_blocked`. Eine widerrufene Sitzung kann nicht bestätigen.
Änderungen an Zugangsdaten oder Sicherheit entwerten offene Nachweise.

## Verifizierung mit GitHub

Bei konfigurierter GitHub-Anmeldung führt **Verifizierte GitHub-E-Mail verwenden** eine frische Autorisierung über
`GET /api/auth/github/start?intent=email` aus. Der Ablauf fordert `user:email` und liest die
[E-Mail-Liste des angemeldeten GitHub-Benutzers](https://docs.github.com/en/rest/users/emails#list-email-addresses-for-the-authenticated-user).

RenoP wählt eine verifizierte primäre Kontaktadresse oder, falls keine vorhanden ist, die erste verifizierte
Kontaktadresse. No-Reply-Adressen sind ausgeschlossen. Die Adresse wird gegen die lokale Empfängerrichtlinie
geprüft und gespeichert. Das funktioniert ohne konfigurierten E-Mail-Sender und erstellt oder ersetzt keine
GitHub-Anmeldebindung.

Der Rückruf ist einmalig, verfällt nach zehn Minuten und muss mit unveränderten Zugangsdaten zu anforderndem
Konto und Browsersitzung zurückkehren. Anbieterzugriffstokens dienen nur dieser Abfrage und werden nicht erhalten.

## Betrieb

RenoP behält höchstens 2048 offene Adressänderungen. Abgelaufene Datensätze werden vor Einfügen und durch
E-Mail-Bereinigung entfernt. Prüfcodes sind keyed Hashes; Warteschlangeninhalte werden mit dem privaten
E-Mail-Verschlüsselungsschlüssel verschlüsselt. Codes und Zustelltickets gehören weder in URLs, Protokolle
noch Browserspeicher.

Erfolgreiche Änderungen schreiben einen Profilaktivitätseintrag. Der serielle Mailarbeiter versendet
`email_changed` gemäß konfigurierten Routen und Versandgrenzen. Annahme in die Warteschlange ist nicht Zustellung;
der Prüfdialog zeigt Zustellfortschritt und Anbieterfehler.

Andere Anbieter können im Profileditor [Verifizierte E-Mail verwenden](./oauth-login.md) anbieten. Das fordert
frische Autorisierung, erhält die Anmeldebindung und wendet Empfängerrichtlinien an. Ohne ausdrückliche Aussage
über eine verifizierte Adresse ist stattdessen RenoPs E-Mail-Prüfung erforderlich.

## Kontosprache

Anmeldung stellt auf jedem Gerät die gespeicherte Kontosprache wieder her. Ohne Einstellung übernimmt das Konto
die aktuelle Oberflächensprache; spätere Sprachwechsel werden automatisch gespeichert. Registrierung speichert
die Seitensprache mit dem neuen Konto. Schreibfehler erhalten eine offene lokale Auswahl, die nach Wiederverbindung,
Seitenrückkehr oder Neuladen erneut versucht wird. Eine Auswahl des vorigen Kontos wird nie auf ein anderes angewandt.

Die Einstellung ist privat, übersteht Umbenennung und Neustart und wird bei Stilllegung entfernt. Änderung
beeinflusst weder Zugangsdaten noch aktive Zweitfaktorprüfwerte. Hintergrundnachrichten und Passwortreset-E-Mails
verwenden die Empfängereinstellung, auch wenn ein Alias das Konto identifiziert. Ohne Einstellung gilt
`Accept-Language` der anfordernden Seite, danach `en-US`. Eingereihte Nachrichten behalten die bei Einreihung
gewählte Sprache.

Unterstützte Kennungen sind `en-US`, `zh-Hans`, `zh-Hant`, `ko-KR`, `ja-JP`, `de-DE`, `fr-FR`, `ru-RU`,
`es-ES` und `pt-PT`.

| Methode | Pfad                       | Anfrage oder Antwort                                                                                                |
|---------|----------------------------|---------------------------------------------------------------------------------------------------------------------|
| GET     | `/api/auth/profile/locale` | `{"user_id":"00000000-0000-4000-8000-000000000001","locale":"fr-FR"}`; leer bedeutet keine gespeicherte Einstellung |
| PUT     | `/api/auth/profile/locale` | `{"user_id":"00000000-0000-4000-8000-000000000001","locale":"fr-FR"}`; liefert gespeicherte kanonische Kennung      |

Beide Operationen benötigen das aktuelle Browsercookie und liefern `Cache-Control: no-store`. API-Tokens können
diese Einstellung weder lesen noch ändern. Nicht unterstützte Werte liefern `400` mit `ACCOUNT_LOCALE_INVALID`.
[Mailkonfiguration](../configuration/mail.md) bietet keine globale Sprachauswahl mehr.

PUT muss die von GET gelieferte unveränderliche `user_id` wiedergeben; ein anderes Konto liefert `403`.
Auch lokale offene Auswahlen sind an diese ID gebunden, damit Umbenennung oder Wiederverwendung eines Namens
keine Einstellungen zwischen Konten überträgt.
