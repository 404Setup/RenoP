---
title: Cache-Backends
order: 5
category: Konfiguration
description: Speicher-, Redis- und Valkey-Caches mit sicherer Invalidierung von Zugangsdaten
---

# Cache-Backends

RenoP verwendet standardmäßig Caches im Arbeitsspeicher. Administratoren können in den Diensteinstellungen
Redis oder Valkey auswählen. Ein Wechsel des Backends wird nach einem Neustart wirksam.

## Konfiguration

```yaml
cache:
  mode: memory
  address: localhost:6379
  username: ""
  password: ""
  database: 0
  tls: false
  timeout_ms: 1000
```

`mode` akzeptiert `memory`, `redis` oder `valkey`. Verwenden Sie für `address` die Form `host:port`,
bei IPv6-Adressen mit eckigen Klammern um den Host. Der Benutzername ist optional; Passwortauthentifizierung
und TLS werden unterstützt. TLS prüft das Serverzertifikat. Die Datenbanknummer muss zwischen 0 und 65535 liegen
und auf dem gewählten Dienst vorhanden sein. `timeout_ms` akzeptiert 10–10000 Millisekunden und gilt für Verbindung,
Warten auf den Pool sowie Lese- und Schreibvorgänge. Der Pool hat höchstens acht Verbindungen.
Bei konfiguriertem externen Modus verlangt der Start einen erreichbaren externen Cache.

## Zwischengespeicherte Daten

Das Backend gilt für Artefaktmetadaten, geparste Maven-Metadaten, Authentifizierungsergebnisse, Datenbankabfragen
zu Konten, Sitzungen, Profilen und Identitäten, abgeleitete Repository-Cache-Richtlinien, Upstream-Docker-Tokens
und SPA-Assets. Auch die erzeugte HTML-Hülle verwendet das gewählte Backend.
Datenbankspeicherung, aktive Sitzungen, Sperren, Sockets und Worker behalten ihre bisherigen Zuständigkeiten und
Persistenz.

Externe Werte werden mit einem prozessprivaten Schlüssel verschlüsselt und authentifiziert.
Cache-Schlüssel sind undurchsichtig und enthalten weder Zugangsdaten noch Anfragepfade.
Lokale Indizes behalten die für begrenzte Verdrängung und gezielte Invalidierung benötigten Felder.
Ein Widerruf verwirft diese Referenzen auch dann, wenn das Löschen im externen Cache scheitert;
veraltete laufende Authentifizierungsabfragen können einen invalidierten Cache nicht erneut füllen.

Bestehende Cache-Kapazitäten und logische Ablaufregeln bleiben wirksam. Die Kapazität für Dateiinhalte folgt
weiterhin `server.file_cache_size_mb`. Jeder externe Wert ist auf 2 MiB begrenzt und läuft innerhalb von 24 Stunden ab;
Datei-, Richtlinien- und SPA-Einträge nach einer Stunde. Konfigurieren Sie Speicherlimit und Verdrängungsregeln
des Cache-Servers für das gewünschte Gesamtbudget. RenoP ändert keine gemeinsam genutzten Servereinstellungen.

Neustart, Verdrängung, fehlender Eintrag, ungültiger Geheimtext oder Verbindungsfehler führen zu einem Rückgriff
auf die zuständige Datenbank, den Speicher oder den Generator. Nach Verbindungsfehlern wird der gemeinsame Cache
fünf Sekunden umgangen, bevor ein neuer Versuch erfolgt. Ein RenoP-Neustart erzeugt einen neuen Namensraum
und Schlüssel; alte Werte laufen von selbst ab. Kein Cache-Wert ist maßgeblich.

## Verwaltungs-API

```http
GET /api/settings/cache
PUT /api/settings/cache
POST /api/settings/cache/test
```

Diese Endpunkte verlangen einen Systemadministrator oder ein berechtigtes `admin:settings`-Token.
GET- und PUT-Antworten geben das gespeicherte Passwort niemals zurück.
`password_configured` zeigt an, ob eines vorhanden ist; `restart_required: true` bedeutet, dass RenoP neu gestartet
werden muss. Ein leeres Passwort erhält das gespeicherte Passwort; `clear_password: true` entfernt es.

PUT akzeptiert die oben gezeigten Felder. Der Testendpunkt nimmt dieselben Einstellungen an, behält ein ausgelassenes
Passwort bei und prüft die Verbindung, ohne zu speichern. Anfragekörper sind auf 8 KiB begrenzt.
Stabile Fehler sind unter anderem `cache_settings_invalid`, `cache_settings_save_failed` und `cache_connection_failed`.

Das Cache-Konto benötigt PING-, SET-, GETRANGE- und DEL-Zugriff auf `renop:*` sowie die vom Server erforderlichen
Befehle zur Authentifizierung und Datenbankauswahl. Sentinel- und Clustererkennung werden hier nicht konfiguriert.

Read-through-Caches der Datenbank führen gleichzeitige externe Abfragen und Fehlzugriffe zusammen.
Externe Ein-/Ausgabe findet außerhalb der Shard-Sperren statt. Die Invalidierung trennt neue Anfragen von älteren
laufenden Abfragen und verhindert die erneute Ablage veralteter Werte. Der Widerruf von Zugangsdaten stützt sich
weiterhin auf begrenzte lokale Invalidierungsmetadaten.

Negative Indexabfragen und geparste native Indexdatensätze verwenden ebenfalls das gewählte Backend.
Die Zuordnung von Dateien und Verzeichnissen, Sperren ausstehender Veröffentlichungen und private Inhaltsreferenzen
bleiben lokal maßgeblich. Ein Cache-Fehler wird zu einem Fehlzugriff; er kann weder installierte Dateien entfernen
noch ausstehende Veröffentlichungen offenlegen.

Cache-Schlüssel und Eintragsmetadaten besitzen ein eigenes begrenztes Budget mit mindestens 4 KiB.
Leere Werte und lange Pfade können die Verdrängung nicht umgehen.
