---
title: Repositorys und Spiegel
order: 2
category: Konfiguration
description: Repository-Engines, Sichtbarkeit, vorgelagerte Spiegel, Migration und S3-Speicher
---

# Repositorys und Spiegel

Repository-Definitionen liegen in der Datenbank und werden über die Repository-Verwaltung bearbeitet. Beim ersten
Upgrade importiert RenoP `repositories.yaml` oder `RENOP_REPOSITORIES` nur ohne bestehenden Datenbank-Snapshot
und archiviert die Quelle danach als `repositories.yaml.migrated.<id>`. Ungültige Eingabe verhindert den Start,
ohne die Quelle zu ersetzen. Ein Datenbank-Snapshot hat immer Vorrang, auch eine leere Repository-Menge.
Neue Installationen lassen Repositorys leer und erzeugen keine YAML-Datei. Sichern Sie die Datenbank und schützen
Sie das Archiv, das S3- und Spiegelzugangsdaten enthalten kann. Der Repository-Name ist ein unveränderlicher
kleingeschriebener Bezeichner und das erste URL-Segment.

Neue Installationen beginnen mit leerer Repository-Liste. Erstellen Sie Repositorys ausdrücklich im
Verwaltungsbereich. Vorhandene Datenbank-Snapshots und einmalige Altimporte behalten konfigurierte Repositorys.

## Beispiel einer Altmigration

```yaml
repositories:
  releases:
    name: releases
    format: maven
    visibility: PUBLIC
    allow_redeployment: false
    require_gpg_signature: true
    publication_review: every_version
    download_statistics: true
    mirrors: []
  crates:
    name: crates
    format: cargo
    visibility: PUBLIC
    mirrors: []
  containers:
    name: containers
    format: docker
    visibility: PRIVATE
    allow_redeployment: false
    mirrors: []
```

## Repository-Felder

| Feld                    | Standard        | Beschreibung                                                                                                              |
|:------------------------|:----------------|:--------------------------------------------------------------------------------------------------------------------------|
| `name`                  | Erforderlich    | Unveränderlicher Repository-Bezeichner und URL-Präfix                                                                     |
| `format`                | `maven`         | `maven`, `maven-classic`, `files`, `npm`, `cargo`, `docker`, `conan`, `conda`, `conda-native`, `apk`, `apt`, `rpm`, `yum` |
| `visibility`            | `PUBLIC`        | `PUBLIC`, `HIDDEN` oder `PRIVATE`                                                                                         |
| `allow_redeployment`    | `false`         | Erneute Maven-Veröffentlichung oder Ersatz in Dateien/Docker, soweit unterstützt                                          |
| `require_gpg_signature` | `false`         | Abgetrennte OpenPGP-Prüfung für Maven-Veröffentlichung verlangen                                                          |
| `publication_review`    | `off`           | Maven-/npm-/Cargo-/Docker-Prüfungsrichtlinie: `off`, `new_packages` oder `every_version`                                  |
| `download_statistics`   | Engine-Standard | Für Maven/npm/Cargo/Docker aktiviert; unstrukturierte `files` aktivieren es ausdrücklich                                  |
| `mirrors`               | `[]`            | Geordnete Anbieterdefinitionen                                                                                            |
| `s3`                    | Nicht angegeben | Repository-spezifischer S3-kompatibler Speicher                                                                           |

Bei npm und Docker prüft `new_packages` den ausdrücklichen Erstellungsantrag vor Namensreservierung;
`every_version` prüft zusätzlich jede spätere Version beziehungsweise jedes Manifest. Maven und Cargo kennen
keine Erstellung leerer Pakete, deshalb prüft `new_packages` deren Erstveröffentlichung. Spiegelimporte umgehen
bei jeder Engine die Prüfung.

