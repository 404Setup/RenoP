---
title: Speicher- und Upload-API
order: 10
category: API-Referenz
description: Direkte Repository-Zugriffe und begrenzte fortsetzbare Uploads
---

# Speicher- und Upload-API

Direkte Speicherrouten gelten für Maven, `files` und verwaltete native Repositorys. npm, Cargo und Docker verwenden
ihre eigenen Protokoll-APIs. Jede Änderung wird anhand des API-Token-Bereichs, der Repository-Rechte, des Formats
und der Maven-Domainrichtlinie geprüft.

## Direkte Repository-Zugriffe

Der kanonische Pfad lautet `/{repo}/{path...}`. Lesezugriffe unterstützen HTTP-Validatoren und Bytebereiche.
`HIDDEN`-Repositorys erscheinen nicht in Listen, bleiben aber über exakte Pfade lesbar. `PRIVATE`-Repositorys
erfordern eine Berechtigung.

### Herunterladen

- **Anfrage**: `GET /{repo}/{path}` oder `HEAD /{repo}/{path}`.
- Fehlende lokale Dateien können über einen aktivierten Spiegel aufgelöst und entsprechend der konfigurierten
  Cache-Richtlinie zwischengespeichert werden.

### Hochladen

- **Anfrage**: `PUT /{repo}/{path}`.
- **Authentifizierung**: API-Token mit `repository:publish` sowie aktuellen Schreib- und Domainrechten; Basic lehnt
  Kontopasswörter ab.
- Maven akzeptiert nur gültige Koordinaten und Metadaten unter einer verifizierten Domain. `files` akzeptiert
  bereinigte beliebige Pfade und unterstützt das Ersetzen vorhandener Dateien.

### Löschen

- **Anfrage**: `DELETE /{repo}/{path}`.
- **Authentifizierung**: API-Token mit `repository:delete` oder andere zulässige Zugangsdaten sowie aktuelle
  Löschrechte.

## Fortsetzbare Uploads in Teilen

Teiluploads verwenden protobuf-Metadaten und rohe binäre Teile. Der Server bestimmt das endgültige Ziel, begrenzt
Teilgröße und Sitzungszahl und entfernt verlassene temporäre Dateien.

### Initialisieren

- **Pfad**: `POST /api/upload/chunked/`.
- **Content-Type**: `application/x-protobuf` mit binärem `ChunkedUploadInitRequest`; JSON wird nicht akzeptiert.
- `purpose` lautet `storage` oder `updater`. Bei Speicheruploads enthält `path` den Repository-Namen.

Das folgende Beispiel zeigt dekodierte Felder, keine JSON-Anfrage. Erfolg liefert einen binären
`ChunkedUploadInitResponse` mit `upload_id`, `chunk_size`, `chunk_count` und `purpose`.

```json
{
  "purpose": "storage",
  "filename": "app-1.0.0.jar",
  "size": 524288000,
  "path": "releases/com/example/app/1.0.0/app-1.0.0.jar",
  "generate_checksums": true,
  "chunk_size": 4194304,
  "gpg_signature_expected": false
}
```

### Einen Teil hochladen

- **Pfad**: `PUT /api/upload/chunked/{upload_id}/{index}`.
- **Content-Type**: `application/octet-stream`.
- Teile dürfen parallel hochgeladen werden. Das Wiederholen eines bereits angenommenen Index ist idempotent;
  ein Teil mit falscher Länge wird abgelehnt.

### Abschließen oder abbrechen

- **Abschließen**: `POST /api/upload/chunked/{upload_id}/complete`.
- **Abbrechen**: `DELETE /api/upload/chunked/{upload_id}`.
- Genau ein Abschlussaufruf gewinnt. Er prüft alle Teile, kontrolliert die Berechtigung erneut und führt den Commit
  über die Repository-Sperre aus.

Erfolg liefert einen binären `ChunkedUploadCompleteResponse`; das Beispiel zeigt dekodierte Felder. Abbrechen
liefert `204 No Content`.

```json
{
  "status": "created",
  "message": "",
  "path": "releases/com/example/app/1.0.0/app-1.0.0.jar",
  "release_id": ""
}
```

Wenn Maven GPG verlangt, kann der Abschluss `202 Accepted` mit `release_id` liefern, während die Veröffentlichung
in Quarantäne bleibt. Bei `purpose=updater` liefert ein geprüfter Kandidat `ready_to_restart` ohne Repository-Pfad.
Fehlende, ungültige, abgelaufene oder abweichende ausführbare Signaturen liefern `400` mit
`signature_verification_failed` und lehnen den Kandidaten ab. Den Status zeigt `GET /api/updater/status`; Details stehen
in der [Updater-API](./updater.md).

## API für verwaltete native Ressourcen

Diese JSON-Endpunkte verwalten Veröffentlichungsressourcen für APK, apt, Conan, Conda/Conda native und rpm/yum.
Änderungen erfordern eine Browser-Cookie-Sitzung. Paketprogramme laden weiterhin über ihre nativen Pfade hoch;
Repository-Token-Bereiche werden mit den aktuell gültigen Ressourcenrechten geschnitten.

