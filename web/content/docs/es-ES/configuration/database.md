---
title: Configuración de base de datos
order: 3
category: Configuración
description: Conexiones y grupos de conexiones de SQLite, MySQL, PostgreSQL y ClickHouse
---

# Configuración de base de datos

La base de datos de la aplicación guarda cuentas, permisos, tokens de API, sesiones, repositorios, auditorías y
mensajes. Elija el controlador y la conexión en los ajustes de administrador. El YAML siguiente describe campos
guardados: no es un archivo de configuración que deba crear. Los ajustes privados y las claves permanecen por separado
en `renop-settings.db`.

## SQLite, opción predeterminada

RenoP incluye SQLite sin configuración externa:

```yaml
database:
  driver: "sqlite3"
  dsn: "renop.db"
  max_open_conns: 25
  max_idle_conns: 25
  conn_max_lifetime_sec: 300
```

- `dsn` puede ser una ruta relativa o absoluta al archivo.
- Inicializa tablas automáticamente y activa WAL para alta concurrencia.

## MySQL 8.0+

Elija MySQL si la base de datos de la aplicación debe ejecutarse como un servicio independiente. Este ejemplo de
conexión no es una guía para varias instancias.

```yaml
database:
  driver: "mysql"
  dsn: "renop_user:password@tcp(127.0.0.1:3306)/renop_db?charset=utf8mb4&parseTime=True&loc=Local"
  max_open_conns: 50
  max_idle_conns: 10
  conn_max_lifetime_sec: 600
```

### Requisitos de MySQL

- Se recomienda MySQL 8.0 o posterior.
- Usa `utf8mb4` con intercalación `utf8mb4_unicode_ci` o `utf8mb4_0900_ai_ci`.
- Las migraciones se ejecutan automáticamente al conectar por primera vez.

## PostgreSQL

RenoP admite PostgreSQL mediante `jackc/pgx/v5`:

```yaml
database:
  driver: "postgres"
  dsn: "postgres://renop_user:password@127.0.0.1:5432/renop_db?sslmode=disable"
  max_open_conns: 50
  max_idle_conns: 10
  conn_max_lifetime_sec: 600
```

### Formatos de DSN

PostgreSQL admite URI o pares clave-valor:

- **URI**: `postgres://username:password@host:port/dbname?sslmode=disable`
- **Clave-valor**: `host=127.0.0.1 port=5432 user=renop_user password=password dbname=renop_db sslmode=disable`

## ClickHouse 26.9+

RenoP usa la API nativa `clickhouse.Open` de `clickhouse-go/v2`, no el adaptador `database/sql`. Cree la base de datos
de la aplicación antes de iniciar RenoP:

```yaml
database:
  driver: "clickhouse"
  dsn: "clickhouse://renop_user:password@127.0.0.1:9000/renop_db?compress=lz4"
  max_open_conns: 8
  max_idle_conns: 4
  conn_max_lifetime_sec: 600
```

La compilación oficial debe incluir `EmbeddedRocksDB`. RenoP crea tablas clave-valor mutables con claves compuestas
materializadas sin colisiones y traduce actualizaciones a modificaciones nativas síncronas. Como ClickHouse 26.9
no tiene transacciones de varias sentencias, serializa escrituras y guarda instantáneas persistentes por fila;
una transacción interrumpida se revierte desde su diario en el siguiente arranque. Este modo no admite ClickHouse
Cloud. La versión del controlador Go se fija en `go.mod`. Antes del despliegue, valide la versión elegida de ClickHouse
con pruebas de contrato en una base de datos aislada.

## Parámetros del grupo de conexiones

| Parámetro               | Predeterminado | Descripción                                                    |
|:------------------------|:---------------|:---------------------------------------------------------------|
| `max_open_conns`        | `25`           | Máximo de conexiones abiertas                                  |
| `max_idle_conns`        | `25`           | Máximo de conexiones inactivas del grupo                       |
| `conn_max_lifetime_sec` | `300`          | Vida máxima en segundos antes de reciclar conexiones inactivas |