`maven-classic` ändert nur die Frontend-Ansicht und erhält Maven-Veröffentlichungsregeln. `files` ist
unstrukturiert und erzeugt keine Prüfsummen, POM-Dateien oder Signaturprüfung. Maven-Repositorys können ohne
Objektverschiebung zu `files` und zurück migriert werden; Rückkehr baut den Katalog neu auf und stellt gespeicherte
Maven-Richtlinien wieder her. Migration erhält den wirksamen Downloadstatistikschalter.

Uploads und Spiegeldownloads in `files` erhalten Nachbardateien auch bei `SNAPSHOT` im Pfad oder Endungen `.md5`,
`.asc` und `-javadoc.jar`. Maven-Versionsbereinigung und Javadoc-Extraktion gelten ausschließlich für Maven.

Veröffentlichungsprüfung unterstützt Maven, npm, Cargo, Docker und verwaltete native Ressourcen. Maven-Prüfung
setzt `allow_redeployment` auf `false`; npm behält seine atomare unveränderliche Versions-/dist-tag-Verarbeitung.
Lokale Dateien bleiben bis zur Freigabe durch Repository-Moderator oder Systemadministrator verborgen.
Spiegelinhalte werden nie geprüft. Offene Prüfungen verhindern Repository-Umkonfiguration, Löschung oder
Engine-Migration.

Ein `npm`-Repository verlangt Paketreservierung vor Veröffentlichung, speichert unveränderliche semantische
Versionen und dist-tags, unterstützt private Pakete mit Bereich und L0–L4-Teams und spiegelt exakte Paketnamen
oder Muster wie `@scope/*`.

### Sichtbarkeit

- **PUBLIC**: Anonyme Lesezugriffe und Auffindbarkeit sind erlaubt.
- **HIDDEN**: Anonyme und unberechtigte Kataloge lassen das Repository weg; Profilmitgliedschaften bleiben
  ungelistet. Administratoren und Betrachter mit ausdrücklichem Repository-Browserrecht können es entdecken.
  Exakte bekannte Dateipfade bleiben lesbar.
- **PRIVATE**: Lesen, Listen und Schreiben erfordern ausdrückliche Berechtigung. Private Docker-Images verlangen
  zusätzlich L0–L4-Image-Mitgliedschaft.

## Vorgelagerte Spiegel

Fehlt ein lokales Objekt, kann RenoP es von einem geordneten aktivierten Spiegel streamen. Erfolgreiche Abrufe
lassen sich ohne vollständige Pufferung dauerhaft speichern. Cargo und Docker verhindern lokale Erstellung,
wenn ein einschlägiger Anbietername bereits vorhanden ist.

```yaml
mirrors:
  - name: "central"
    url: "https://repo1.maven.org/maven2"
    persist: true
    cache_ttl_secs: 86400
    negative_cache: true
    timeout_secs: 30
    proxy: ""
    allow_artifacts: []
    deny_artifacts: []
```

| Feld              | Standard     | Beschreibung                                                  |
|:------------------|:-------------|:--------------------------------------------------------------|
| `name`            | Erforderlich | Innerhalb des Repositorys eindeutiger Spiegelname             |
| `url`             | Erforderlich | Basis-URL des vorgelagerten Anbieters                         |
| `persist`         | `true`       | Erfolgreiche Antworten im Repository-Backend speichern        |
| `cache_ttl_secs`  | `86400`      | Dauer positiver Cache-Einträge                                |
| `negative_cache`  | `true`       | Unterstützte Fehlanzeigen des Anbieters zwischenspeichern     |
| `timeout_secs`    | `30`         | Anbieterzeitlimit pro Anfrage                                 |
| `proxy`           | `""`         | Globale Route, `direct` oder exakter benannter Proxy          |
| `allow_artifacts` | `[]`         | Formatabhängige Zulassungsregeln                              |
| `deny_artifacts`  | `[]`         | Formatabhängige Verweigerungsregeln; Verweigerung hat Vorrang |

Erforderliche Spiegelzugangsdaten verwenden strukturierte Autorisierungsfelder. Betten Sie keine Geheimnisse
in `url` ein.

