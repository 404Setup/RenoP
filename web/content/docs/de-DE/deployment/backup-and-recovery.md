---
title: Sicherung, Wiederherstellung und Migration
order: 5
category: Bereitstellung
description: Konsistente Sicherungen, Wiederherstellungsproben, Backend-Migration und Prüfung der Notfallwiederherstellung
---

# Sicherung, Wiederherstellung und Migration

Eine RenoP-Sicherung ist erst vollständig, wenn Konfiguration, Repository-Richtlinien, Datenbankzustand und nicht
wiederherstellbare Artefaktdaten gemeinsam zurückgespielt werden können. Nur `index.json` oder einen S3-Bucket zu
kopieren reicht nicht aus.

Repository-Definitionen gehören zur Datenbanksicherung. Alte YAML-Dateien werden nur importiert, wenn die Datenbank
noch keine Repository-Konfiguration enthält; sie können einen vorhandenen Stand nicht überschreiben. Bewahren Sie
ein Migrationsarchiv separat auf, falls eine Rückkehr zu einer älteren RenoP-Version erforderlich ist.

## Daten einordnen

| Daten                            | Typischer Speicherort                        | Bedeutung für die Wiederherstellung                                                         |
|:---------------------------------|:---------------------------------------------|:--------------------------------------------------------------------------------------------|
| Hauptkonfiguration               | `renop-settings.db` oder `RENOP_SETTINGS_DB` | Listener, Datenbank, Proxy, Sicherheit, Vorschauen, Updater                                 |
| Repository-Definitionen          | Datenbank                                    | Format, Sichtbarkeit, Spiegel, Speicherbackend, Richtlinien                                 |
| Datenbank                        | `renop.db` oder externe DSN                  | Konten, Rechte, Sitzungen, Tokens, Teams, Prüfungen, Audit, Nachrichten                     |
| Lokale Artefaktdaten             | `storage_path`                               | Veröffentlichte Pakete, Uploads, zwischengespeicherte vorgelagerte Inhalte                  |
| S3-kompatible Artefaktdaten      | Bucket und Repository-Präfix                 | Veröffentlichte Pakete und Cache-Inhalte von S3-Repositorys                                 |
| Dateiindex                       | `index.json` oder `RENOP_INDEX`              | Nützlicher Leistungs-Snapshot; aus maßgeblichen Daten rekonstruierbar                       |
| TLS- und Integrationsgeheimnisse | Proxy oder Geheimnisverwaltung               | Zur Wiederherstellung desselben öffentlichen Dienstes und seiner Integrationen erforderlich |

Erzeugte Website-Ausgaben, heruntergeladene Frontend-Abhängigkeiten und Build-Caches lassen sich neu erstellen und
sollten niemals die einzige Kopie eines Betriebsgeheimnisses enthalten.

## Einen konsistenten Zeitpunkt wählen

Das allgemein sicherste Verfahren ist eine Kaltsicherung: neue Anfragen blockieren, RenoP regulär beenden, Datenbank
und Artefaktbackends sichern, die Konfiguration kopieren und den Dienst anschließend neu starten. So vermeiden Sie,
dass ein Datenbankeintrag auf ein Objekt verweist, das zu einem anderen Zeitpunkt erfasst wurde.

Wenn Ausfallzeit nicht möglich ist, verwenden Sie transaktional konsistente Datenbanksicherungen und
Speicher-Snapshots mit einem dokumentierten gemeinsamen Wiederherstellungspunkt. Eine Live-Kopie nur der
SQLite-Hauptdatei ist unsicher, solange Write-Ahead-Log-Dateien noch bestätigte Änderungen enthalten können.
Provider-Snapshots sind nicht schon deshalb konsistent, weil sie ungefähr gleichzeitig gestartet wurden.

## Eine lokale SQLite-Installation sichern

Beenden Sie RenoP mit derselben Dienstverwaltung, mit der es gestartet wird. Nach Prozessende kopieren Sie die
geschlossene Datenbank, Konfiguration, Repository-Datei, den Index-Snapshot und den lokalen Speicherbaum.

```bash
install -d /backup/renop
cp renop-settings.db renop.db index.json /backup/renop/
rsync -a storage/ /backup/renop/storage/
```

Verwenden Sie die über `RENOP_SETTINGS_DB`, `RENOP_INDEX`, Datenbank-DSN und `storage_path` konfigurierten Pfade;
die Beispielnamen sind Standardwerte. Erhalten Sie Eigentümer, Rechte und gegebenenfalls erweiterte Attribute.
Planen Sie außerdem ausreichend freien Platz für temporäre Upload-Dateien ein.

## Externe Datenbanken sichern

Verwenden Sie das vom Datenbankanbieter unterstützte logische Export-, physische Sicherungs- oder verwaltete
Snapshot-Verfahren. Schließen Sie alle RenoP-Tabellen und Migrationsmetadaten ein. Verschlüsseln Sie
Sicherungsübertragung und Dateien, dokumentieren Sie Server- und Datenbankversion und prüfen Sie die Sicherung mit
den Wiederherstellungswerkzeugen des Anbieters.

Für MySQL oder PostgreSQL ist ein konsistenter Snapshot vorzuziehen, der alle Tabellen in einer Transaktion oder
einem gemeinsamen Wiederherstellungspunkt enthält. Befolgen Sie bei ClickHouse die Betriebsanforderungen der
konfigurierten Installation und erhalten Sie die für RenoPs Transaktionsjournal benötigten Daten. Rekonstruieren
Sie Konto- oder Teamzustand nach Datenbankverlust nicht aus der Weboberfläche.

