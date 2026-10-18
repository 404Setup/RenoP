---
title: Rechtliche Dokumente und Cookie-Auswahl
order: 15
category: Konfiguration
description: Richtlinienseiten, Zustimmung beim Kontozugang und Browsereinstellungen konfigurieren
---

# Rechtliche Dokumente und Cookie-Auswahl

## Richtlinienseiten

Administratoren bearbeiten Datenschutzerklärung, Nutzungsbedingungen und rechtliche Hinweise auf der Einstellungsseite
für rechtliche Dokumente. Alle drei verwenden denselben Markdown-Editor mit sicherer Vorschau; jedes Dokument ist auf
512 KiB UTF-8-Text begrenzt. Leerer Inhalt stellt einen Platzhalter wieder her. Ersetzen Sie die Platzhalter durch
die für Ihre Instanz vorgesehenen Dokumente.

Die Dokumente werden unter `legal` in den Systemeinstellungen gespeichert und gelten sofort nach dem Speichern.
Die frühere Datenschutzdatei wird nicht mehr gelesen: Kopieren Sie ihren Inhalt vor einem Upgrade in die Einstellungen.
Auch die frühere externe URL für rechtliche Hinweise wird nicht mehr verwendet. Vorhandene Dateien bleiben erhalten.

Die öffentlichen Seiten heißen `/privacy-policy`, `/terms-of-service` und `/legal-notice`.
Sie bleiben bei abgelaufenen Zugangsdaten lesbar. `GET /api/legal` liefert die aktuelle Revision von Datenschutz
und Nutzungsbedingungen sowie `cookie_banner`; `GET /api/legal/:document` liefert größenbegrenzten Klartext.
`GET /api/privacy-policy` bleibt als Alias erhalten.

`GET /api/settings/legal` und `PUT /api/settings/legal` verlangen Administratorrechte für Einstellungen sowie
binäres Protobuf `LegalSettings` (`application/x-protobuf`). Die Felder lauten `privacy_policy`, `terms_of_service`,
`legal_notice` und `cookie_banner`; jedes Dokument bleibt auf 512 KiB begrenzt.

`GET /api/legal` liefert binäres Protobuf `LegalMetadata`, einschließlich `content_revision` zur Invalidierung
des Dokumentencaches. Metadaten und Dokumente unterstützen ETags und `304` mit verpflichtender erneuter Validierung.
Hashes und kodierte Metadaten werden bis zu einer Konfigurationsänderung wiederverwendet. Der Browser lädt Dokumente
bei Bedarf oder beim Überfahren eines Links, nicht sämtliche Richtlinien bei jedem Besuch.

## Kontozugang

Anmeldung und Registrierung verlangen die ausdrückliche Annahme der aktuellen Datenschutzerklärung und
Nutzungsbedingungen. Dies gilt für Passwort, Passkey, Anbieteranmeldung und den Abschluss des zweiten Faktors.
Für die Passwortauthentifizierung durch Paketclients gelten weiterhin die bestehenden Protokollregeln.

Clients erhalten die Revision über `GET /api/legal` und bestätigen sie mit `X-Renop-Legal-Revision` oder dem
Zustimmungs-Cookie des Browsers. Fehlende oder veraltete Zustimmung führt zu HTTP 428 mit
`X-Renop-Error-Code: legal_consent_required`. Bei erfolgreichem Kontozugang wird die angenommene Revision
im vorhandenen Auditereignis festgehalten.

## Cookie-Auswahl

Der schwebende Hinweis bietet nur notwendige Cookies, alle akzeptieren und Kategorieeinstellungen an.
Notwendige Cookies unterstützen Sitzungen und Sicherheit; optionale Drittanbieterprüfungen verlangen eine
ausdrückliche Auswahl. Die Einstellungen in der Fußzeile öffnen den Dialog jederzeit erneut, auch bei deaktiviertem
Hinweis.

Die Kategorieauswahl bleibt ein Jahr im Browserspeicher erhalten und wird bei Änderungen an Datenschutzerklärung
oder Nutzungsbedingungen ungültig. Die Ablehnung optionaler Dienste bleibt wirksam; Integrationen dürfen sie
erst nach erteilter Zustimmung laden.