## S3-kompatibler Speicher

Jedes Repository kann Disk oder ein unabhängiges S3-kompatibles Backend verwenden. Speicher- oder Enginewechsel
werden durch die Repository-Sperre mit aktiven Uploads, Löschungen, GPG-Commits und Spiegelschreibzugriffen
serialisiert.

```yaml
s3:
  enabled: true
  endpoint: "https://s3.us-east-1.amazonaws.com"
  bucket: "my-renop-bucket"
  key_prefix: "releases/"
  region: "us-east-1"
  access_key_id: "YOUR_ACCESS_KEY"
  secret_access_key: "YOUR_SECRET_KEY"
  force_path_style: false
  redirect_downloads: false
```

MinIO benötigt häufig `force_path_style`. Bei `redirect_downloads: true` prüft RenoP die Berechtigung und liefert
eine kurzlebige vorsignierte Weiterleitung; sonst streamt es das Objekt durch den Server.

`capacity_limit_bytes` begrenzt installierte Bytes je Repository; `0` bedeutet unbegrenzt. Die Oberfläche
bearbeitet den Wert in MiB. Disk-/S3-Commits zählen Artefakte, erzeugte Prüfsummen, offene Prüfobjekte und
Spiegel-Cache-Inhalte, nicht temporäre Kopien. Reservierung vor Commit lässt gleichzeitige Uploads dieselbe
Grenze teilen. Überschreitende Schreibzugriffe liefern `507` mit `repository_capacity_exceeded`. Eine gültige
Spiegelantwort kann ohne Caching weitergestreamt werden. Bestehende Dateien bleiben lesbar, wenn die Grenze
unter den Verbrauch sinkt. Nach externen Speicheränderungen Index neu aufbauen oder neu starten, um Verbrauch
neu zu messen. Fehlendes optionales Feld erhält für ältere Clients die bestehende Grenze.

## Native Paketrepositorys

Conan unterstützt Rezept- und Binärrevisionen über den nativen Client. Conda und Conda native akzeptieren
`.conda` und `.tar.bz2` in Plattformverzeichnissen wie `noarch/` und erzeugen `repodata.json`. APK erzeugt
`APKINDEX.tar.gz` neben Paketen in Architekturverzeichnissen wie `x86_64/`. apt akzeptiert `.deb`, erzeugt
`Packages`, `Packages.gz` und `dists/<suite>/Release` und ordnet `pool/<component>/` der Komponente zu.
rpm/yum erzeugt `repodata/repomd.xml` und zugehörige Metadaten.

Reservieren Sie jede gehostete native Ressource vor Upload im Repository-Browser. Identitäten stammen aus
Paketmetadaten oder Conan-Rezeptreferenzen und brauchen kein globales Teampräfix. L0 liest, L1 veröffentlicht,
L2 ersetzt oder löscht Versionen, L3 verwaltet Einstellungen und Mitglieder, L4 besitzt die Ressource. Mindestens
ein L4-Eigentümer muss bleiben. Repository-Schreibrecht allein gewährt keinen Zugriff auf fremde Ressourcen.
Native Spiegelrepositorys bleiben ausschließlich lesbar.

`new_packages` prüft die Erstveröffentlichung nach Reservierung, `every_version` jede native Version oder
Conan-Revision. Unvollständige Signaturen und offene Prüfungen fehlen in Downloads und erzeugten Indizes auch nach
Neustart. APK benötigt einen RSA-PEM-Herausgeberschlüssel und eine gültige native Signatur über Steuer- und
Nutzdaten. RPM benötigt eine vertrauenswürdige OpenPGP-Signatur direkt über Nutzdaten oder deren signierten Digest.
Konfigurieren Sie den öffentlichen Schlüssel in Ressourceneinstellungen. APT verwendet signierte Repository-Indizes
statt Einzel-.deb-Signaturen. Conda verwendet native Pakethashes ohne zusätzliche `.asc`-Anforderung.

