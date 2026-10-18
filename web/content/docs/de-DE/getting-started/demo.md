---
title: Demomodus
order: 5
category: Erste Schritte
description: Beispieldaten erkunden, ohne den Demonstrationsbestand zu verändern
---

# Demomodus

Starten Sie mit `--demo`, um beim ersten Aufruf einen isolierten Beispieldatenbestand anzulegen und anschließend
schreibgeschützt bereitzustellen. Im Anmeldeformular ist `admin` / `12345678` vorbelegt. Die Beispiele umfassen Konten,
Sitzungen, Teams, Maven-/Cargo-/npm-/Docker-Pakete, Dateimetadaten, Prüfungen, Tickets, Kontingente, Benachrichtigungen,
Statistiken, Auditprotokolle und den E-Mail-Verlauf.

```bash
./renop --demo
./renop --demo --demo-temp
```

Mit `--demo --demo-temp` lassen sich Systemeinstellungen und Repository-Definitionen speichern. Diese Änderungen
bleiben erhalten; ein Neustart nur mit `--demo` stellt sie schreibgeschützt bereit. `--demo-temp` ohne `--demo` wird
abgewiesen. Andere Änderungen an Konten oder Inhalten und das Schreiben von Protokollen bleiben in beiden Modi
deaktiviert.

Die Standarddateien heißen `renop-demo.db` und `renop-demo-settings.db`. Sie können über `RENOP_DEMO_DATABASE` und
`RENOP_DEMO_SETTINGS_DB` ersetzt werden. Die Daten der normalen Installation bleiben getrennt. Vorhandene
Demobestände werden beibehalten, auch bei leerer Repository-Liste. Es werden nur Datenbanken angelegt:
Artefaktdownloads und Dokumentationsvorschauen sind nicht verfügbar; Artefakt-, Index- und Protokolldateien werden
nicht geschrieben. Authentifizierungssitzungen verbleiben im begrenzten Prozessspeicher. Vorgegebene Sitzungszeilen
ermöglichen keine Anmeldung.

`GET /api/demo` liefert binäres Protobuf `DemoInfo` mit `enabled`, `temporary` und den öffentlichen Demo-Zugangsdaten.
Im normalen Modus enthält die Antwort keine Zugangsdaten. Abgewiesene Änderungen verwenden `403` und
`demo_read_only`; nicht verfügbare Artefakte verwenden `demo_file_unavailable`. Hintergrundaufgaben für E-Mail,
Spiegelung, Wartung und Updates werden nicht ausgeführt.
