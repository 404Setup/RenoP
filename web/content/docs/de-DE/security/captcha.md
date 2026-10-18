---
title: Sicherheitsprüfung
order: 16
category: Sicherheit
description: CAPTCHA-Anbieter und geschützte Browseraktionen konfigurieren
---

# Sicherheitsprüfung

## Anbieter und Geltungsbereiche

Konfigurieren Sie CAPTCHA auf der Einstellungsseite für Sicherheitsprüfung. Verfügbare Modi sind deaktiviert,
reCAPTCHA v2 mit Kontrollkästchen, reCAPTCHA v2 unsichtbar, reCAPTCHA v3, Cloudflare Turnstile, hCaptcha
und Friendly Captcha v2. Verwenden Sie den passenden Site-Key und geheimen beziehungsweise API-Schlüssel des Anbieters.

Wählen Sie Passwortanmeldung, Registrierung, manuelle E-Mail, globale Teamerstellung, Erstellung von
Veröffentlichungsdomänen und Paketerstellung unabhängig voneinander. Bei aktivierter Sicherheitsprüfung verlangt
der Beginn einer Drittanbieter- oder Passkey-Anmeldung eine abgeschlossene Prüfung und einen gültigen Nachweis.
Die Anforderung einer Registrierungs-E-Mail verwendet die Prüfung für manuelle E-Mail, sofern aktiviert,
ansonsten die Registrierungsprüfung. Der Abschluss der Registrierung ist eine getrennte geschützte Aktion.

Nur interaktive Browseraktionen und anonyme Aktionen verlangen Challenges. Gültige API-Tokens und
Passwortzugangsdaten für Protokolle bleiben ausgenommen. Entscheidend sind serverseitig geprüfte Zugangsdaten,
niemals der User-Agent. Maven-Browseruploads und der Beginn von Chunk-Uploads prüfen neue Katalogpakete.
Bestehende Pakete und berechtigte automatisierte Veröffentlichungen behalten ihre üblichen Berechtigungen.

Geheimnisse sind nur schreibbar. Bei unverändertem Anbieter und Site-Key bleibt ein leer gelassenes Geheimnis erhalten;
ein Wechsel von Anbieter oder Site-Key, auch das Deaktivieren des Anbieters, entfernt das vorherige Geheimnis.
Der Mindestwert für reCAPTCHA v3 ist standardmäßig 0,5. Konfigurieren Sie erlaubte Hostnamen sowohl in den
Serverdomänen als auch beim Anbieter. Friendly Captcha unterstützt globale und EU-Endpunkte.

Hostname-Prüfungen gelten für reCAPTCHA und Turnstile. hCaptcha prüft den erwarteten Site-Key, da sein Hostname-Feld
statistisch ist. Friendly Captcha prüft den Site-Key und die Herkunft, wenn der Anbieter diese liefert.

```yaml
captcha:
  provider: turnstile
  site_key: YOUR_SITE_KEY
  secret_key: YOUR_SECRET_KEY
  min_score: 0.5
  friendly_region: global
  scopes:
    password_login: true
    registration: true
    manual_mail: true
    super_team_create: false
    domain_create: false
    package_create: false
```

## Browserprüfung

Drittanbietercode wird erst dann in einem isolierten Widget-Frame geladen, wenn der Browser optionale
Prüfdienste in den Cookie-Einstellungen erlaubt. Abbruch, Navigation und Widerruf der Zustimmung entfernen den Frame.
Der Anbieter muss das Ergebnis erfolgreich prüfen; Fehler, niedrige Bewertungen, falsche Aktionen und
falsche Hostnamen werden abgewiesen.

Der Browser wiederholt eine Operation genau einmal, und nur nach einer ausdrücklichen CAPTCHA-Anforderung,
die vor Beginn der Operation ausgegeben wurde. Netzwerkfehler, Unsicherheit beim E-Mail-Versand und andere
Fehler lösen keine automatische Wiederholung aus.

## API-Vertrag

`GET /api/captcha` liefert öffentliche Anbietereinstellungen und setzt das notwendige HttpOnly-Nonce-Cookie.
`POST /api/captcha/verify` akzeptiert die JSON-Felder `scope`, `provider`, `site_key` und `response`.
Antworten sind auf 16 KiB, JSON-Anfragen auf 32 KiB begrenzt. Erfolgreiche Prüfung liefert einen einmalig
nutzbaren `proof`, der 120 Sekunden gültig ist.

Senden Sie den Nachweis bei der Wiederholung der geschützten Operation mit denselben Browser-Cookies in
`X-Renop-Captcha` oder als Abfrageparameter `captcha` beziehungsweise `proof`. Er ist an Geltungsbereich,
Browsersitzung und aktuelle Anbieterkonfiguration gebunden. Eine fehlende Prüfung liefert `428` mit
`X-Renop-Error-Code: captcha_required` und `X-Renop-Captcha-Scope`; ungültige oder wiederverwendete Nachweise
liefern `400`. Anbieterfehler liefern `503`.

`GET /api/settings/captcha` und `PUT /api/settings/captcha` verlangen Verwaltungsrechte für Einstellungen
und verwenden JSON. Antworten geben das Geheimnis niemals zurück. Einstellungen gelten sofort;
Änderungen an der privaten Konfiguration machen ausstehende Genehmigungen ungültig.

[reCAPTCHA](https://developers.google.com/recaptcha/docs/verify) · [reCAPTCHA v3](https://developers.google.com/recaptcha/docs/v3) · [Turnstile](https://developers.cloudflare.com/turnstile/get-started/server-side-validation/) · [hCaptcha](https://docs.hcaptcha.com/) · [Friendly Captcha](https://developer.friendlycaptcha.com/docs/v2/getting-started/verify)
