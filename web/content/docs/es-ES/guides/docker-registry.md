---
title: Registro Docker y OCI
order: 3
category: Guías
description: Crea imágenes y usa Docker, Podman, containerd o nerdctl con RenoP
---

# Guía del registro Docker y OCI

Crea un repositorio con formato `docker` y cada imagen de destino antes de publicar. Los ejemplos usan
`containers` y la imagen `team/service`, formando el nombre de registro `containers/team/service`.

## Acceso y transporte

```bash
docker login localhost:3000
# Username: admin
# Password: <your_password_or_API_token>
```

Usa un token de API dedicado: `repository:read` para descargar, `repository:publish` para publicar,
`repository:delete` para eliminación remota, `package:create` para reservar imágenes mediante la administración
y `team:manage` para colaboradores. El token Docker temporal solo recibe acciones permitidas por sus ámbitos,
destinos y la política L0-L4 actual de la imagen.

Los registros de producción deben usar HTTPS. Solo para pruebas HTTP locales, configura Docker explícitamente:

```json
{
  "insecure-registries": ["localhost:3000"]
}
```

Reinicia Docker tras cambiar `daemon.json`. Podman y containerd tienen ajustes equivalentes de confianza del registro.

## Crear, etiquetar y publicar

Abre el repositorio `containers`, crea `team/service` y elige visibilidad pública o privada. Las imágenes privadas
no conceden acceso L0 implícito; añade lectores o colaboradores al equipo. Los componentes de los nombres usan
minúsculas.

La creación devuelve conflicto si el nombre existe localmente o en un origen externo habilitado aplicable.
Si la comprobación externa es inconcluyente, RenoP no reserva el nombre. Las imágenes descubiertas mediante réplicas
siguen siendo de solo descarga.

```bash
# Tag local image
docker tag service:latest localhost:3000/containers/team/service:1.0.0

# Push image to RenoP
docker push localhost:3000/containers/team/service:1.0.0
```

RenoP rechaza permisos de publicación en tokens, inicios de carga de blobs y manifiestos hasta que exista la imagen.
Se pueden reintentar fragmentos tras fallar una solicitud de administración sin repetir el acceso ni abrir otro diálogo.

Con cualquiera de las políticas de revisión, crear una imagen devuelve `202 Accepted` y no reserva el nombre hasta
su aprobación. Con `new_packages`, las publicaciones posteriores son normales. Con `every_version`, cada manifiesto
también recibe un identificador de revisión aceptada y no aparece en descargas, etiquetas ni catálogos. La aprobación
vuelve a comprobar editor y blobs referenciados antes de publicar la etiqueta atómicamente. El rechazo descarta
solo el manifiesto virtual; mantiene blobs compartidos y etiquetas existentes. Las réplicas externas omiten la revisión.

## Descargar y ejecutar

```bash
# Pull image
docker pull localhost:3000/containers/team/service:1.0.0

# Run container
docker run -d -p 8080:8080 localhost:3000/containers/team/service:1.0.0
```

Las imágenes públicas admiten lectura anónima. Las privadas exigen pertenencia L0-L4 explícita o acceso administrativo.
El acceso a blobs está limitado por imagen: conocer un resumen de otra imagen no concede acceso.

## Comportamiento OCI

- **Multiarquitectura**: Las listas de manifiestos e índices OCI pueden referenciar amd64, arm64 y otras plataformas.
- **Cargas por fragmentos**: Los blobs grandes admiten flujos POST/PATCH/PUT reanudables y almacenamiento temporal
  acotado.
- **Montajes entre repositorios**: Exigen lectura en el origen y escritura en un destino creado previamente.
- **Eliminación**: Eliminar etiquetas, manifiestos o imágenes exige capacidad del token y autorización sobre imagen y
  repositorio.
- **Réplicas**: Las respuestas externas se transmiten en flujo y catalogan con su origen; las imágenes replicadas no
  admiten publicación.

Las páginas de imágenes muestran motivos de bloqueo públicos y traducidos. El personal puede bloquear una imagen o
un resumen de manifiesto inmutable. Los bloqueos por resumen abarcan etiquetas y contenido multiarquitectura referido.
Los de escritura congelan cambios; los de lectura mantienen metadatos para personal y colaboradores, pero bloquean
descargas y montajes para todos. Los bloqueos del sistema o heredados permanecen hasta liberarse su origen.
Una actualización tras cambiar el bloqueo se descarta si ya has navegado a otra página.