Neue Uploads können erzeugte Repository-Indizes nicht ersetzen. Bestehende Altmetadaten bleiben, bis ein
Administrator sie entfernt. Ein automatischer Index ist auf 10000 Pakete begrenzt; teilen Sie größere Bestände
auf Repositorys oder native Unterverzeichnisse auf. Paketuploads sind auf 8 GiB begrenzt, unveröffentlichte Dateien
auf 256 je Ressource und 16384 je Instanz. Bestehende nicht katalogisierte Artefakte bleiben lesbar; vor Ersatz
durch einen kollidierenden verwalteten Upload muss ein Administrator sie bearbeiten.

Erzeugte APK-, apt- und rpm-Metadaten werden mit unabhängigen dauerhaften Schlüsseln der privaten
Einstellungsdatenbank signiert. Öffentliche Schlüssel liegen unter `renop.rsa.pub`, `renop.asc` beziehungsweise
`repodata/repomd.xml.key`. apt liefert außerdem `InRelease` und `Release.gpg`, rpm `repomd.xml.asc`. Importieren
Sie den Schlüssel vor den im Browser gezeigten Client-Befehlen. RPM-Paketsignaturen gehören weiterhin ihren
Herausgebern und verlangen deren öffentliche Schlüssel.

Conan verlangt das offizielle Signaturerweiterungsmanifest und eine OpenPGP-Signatur. Installieren Sie
`scripts/conan/sign.py` unter `<CONAN_HOME>/extensions/plugins/sign/sign.py`, registrieren Sie den öffentlichen
Ressourcenschlüssel und setzen Sie `RENOP_CONAN_GPG_KEY` auf den privaten Fingerabdruck sowie
`RENOP_CONAN_GPG_KEYRING` auf einen vertrauenswürdigen binären öffentlichen Schlüsselbund für `gpgv`.
Uploads bleiben verborgen, bis jede Manifestdatei und Signatur eingetroffen ist. Bytegleiche Wiederholungen
veröffentlichter Conan-Dateien sind idempotent.

```sh
conan cache sign "PACKAGE/*"
conan upload "PACKAGE/*" --remote "REPOSITORY" --confirm
```

## Gemeinsame Dateiinhalte

Identische Disk-Dateien teilen unveränderliche Inhalte über harte Links, behalten aber ihre logischen Pfade.
Schreiben ersetzt atomar; Löschen eines Pfads erhält andere Referenzen. Ein Hintergrundauftrag durchsucht
bestehende Dateien in Stapeln, überspringt beschäftigte Repositorys und pausiert zwischen Stapeln. Veränderliche
Indizes, temporäre Dateien und ablaufende Disk-Spiegel-Caches behalten unabhängige Dateien.

S3-Nutzdaten ab 64 KiB verwenden logische Referenzen auf gemeinsame Inhalte; kleinere bleiben direkte Objekte.
Hashes und Referenzen liegen im privaten Dateiindex. Bekannte Datensätze vermeiden wiederholte Metadatenprüfungen.
Altobjekte ohne vertrauenswürdigen Hash bleiben unangetastet, bis normaler Upload oder vollständiger Download durch
RenoP einen liefert. Hintergrunddeduplizierung lädt sie nicht allein zum Vergleich herunter. Indexneuaufbau darf
LIST-Seiten verwenden und fehlende Referenzmetadaten einmal prüfen. Reguläre Sammlung arbeitet die indexierte
Rückgewinnungswarteschlange ab statt wiederholt den Bucket zu scannen.

Eine vollständige S3-Sicherung enthält neben Repository-Objekten und privatem Index den privaten Namensraum
`.renop-content-v1`. Unabhängige RenoP-Installationen sollten getrennte Schlüsselpräfixe verwenden. Nicht
referenzierte Inhalte werden nach einer Schonfrist gesammelt. Repository-Kapazität und Downloadabrechnung
verwenden unabhängig von physischer Teilung weiterhin logische Dateigrößen.
