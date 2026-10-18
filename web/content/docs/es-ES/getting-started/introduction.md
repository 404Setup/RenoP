---
title: Introducción
order: 1
category: Primeros pasos
description: Clientes de paquetes, almacenamiento, bases de datos y permisos
---

# Introducción a RenoP

RenoP sirve repositorios de paquetes y archivos desde un proceso Go. La interfaz de gestión está integrada; los clientes
se conectan mediante sus propios protocolos. Configure cuentas, equipos, revisiones de publicación, almacenamiento y
réplicas en el mismo servidor.

## Protocolos compatibles

- **Maven / Gradle**: Dominios globales de publicación verificados, catálogos modernos, compatibilidad con la estructura
  clásica, rutas de clientes Maven 2, réplicas, Javadoc y verificación OpenPGP mediante firmas separadas.
- **Cargo**: Índice disperso, propiedad explícita de paquetes, publicación, búsqueda, retirada y restitución de
  versiones,
  réplicas y Cargodoc.
- **npm**: Reserva explícita de paquetes, versiones inmutables, paquetes privados con ámbito, etiquetas de distribución,
  equipos y réplicas.
- **Docker / OCI**: Distribution v2, reserva explícita de imágenes, equipos privados, blobs por fragmentos, montajes
  entre
  repositorios, manifiestos multiarquitectura y réplicas de registros externos.
- **Conan / Conda**: Publicación nativa, inspección de metadatos, descargas de clientes y control de acceso al
  repositorio.
- **APK / apt / rpm-yum**: Incorporación de paquetes nativos, índices de paquetes y firma configurable del repositorio.
- **Files**: Almacenamiento de archivos reemplazables sin estructura, con réplicas y sin metadatos Maven generados ni
  flujo de firmas.

## Almacenamiento y bases de datos

- **Almacenamiento**: Disco local con transferencias en flujo o almacenamiento compatible con S3 específico de cada
  repositorio.
- **Base de datos**: SQLite integrado por defecto, además de MySQL, PostgreSQL y ClickHouse nativo externos.
- **Consistencia**: Las barreras de repositorio coordinan cargas, eliminaciones, confirmaciones de réplicas, publicación
  GPG y cambios de motor o almacenamiento sin cargar objetos grandes enteros en memoria.

## Funciones principales

| Función                    | Descripción                                                                                                                             |
|:---------------------------|:----------------------------------------------------------------------------------------------------------------------------------------|
| **Un solo servicio**       | Interfaz y API de protocolos integradas, sin un entorno de ejecución de aplicaciones separado                                           |
| **Identidad global**       | Perfiles públicos por nombre de usuario respaldados por identificadores internos inmutables                                             |
| **Acceso detallado**       | Permisos de repositorio, equipos de paquetes y dominios L0-L4 y tokens de API con ámbito y caducidad                                    |
| **Publicación verificada** | Propiedad de dominios Maven, comprobación de conflictos externos y cuarentena OpenPGP opcional                                          |
| **Operaciones**            | Instalación como servicio nativo, mantenimiento programado, auditoría y mensajes duraderos y actualizaciones in situ                    |
| **Protección**             | Flujos acotados, límites de solicitudes, bloqueos por anomalías, validación de proxies de confianza y visores de documentación aislados |

## Mapa de documentación

- [Instalación](./install.md) — Paquetes de distribución, selección de plataforma y compilación del código fuente
- [Inicio rápido](./quickstart.md) — Primer arranque, creación del administrador y repositorios
- [Modelo de seguridad](../security/security-model.md) — Límites de identidad, autorización y publicación
- [Configuración](../configuration/overview.md) — Ajustes validados y sustituciones mediante variables de entorno
- [Maven y Gradle](../guides/maven-client.md) — Dominios verificados y configuración de clientes JVM
- [Cargo](../guides/cargo-registry.md) — Registro disperso y ciclo de vida de los crates
- [Docker y OCI](../guides/docker-registry.md) — Reserva de imágenes, autenticación, publicación y descarga
- [Registro npm](../guides/npm-registry.md) — Reserva de paquetes, configuración de clientes, publicación y equipos
