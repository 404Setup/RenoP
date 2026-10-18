---
title: API für Updates am Installationsort
order: 13
category: API-Referenz
description: Updates prüfen, Kanäle wählen und verifizierte Updates anwenden
---

# API für Updates am Installationsort

Online-Pakete müssen vom offiziellen RenoP-Update-Host oder dem GitHub-Release-Pfad über kanonische HTTPS-URLs und
vertrauenswürdige Weiterleitungen stammen. Jede ausführbare RenoP-Datei trägt am Dateiende einen eingebetteten
Signaturblock nach dem Vorbild des Android APK Signature Scheme v2. Sowohl der Programmstart als auch Updates prüfen
diese eingebettete Signatur direkt anhand des Programms; getrennte `.br.sig`-Dateien und manuelle Umgehungen werden
nicht mehr verwendet.

Änderungen erfordern eine Manager-Sitzung oder ein API-Token mit `admin:updates`. Fehler liefern JSON und den stabilen
Header `X-Renop-Error-Code`. Erfolgreiche Status- und Änderungsantworten nutzen binäres Protobuf `UpdateState`
(`application/x-protobuf`) gemäß `proto/api/v1/api.proto`.

## Updater-Status lesen

`GET /api/updater/status` liefert Protobuf `UpdateState` mit einem Status aus `idle`, `checking`, `available`,
`downloading`, `ready_to_restart`, `restarting`, `disabled` oder `error`. In Containern bleibt der Status lesbar,
Änderungen liefern `409` mit `container_managed`.

## Konfigurierten Kanal prüfen

`POST /api/updater/check?channel=release|nightly` liefert binäres `UpdateState`. Der optionale Query-Parameter
überschreibt den aktuellen Kanal für diese Anfrage.

## Online-Installation starten

`POST /api/updater/install` startet Download, SHA-256-Prüfung des Pakets, Brotli-/ZIP-Entpacken,
Betriebssystem-/Architekturprüfung sowie die Prüfung der eingebetteten Signatur (Extraktion aus dem Kandidaten,
Übereinstimmung der Zertifikatskette mit dem laufenden Programm, Format-, Ablauf-, Signatur- und Hash-Prüfung).

## Offline-Paket installieren

`POST /api/updater/upload` akzeptiert ein `.br`- oder `.zip`-Paket im Multipart-Feld `file` oder `package`. Große
Pakete nutzen die Chunked-Upload-API mit `purpose=updater` und `POST /api/upload/chunked/{upload_id}/complete`.
Offline-Pakete durchlaufen exakt dieselben Prüfungen. Fehlende, ungültige, abgelaufene oder abweichende Signaturen
werden mit `400` und `signature_verification_failed` abgelehnt und verworfen.

## Neustart

`POST /api/updater/restart` prüft die vorbereitete ausführbare Datei erneut gegen die Signatur des laufenden Programms,
ersetzt sie bei Erfolg und startet RenoP neu. Bei Prüffehlern wird die Datei verworfen und der Start verweigert.

## Stabile Fehlercodes

Mögliche Werte in `X-Renop-Error-Code` sind `forbidden`, `insufficient_space`, `missing_file`, `install_busy`,
`invalid_package`, `incompatible_binary`, `signature_verification_failed`, `package_too_large`,
`package_processing_failed`, `check_failed`, `notification_failed`, `restart_failed` und `container_managed`.
