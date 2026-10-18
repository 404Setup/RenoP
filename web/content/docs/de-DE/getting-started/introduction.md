---
title: Einführung
order: 1
category: Erste Schritte
description: Paketclients, Speicher, Datenbanken und Berechtigungen
---

# Einführung in RenoP

RenoP stellt Paketrepositories und Dateien mit einem Go-Prozess bereit. Die Verwaltung ist eingebettet; Paketclients
verbinden sich über ihre eigenen Protokolle. Konten, Teams, Veröffentlichungsprüfungen, Speicher und Upstream-Spiegel
werden auf demselben Server eingerichtet.

## Unterstützte Protokolle

- **Maven / Gradle**: Verifizierte globale Veröffentlichungsdomänen, moderne Domänenkataloge, Kompatibilität mit dem
  klassischen Layout, Maven-2-Clientpfade, Spiegel, Javadoc und die Prüfung abgetrennter OpenPGP-Signaturen.
- **Cargo**: Sparse Index, ausdrückliche Paketeigentümerschaft, Veröffentlichung, Suche, Yank/Unyank, Spiegel und
  Cargodoc.
- **npm**: Ausdrückliche Paketreservierung, unveränderliche Versionen, private Pakete mit Scope, Dist-Tags, Teams und
  Spiegel.
- **Docker / OCI**: Distribution v2, ausdrückliche Image-Reservierung, private Image-Teams, stückweise übertragene
  Blobs,
  repositoryübergreifende Mounts, Multiarchitektur-Manifeste und Spiegel von Upstream-Registries.
- **Conan / Conda**: Veröffentlichung nativer Pakete, Metadatenprüfung, Clientdownloads und Zugriffskontrolle pro
  Repository.
- **APK / apt / rpm-yum**: Annahme nativer Pakete, Paketindizes und konfigurierbare Repository-Signierung.
- **Files**: Unstrukturierter Dateispeicher mit ersetzbaren Dateien und Spiegeln, ohne erzeugte Maven-Metadaten oder
  Signaturablauf.

## Speicher und Datenbanken

- **Speicher**: Streaming auf lokale Disk-Backends oder repositoryspezifischen S3-kompatiblen Objektspeicher.
- **Datenbank**: Standardmäßig eingebettetes SQLite; außerdem externe MySQL-, PostgreSQL- und native
  ClickHouse-Datenbanken.
- **Konsistenz**: Repository-Sperren koordinieren Uploads, Löschungen, Spiegel-Commits, GPG-Veröffentlichungen und
  Änderungen von Engine oder Speicher, ohne große Objekte vollständig in den Arbeitsspeicher zu laden.

## Zentrale Funktionen

| Funktion                          | Beschreibung                                                                                                                      |
|:----------------------------------|:----------------------------------------------------------------------------------------------------------------------------------|
| **Ein Dienst**                    | Eingebettetes Frontend und Protokoll-APIs ohne separate Anwendungslaufzeit                                                        |
| **Globale Identität**             | Öffentliche Profile über Benutzernamen mit unveränderlichen internen Benutzer-IDs                                                 |
| **Feingranularer Zugriff**        | Repository-Berechtigungen, L0–L4-Paket- und Domänenteams sowie eingeschränkte, befristete API-Tokens                              |
| **Verifizierte Veröffentlichung** | Maven-Domäneneigentum, Prüfung von Upstream-Namenskonflikten und optionale OpenPGP-Quarantäne                                     |
| **Betrieb**                       | Native Dienstinstallation, geplante Wartung, dauerhafte Audit- und Nachrichtendaten sowie Updates am bestehenden Installationsort |
| **Schutz**                        | Begrenztes Streaming, Ratenlimits, Anomaliesperren, Prüfung vertrauenswürdiger Proxys und isolierte Dokumentationsansichten       |

## Wegweiser durch die Dokumentation

- [Installation](./install.md) — Veröffentlichungspakete, Plattformauswahl und Builds aus dem Quellcode
- [Schnellstart](./quickstart.md) — Erster Start, Administratorkonto und Repository-Erstellung
- [Sicherheitsmodell](../security/security-model.md) — Identität, Autorisierung und Grenzen der Veröffentlichung
- [Konfiguration](../configuration/overview.md) — Validierte Einstellungen und Umgebungsvariablen
- [Maven und Gradle](../guides/maven-client.md) — Verifizierte Domänen und Einrichtung von JVM-Clients
- [Cargo](../guides/cargo-registry.md) — Sparse Registry und Lebenszyklus von Crates
- [Docker und OCI](../guides/docker-registry.md) — Image-Reservierung, Anmeldung, Push und Pull
- [npm-Registry](../guides/npm-registry.md) — Paketreservierung, Clientkonfiguration, Veröffentlichung und Teams
