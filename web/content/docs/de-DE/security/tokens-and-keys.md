---
title: Tokens und GPG-Signaturen
order: 2
category: Sicherheit
description: Feingranulare Maschinenzugangsdaten, Wiederherstellungsmaterial und OpenPGP-Prüfung bei Veröffentlichung
---

# Tokens und GPG-Signaturen

RenoP trennt Browsersitzungen, API-Tokens, Passwortauthentifizierung, Wiederherstellungsmaterial und
Artefaktsignaturschlüssel. Für sie gelten unterschiedliche Regeln zu Speicherung, Transport und Widerruf.

[Zweistufige Verifizierung](../security/two-step-verification.md) beschreibt Authenticator-Einrichtung, sekundäre
Passkeys, ausstehende Anmeldeantworten und Wiederherstellung. Ein sekundärer Passkey zählt nicht als primäre
Anmeldemethode. Offlinewiederherstellung entfernt den Authenticator und deaktiviert sekundäre Passkeys;
eine Passwortwiederherstellung per E-Mail erhält beide Einstellungen.

## API-Tokens und Wiederherstellungsmaterial

API-Tokens verwenden 256 zufällige Bits und das Präfix `rnp_pat_`. Das Geheimnis wird einmal angezeigt;
gespeichert wird nur sein SHA-256-Suchdigest. Jedes Token hat eine private Bezeichnung, mindestens einen
Funktionsscope, optionale genaue Repository-, Paket-, Team- oder Domänenziele und eine optionale Ablaufzeit.
Ein Konto darf höchstens 50 Tokens besitzen, ein Token höchstens 128 Ziele.

Verwenden Sie möglichst wenige Rechte und die kürzeste praktikable Gültigkeit. Die Autorisierung verlangt sowohl
die Tokenrichtlinie als auch die aktuellen System-, Repository-, Domänen- oder Paketteam-Berechtigungen des Kontos.
Ein Widerruf leert Authentifizierungscaches sofort. Frühere Klartext-Uploadtokens werden in gehashte
Kompatibilitätszugangsdaten migriert.

Geheimnisse von Browsersitzungen sind ausschließlich Cookies vorbehalten. Basic-Zugangsdaten gelten nur für
Paketprotokolle. API-Automatisierung sendet `Authorization: Bearer <token>`.
Zugangsdaten in Abfrageparametern werden ignoriert oder abgewiesen.

Wiederherstellungscodes sind von API-Tokens getrennt. Ein erzeugter Satz enthält zwölf einmalige Codes mit hoher
Entropie; RenoP speichert Argon2id-Prüfwerte. Vier verschiedene unbenutzte Codes setzen das Passwort atomar zurück,
verbrauchen diese Codes, widerrufen Sitzungen und aktivieren die Passwortanmeldung erneut.
Bewahren Sie die Codes offline auf und ersetzen Sie den Satz nach Benutzung oder vermuteter Offenlegung.

---

## Abgetrennte OpenPGP-Signaturen prüfen

Maven-Repositories können eine gültige abgetrennte `.asc`-Signatur verlangen, bevor ein Artefakt sichtbar wird.
Benutzer registrieren öffentliche Schlüssel in ihrem Konto; private Schlüssel gelangen niemals in RenoP.

### Prüfung aktivieren

```yaml
repositories:
  releases:
    name: releases
    format: maven
    require_gpg_signature: true
```

### Veröffentlichungsablauf

1. RenoP streamt das Artefakt nach `.renop.tmp.gpg` und legt eine begrenzte ausstehende Veröffentlichung an.
2. Die passende `.asc` kann innerhalb der Veröffentlichungsfrist vor oder nach dem Artefakt eintreffen.
3. RenoP ermittelt einen eindeutigen registrierten Fingerabdruck, prüft Signatur und Uploadberechtigung und kontrolliert
   unter der Repository-Sperre erneut die Repository- und Domänenrichtlinie.
4. Ein erfolgreich geprüftes Artefakt-Signatur-Paar wird atomar übernommen; verifizierte Metadaten werden für die
   Oberfläche gespeichert.
5. Ungültige, fehlende, abgelaufene, gelöschte oder unberechtigte Veröffentlichungen scheitern mit einem stabilen Grund
   im Audit- und Profilverlauf.

Schlüsselserver-URLs müssen HTTPS verwenden und werden global unter `server.gpg.key_servers` konfiguriert.
Ausgehende Anfragen folgen der gewählten Proxyrichtlinie, verwenden begrenzte Clients und laden niemals einen privaten
Schlüssel hoch.
