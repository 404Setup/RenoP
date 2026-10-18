---
title: Status- und Telemetrie-API
order: 9
category: API-Referenz
description: Öffentlicher Zustand, Laufzeitmetriken, Snapshots und geschützte Diagnose
---

# Status- und Telemetrie-API

Statusantworten verwenden Protobuf, wo angegeben. Zustand und Laufzeitstatus sind öffentlich;
Speicherdiagnosen verlangen einen Manager und beim Prozessstart aktiviertes `server.debug_mode`.

Schemabasierte Statusendpunkte liefern binäres Protobuf. `Accept: application/json` ändert dieses Format nicht.
Speichern Sie die Antwort in eine Datei und dekodieren Sie sie mit `InstanceStatus` aus dem passenden Schema.
Die folgenden Beispiele zeigen dekodierte logische Werte; Zustandstext und Profilerdownloads behalten ihre eigenen
Formate.

```sh
curl --fail -H "Accept: application/x-protobuf" -o instance-status.pb http://localhost:3000/api/status/instance
```

## Zustand und Frontend-Hash

- **Zustand**: `GET /api/status/health` liefert `"UP"`, solange der Prozess Anfragen bedient.
- **Frontend-Hash**: `GET /api/status/hash` liefert den Hash eingebetteter Assets für die Erkennung nötiger Neuladungen.

## Aktueller Instanzstatus

- **Pfad**: `GET /api/status/instance`
- **Format**: Protobuf `InstanceStatus`.
- **Inhalt**: Version, Laufzeit, RSS-/VSS-Speicher, Plattenbelegung, Goroutinen, CPU-Topologie, Fehleranzahl,
  Debugzustand und Updater-Zustand.

### Dekodiertes Beispiel

```json
{
  "version": "1.0.0",
  "uptime": 86400,
  "used_memory": 33554432,
  "vss_memory": 268435456,
  "renop_used_disk": 5242880000,
  "disk_used": 107374182400,
  "disk_total": 536870912000,
  "used_threads": 24,
  "logical_cores": 16,
  "failures_count": 0,
  "debug_mode": false
}
```

## Historische Snapshots und Diagnose

- **Snapshots**: `GET /api/status/snapshots` liefert Protobuf `StatusSnapshotList`. Messwerte enthalten Zeitstempel,
  Speicher, Goroutinen, offene Dateien und VSS-Werte.
- **Heap-Profil**: `GET /api/debug/memory/heap` (`?gc=0` überspringt die standardmäßige GC).
- **Allokationsprofil**: `GET /api/debug/memory/allocs`.
- **Goroutinenprofil**: `GET /api/debug/memory/goroutine`.
- **Laufzeitaufteilung**: `GET /api/debug/memory/runtime` (`?gc=1` führt vorher GC aus).

```json
{
  "snapshots": [
    {
      "timestamp": 1787731200000,
      "used_memory": 33554432,
      "used_threads": 24,
      "open_files": 18,
      "vss_memory": 268435456
    }
  ]
}
```

Binäre pprof-Antworten lassen sich mit `go tool pprof` oder Speedscope öffnen.
Diagnoserouten liefern `403`, wenn der Debugmodus beim Prozessstart nicht aktiv war, auch für Administratoren.
