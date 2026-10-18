---
title: Speicherarchitektur
order: 3
category: Bereitstellung
description: Lokales Dateisystem und S3-kompatible Objektspeicher pro Repository
---

# Speicherarchitektur

RenoP unterstützt lokale Disk-Backends und S3-kompatible Objektdienste. Jedes Repository wählt sein Backend;
die Repository-Sperre koordiniert Backendänderungen mit laufenden Operationen.

## Lokales Dateisystem

Das Stammverzeichnis wird über `storage_path` in den Systemeinstellungen festgelegt und lautet standardmäßig `storage`.

### Organisation

- **Maven/files**: `{storage_path}/{repo}/{path}`
- **Cargo**: Index- und Archivdaten bleiben innerhalb des jeweiligen Repository-Verzeichnisses getrennt
- **Docker**: Blobs, Manifeste und Referenzen werden pro Image getrennt gespeichert und geprüft

Physische Namen sind Implementierungsdetails. Verwenden Sie die Protokoll-APIs, anstatt das Verzeichnis direkt zu
verändern.

### Zuverlässigkeit beim Schreiben

- Uploads verwenden begrenzte temporäre Dateien und prüfen Größe, Hash und Richtlinien vor dem Commit.
- Die abschließende Veröffentlichung ist atomar, sofern das Dateisystem dies unterstützt.
- Spiegel-Commits, Löschungen, Migrationen und GPG-Veröffentlichungen werden mit Backendänderungen synchronisiert.

---

## S3-kompatibler Objektspeicher

S3 eignet sich für verwalteten Objektspeicher. Der Betrieb mehrerer Knoten benötigt zusätzlich eine externe Datenbank
und eine Koordination, die RenoPs Konsistenzgarantien einhält. S3 allein macht aus einem Prozess keinen Cluster.

### Anbieter

- **AWS S3**
- **MinIO**
- **Cloudflare R2**
- Jeder Dienst mit Unterstützung der erforderlichen S3-API

### Beispiel für die Migration alter Einstellungen

Repository-Definitionen gehören zur Datenbanksicherung. Alte YAML-Dateien werden nur importiert, wenn die Datenbank
noch keine Repository-Konfiguration enthält; sie können einen bestehenden Snapshot nicht überschreiben.
Bewahren Sie Migrationsarchive getrennt auf, falls ein Rollback auf eine ältere RenoP-Version erforderlich ist.

```yaml
repositories:
  releases:
    name: releases
    s3:
      enabled: true
      endpoint: "https://minio.internal:9000"
      bucket: "renop-storage"
      key_prefix: "releases/"
      region: "us-east-1"
      access_key_id: "ACCESS_KEY"
      secret_access_key: "SECRET_KEY"
      force_path_style: true
      redirect_downloads: false
```

Legen Sie zuerst den Bucket an. Die Zugangsdaten benötigen Lese-, Schreib-, Auflistungs- und Löschrechte unterhalb
von `key_prefix`. Verwenden Sie TLS und einen Secret Manager; speichern Sie Zugriffsschlüssel niemals in Git.

### Downloadmodi

- **Proxy-Streaming (`redirect_downloads: false`)**: RenoP autorisiert die Anfrage und streamt S3-Daten zum Client.
  Der Bucket kann privat bleiben; seine URL wird nicht offengelegt.
- **Direkte Weiterleitung (`redirect_downloads: true`)**: RenoP autorisiert die Anfrage und antwortet mit `302 Found`
  auf eine kurzlebige vorsignierte URL. Dadurch sinkt der über RenoP laufende Datenverkehr.

Bei der S3-Inhaltsfreigabe liegen Nutzdaten im privaten Namensraum `.renop-content-v1`. Sichern Sie diesen gemeinsam
mit den Repository-Objekten und bewahren Sie den privaten Index auf, um Metadatenzugriffe nach einem Neustart
zu reduzieren. Der Index ist ein versionierter Stream von JSON-Datensätzen; ältere Snapshots bleiben lesbar.
Details zu Deduplizierung und Wiederherstellung stehen in
der [Repository-Konfiguration](/docs/configuration/repositories).