| Operation | Endpunkt                                                                | Zweck                                                                                                                    |
|-----------|-------------------------------------------------------------------------|--------------------------------------------------------------------------------------------------------------------------|
| `GET`     | `/api/native/repositories/{repo}/resources`                             | Ressourcen auflisten; `name` wählt Details, `limit` beträgt 1–100 und `offset` höchstens 10000.                          |
| `POST`    | `/api/native/repositories/{repo}/resources`                             | Eine selbst gehostete Ressource mit `{"name":"example"}` reservieren; erfordert Veröffentlichungsrechte.                 |
| `PUT`     | `/api/native/repositories/{repo}/resources`                             | `name`, `description` und öffentlichen `signing_key` ändern; erfordert L3.                                               |
| `DELETE`  | `/api/native/repositories/{repo}/resources`                             | Eine leere Ressource anhand von `name` freigeben; erfordert L4 und keine offenen Prüfungen.                              |
| `PUT`     | `/api/native/repositories/{repo}/resources/members`                     | `name`, `username` und `level` setzen: 0–4 oder -1 zum Entfernen; der letzte L4-Eigentümer bleibt erhalten.              |
| `GET`     | `/api/native/repositories/{repo}/resources/key?name={name}`             | Öffentlichen Herausgeberschlüssel herunterladen; die Sichtbarkeitsregeln unveröffentlichter Ressourcen gelten weiterhin. |
| `GET`     | `/api/native/repositories/{repo}/resources/users?name={name}&q={query}` | Höchstens acht sichtbare Benutzernamen für den L3-Berechtigungseditor suchen.                                            |

`new_packages` prüft die Erstveröffentlichung, `every_version` jede Version. `202` bedeutet, dass Dateien bis zum
Abschluss der Signatur oder Prüfung verborgen bleiben; eine Prüfung liefert `X-RenoP-Review-ID`. Native
Paketdateinamen müssen ihren Metadaten entsprechen. Erzeugte Indizes dürfen nicht hochgeladen werden. APK und RPM
erfordern gültige native Signaturen mit dem konfigurierten öffentlichen Schlüssel. Conan verlangt das von
`scripts/conan/sign.py` erzeugte Signaturmanifest. APT signiert Repository-Indizes; Conda benötigt keine zusätzlichen
abgetrennten Signaturen. Siehe [Repository-Konfiguration](/docs/configuration/repositories).

APT-Uploads prüfen die vollständigen Kontroll- und Nutzdaten-TAR-Ströme, Kompressionsabschlüsse und ar-Dateigrenzen.
Kontrollarchive behalten Grenzen von 64 MiB dekodierten Daten, 4096 Einträgen und 1 MiB für die Kontrolldatei.
Nutzdaten dürfen höchstens 8 GiB dekodierte Daten und 100000 Einträge enthalten. Gültige weitere ar-Einträge nach den
Nutzdaten bleiben zulässig. Conda prüft ältere bzip2-TARs bis zum Ende. Ein `.conda`-Container verlangt eine
Format-2-`metadata.json`, ein Informations-TAR und ein Nutzdaten-TAR. Sämtliche ZIP-Einträge werden vollständig mit
Prüfsummenprüfung gelesen. Container dürfen höchstens 16 flache Einträge und 8 GiB Eintragsdaten enthalten.
Informations-TARs dürfen 64 MiB und 4096 Einträge enthalten, Nutzdaten- und ältere TARs 8 GiB und 100000 Einträge.
APK behält unabhängige gzip-TAR-Fragmente für Signatur und Steuerdaten bei. Die abschließenden Nutzdaten müssen
jedoch ein vollständiges TAR mit gültigem gzip-Abschluss bilden. APK-Steuerfragmente behalten die Grenzen
64 MiB/4096 Einträge, ihre Nutzdaten 8 GiB/100000 Einträge. Archivenden dürfen Nullfüllung enthalten, aber keine
verborgenen angehängten TARs. Diese Prüfungen erfolgen vor der Veröffentlichung und ersetzen keine native
Signaturprüfung.

Die RPM-Zulassung liest die gesamte begrenzte CPIO-Nutzlast, nicht nur ihre Metadatenheader. Unterstützt werden
`070701`, `070702` und `07070X`,
einschließlich verkürzter Dateiindizes und harter Links; CPIO-Prüfsummen und der erforderliche Abschluss `TRAILER!!!`
oder verkürzte Endmarker werden geprüft.
Unkomprimierte, gzip-, bzip2-, XZ-, ältere LZMA- und Zstandard-Nutzlasten sind auf 8 GiB dekodiert und `100000` Einträge
begrenzt; Dekodierwörterbücher auf 64 MiB.
Nach dem Archivabschluss sind nur Nullbytes als Auffüllung erlaubt. Älteres LZMA hat keine Prüfsumme; Formatprüfungen
ersetzen weder native Signaturen noch die Prüfung des Rohdaten-Digests.
