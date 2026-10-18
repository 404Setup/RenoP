---
title: Arquitectura de almacenamiento
order: 3
category: Despliegue
description: Sistema de archivos local y almacenamiento de objetos compatible con S3 por repositorio
---

# Arquitectura de almacenamiento

RenoP admite disco local y servicios de objetos compatibles con S3. Cada repositorio elige su backend; la barrera del
repositorio serializa los cambios de backend con las operaciones activas.

## Sistema de archivos local

La raíz es `storage_path` en los ajustes del sistema; su valor predeterminado es `storage`.

### Organización

- **Maven/files**: `{storage_path}/{repo}/{path}`
- **Cargo**: Los índices y archivos permanecen aislados bajo el directorio del repositorio.
- **Docker**: Los blobs, manifiestos y referencias se aíslan y validan por imagen.

Los nombres físicos son detalles de implementación. Usa las API de los protocolos en vez de modificar los directorios
directamente.

### Fiabilidad de las escrituras

- Las cargas usan archivos temporales acotados y validan tamaño, resumen y política antes de confirmar.
- La publicación final es atómica cuando lo permite el sistema de archivos.
- Las confirmaciones de réplicas, eliminaciones, migraciones y publicaciones GPG se sincronizan con los cambios de
  backend.

---

## Almacenamiento de objetos compatible con S3

S3 resulta adecuado para almacenamiento gestionado. Operar con varios nodos también exige una base de datos externa
y una coordinación acorde con las garantías de RenoP; S3 por sí solo no convierte un proceso en un clúster.

### Proveedores

- **AWS S3**
- **MinIO**
- **Cloudflare R2**
- Cualquier servicio que implemente la API S3 requerida.

### Ejemplo de migración antigua

Las definiciones de repositorios forman parte de la copia de la base de datos. El YAML antiguo solo se importa cuando
todavía no hay configuración de repositorios en la base de datos y no puede sustituir una instantánea existente.
Conserva por separado cualquier archivo de migración si necesitas volver a una versión anterior de RenoP.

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

Crea primero el bucket. Las credenciales necesitan acceso de lectura, escritura, listado y eliminación bajo
`key_prefix`. Usa TLS y un gestor de secretos; nunca incluyas claves de acceso en Git.

### Modos de descarga

- **Transferencia a través del servidor (`redirect_downloads: false`)**: RenoP autoriza y transmite los datos S3 al
  cliente. El bucket puede seguir siendo privado y no se expone su URL.
- **Redirección directa (`redirect_downloads: true`)**: RenoP autoriza y devuelve `302 Found` hacia una URL prefirmada
  de corta duración, reduciendo el ancho de banda de RenoP.

La compartición de contenido S3 guarda los datos en el espacio privado `.renop-content-v1`. Inclúyelo con los objetos
de los repositorios en las copias y conserva el índice privado para reducir lecturas de metadatos tras reiniciar.
El índice es un flujo versionado de registros JSON; las instantáneas antiguas siguen siendo legibles.
Consulta la [configuración de repositorios](/docs/configuration/repositories) para la deduplicación y recuperación.
