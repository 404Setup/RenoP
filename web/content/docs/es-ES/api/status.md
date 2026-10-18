---
title: API de estado y telemetría
order: 9
category: Referencia API
description: Estado público, métricas, instantáneas y diagnósticos protegidos
---

# API de estado y telemetría

Las respuestas usan protobuf donde se indica. Estado y métricas son públicos; diagnósticos de memoria exigen
administrador y `server.debug_mode` activo al arrancar.

Las rutas con esquema devuelven protobuf binario. `Accept: application/json` no lo cambia.
Guarda y decodifica con `InstanceStatus` del esquema correspondiente. Ejemplos muestran valores lógicos;
texto de estado y perfiles conservan su formato propio.

```sh
curl --fail -H "Accept: application/x-protobuf" -o instance-status.pb http://localhost:3000/api/status/instance
```

## Estado y resumen de interfaz

- **Estado**: `GET /api/status/health` devuelve `"UP"` mientras el proceso atiende solicitudes.
- **Resumen de interfaz**: `GET /api/status/hash` devuelve el resumen de recursos integrados para detectar recargas.

## Estado actual de la instancia

- **Ruta**: `GET /api/status/instance`.
- **Formato**: Protobuf `InstanceStatus`.
- **Contenido**: Versión, tiempo activo, memoria RSS/VSS, disco, goroutines, topología CPU, fallos,
  depuración y estado del actualizador.

### Ejemplo decodificado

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

## Instantáneas y diagnósticos

- **Instantáneas**: `GET /api/status/snapshots` devuelve `StatusSnapshotList` con hora, memoria, goroutines,
  archivos abiertos y VSS.
- **Perfil de heap**: `GET /api/debug/memory/heap`; `?gc=0` omite GC predeterminado.
- **Asignaciones**: `GET /api/debug/memory/allocs`.
- **Goroutines**: `GET /api/debug/memory/goroutine`.
- **Desglose de ejecución**: `GET /api/debug/memory/runtime`; `?gc=1` ejecuta GC antes.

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

Abre pprof binario con `go tool pprof` o Speedscope. Las rutas devuelven `403` si la depuración no estaba
activa al arrancar, incluso para administradores.
