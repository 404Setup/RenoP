---
title: Inicio rápido
order: 3
category: Primeros pasos
description: Primer arranque, creación del administrador, comprobación de estado y repositorios
---

# Inicio rápido

## Iniciar el servidor

En el primer arranque, RenoP crea el superadministrador `admin` en la base de datos. Establece su contraseña
explícitamente:

```bash
# Linux / macOS
RENOP_DEFAULT_ADMIN_PASSWORD='your-admin-password' ./renop

# Windows (PowerShell)
$env:RENOP_DEFAULT_ADMIN_PASSWORD='your-admin-password'
.\renop.exe
```

Si no defines la variable, RenoP genera una contraseña aleatoria y la muestra una sola vez en la salida estándar.
Guárdala inmediatamente y abre `http://localhost:3000`. Por defecto escucha en `0.0.0.0:3000`; en producción usa TLS
o un proxy inverso de confianza.

## Crear repositorios

Una instalación nueva empieza sin repositorios. Inicia sesión como administrador y crea cada repositorio explícitamente
desde su administración. Elige nombre, protocolo, visibilidad, almacenamiento y política de publicación antes de
configurar los clientes. Nombres como `releases`, `snapshots` y `private` son ejemplos, no rutas creadas
automáticamente.
Los repositorios Maven, npm, Cargo, Docker, Conan, Conda, APK, apt, rpm/yum y `files` comparten esta configuración
explícita.

Las definiciones se guardan en la base de datos de la aplicación. Un `repositories.yaml` existente se importa únicamente
si todavía no hay ajustes de repositorios confirmados en esa base de datos, y después se archiva. Un conjunto vacío
guardado intencionadamente permanece vacío tras reiniciar. Editar el YAML archivado no cambia la configuración activa.

Las imágenes Docker y los paquetes npm deben reservarse en la página del repositorio antes de publicar desde el cliente.
Los nombres Cargo solo se crean después de superar la comprobación de conflictos externos. Además, publicar en Maven
requiere un dominio verificado desde el menú de la cuenta.

## Comprobar el estado

```bash
curl -s http://localhost:3000/api/status/health
# Output: "UP"
```

Usa `/api/status/instance` para las métricas de ejecución en protobuf. Una comprobación satisfactoria solo confirma
que el proceso atiende solicitudes; verifica la base de datos y el almacenamiento mediante una operación autenticada
real antes de aceptar tráfico de producción.

## Variables de entorno importantes

| Variable                       | Valor predeterminado  | Finalidad                                                                |
|:-------------------------------|:----------------------|:-------------------------------------------------------------------------|
| `RENOP_SETTINGS_DB`            | `renop-settings.db`   | Ruta de configuración principal                                          |
| `RENOP_REPOSITORIES`           | `repositories.yaml`   | Ruta de importación antigua; se ignora tras inicializar la base de datos |
| `RENOP_INDEX`                  | `index.json`          | Ruta de la instantánea persistente del índice de archivos                |
| `RENOP_DEFAULT_ADMIN_PASSWORD` | Generada una sola vez | Contraseña inicial de `admin` cuando la cuenta no existe                 |

Las cuentas, sesiones, equipos, tokens de API, registros de auditoría y mensajes son datos de la base de datos y no
tienen variables de ruta YAML.

## Siguientes pasos

- [Resumen de configuración](../configuration/overview.md) — TLS, base de datos, proxy, vistas previas y actualizador
- [Repositorios y réplicas](../configuration/repositories.md) — Motores, visibilidad, orígenes externos, migración y S3
- [Maven y Gradle](../guides/maven-client.md) — Verificar un dominio de publicación y configurar clientes JVM
- [Registro Cargo](../guides/cargo-registry.md) — Crear un repositorio Cargo y publicar crates
- [Registro Docker](../guides/docker-registry.md) — Crear imágenes antes de publicar y configurar Docker o Podman
- [Registro npm](../guides/npm-registry.md) — Reservar paquetes y configurar clientes compatibles con npm