## Lokale und S3-kompatible Artefakte sichern

Kopieren Sie bei lokalem Speicher das gesamte konfigurierte Stammverzeichnis. Wählen Sie nicht nach Dateiendung aus:
Metadaten, Manifeste, Paketindizes, Signaturen und Upload-Zustand können ebenso wichtig sein wie das Hauptarchiv.

Für S3-kompatiblen Speicher:

- Schützen Sie jeden Bucket und jedes `key_prefix`, das von einem Repository verwendet wird.
- Aktivieren Sie, soweit unterstützt, Versionierung oder Replikation und testen Sie Objektwiederherstellung statt
  lediglich Objektauflistung.
- Trennen Sie Sicherungszugangsdaten von den durch RenoP verwendeten Zugangsdaten.
- Erhalten Sie Objektmetadaten und prüfen Sie, dass Lebenszyklusregeln nicht die einzige Kopie vorzeitig entfernen.
- Halten Sie den Bucket privat, sofern ein bewusst gewähltes Downloadkonzept mit vorsignierten URLs nichts anderes
  verlangt.

Spiegel-Caches können meist neu befüllt werden, lokal veröffentlichte Artefakte dagegen unersetzbar sein.
Unterschiedliche Aufbewahrungsregeln sind erst sinnvoll, wenn Sie beide zuverlässig unterscheiden können.

## In einer kontrollierten Umgebung wiederherstellen

Stellen Sie zunächst auf einem isolierten Host oder Netzwerk wieder her. Verwenden Sie dieselbe RenoP-Version, mit
der die Sicherung erstellt wurde, bestätigen Sie die Funktionsfähigkeit und führen Sie ein nötiges Upgrade separat
durch.

1. Stellen Sie `renop-settings.db`, Zertifikate und Integrationsgeheimnisse mit restriktiven Rechten wieder her.
2. Stellen Sie die Datenbank wieder her und prüfen Sie Hostname, Zugangsdaten und TLS-Einstellungen.
3. Stellen Sie den lokalen Speicher wieder her oder verbinden Sie exakt denselben S3-Bucket und dasselbe Präfix.
4. Stellen Sie `index.json` wieder her, falls vorhanden; andernfalls lassen Sie RenoP die Indizes aus dem maßgeblichen
   Speicher neu aufbauen.
5. Starten Sie RenoP ohne öffentlichen Verkehr und untersuchen Sie Startfehler.
6. Melden Sie sich an, listen Sie Repositorys auf und prüfen Sie repräsentative Paketdownloads.
7. Veröffentlichen und entfernen Sie ein Testpaket mit einem eng begrenzten Token.
8. Lassen Sie Verkehr erst wieder zu, nachdem Berechtigungen, Spiegel, Prüfungen, Kontingente, Vorschauen und
   Audit-Aufzeichnung geprüft wurden.

Nach einem Sicherheitsvorfall kann das Wiederherstellen gültiger Sitzungen und Tokens unerwünscht sein.
Widerrufen Sie Sitzungen, wechseln Sie API-Tokens und ersetzen Sie Datenbank-, Speicher-, OAuth-, SMTP-, Proxy-
und Signaturzugangsdaten entsprechend dem Umfang des Vorfalls.

## Ein Repository-Backend migrieren

Verwenden Sie RenoPs Repository-Verwaltung zur Migration, damit Repository-Zugriffe mit dem Backend-Wechsel
serialisiert werden. Bearbeiten Sie keine physischen Verzeichnisse, kopieren Sie keine Live-Objekte hinter RenoP
und schalten Sie die Konfiguration nicht um, bevor die Kopie geprüft wurde.

Erfassen Sie vor der Migration Paket- und Versionszahlen, Gesamtbytes, Repository-Richtlinien, Quell- und
Zieleinstellungen sowie freie Kapazität. Vergleichen Sie danach Listen und repräsentative Hashes, prüfen Sie
Lese- und Schreibzugriffe nativer Clients und behalten Sie die Quelle bis zum Ende der Abnahmefrist als
schreibgeschützte Rückfallkopie.

## Wiederherstellungsübungen durchführen

Definieren Sie Wiederherstellungspunkt- und Wiederherstellungszeitziele für den gesamten Dienst, nicht nur für die
Datenbank. Spielen Sie zumindest regelmäßig die neueste Sicherung in eine leere Umgebung ein und dokumentieren Sie:

- Beginn und Ende der Sicherung;
- Versionen von RenoP, Datenbank und Speicherdiensten;
- Wiederherstellungsdauer und manuelle Schritte;
- Ergebnisse der Paket-Lese- und Schreibprüfung für jedes aktivierte Format;
- fehlende Objekte, Berechtigungsfehler, veraltete DNS-Einträge oder Zertifikate sowie Folgemaßnahmen.

Eine nie zurückgespielte Sicherung bleibt eine ungeprüfte Annahme. Verlinken Sie das fertige Betriebshandbuch aus der
[Checkliste für den Produktionsbetrieb](./production-checklist.md) und halten Sie während eines Ausfalls eine
Offline-Kopie bereit.

S3-Inhaltsteilung speichert Nutzdaten im privaten Namensraum `.renop-content-v1`. Sichern Sie ihn gemeinsam mit den
Repository-Objekten und erhalten Sie den privaten Index, um Metadatenzugriffe nach einem Neustart zu reduzieren.
Der Index ist ein versionierter Strom von JSON-Datensätzen; ältere Snapshots bleiben lesbar. Siehe
[Repository-Konfiguration](/docs/configuration/repositories) für Deduplizierung und Wiederherstellungsverhalten.
