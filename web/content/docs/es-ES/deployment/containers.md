---
title: Contenedores
order: 7
category: Despliegue
description: Ejecuta RenoP con Docker, Podman o Kubernetes
---

# Contenedores

## Ejecutar

Las compilaciones de distribución publican `mvnc.pkg.one/oci/renop:<version>` y `:latest` para Linux amd64 y arm64.
La imagen reutiliza los ejecutables de distribución y se ejecuta con UID/GID 65532.

```bash
docker run -d --name renop --restart unless-stopped --stop-timeout 90 \
  -p 3000:3000 -v renop-data:/data mvnc.pkg.one/oci/renop:latest
docker logs renop
```

Abre `http://localhost:3000`. La contraseña inicial del administrador se imprime una sola vez en los registros,
salvo que se defina `RENOP_DEFAULT_ADMIN_PASSWORD` en el primer arranque. Para Podman, sustituye `docker` por `podman`.

En macOS, utiliza la imagen Linux mediante Docker Desktop, Podman machine, Colima, OrbStack, Rancher Desktop o
Apple container. La imagen define `RENOP_CONTAINER=1` incluso si el entorno oculta los marcadores habituales de
contenedor.

## Datos persistentes

Monta un volumen escribible en `/data`. Contiene `renop-settings.db`, la base SQLite, índices, paquetes y otras rutas
relativas de almacenamiento. Los montajes de directorio deben permitir escribir al UID/GID 65532; Podman sobre
SELinux puede requerir `:Z`. Monta la carpeta completa para que SQLite pueda crear sus diarios.

`RENOP_SETTINGS_DB` y `RENOP_INDEX` apuntan por defecto a archivos dentro de `/data`. Una raíz de solo lectura también
requiere `/tmp` escribible, por ejemplo `--read-only --tmpfs /tmp`. Conserva el volumen al sustituir el contenedor
y haz una copia antes de actualizar.

## Actualización y apagado

La detección de contenedores desactiva comprobaciones automáticas, actualizaciones del ejecutable en línea y sin
conexión, instalación como servicio y reinicios internos. Actualiza mediante el entorno de contenedores.
SIGTERM drena solicitudes HTTP, tareas de fondo y estado de la base de datos. Permite 90 segundos para el apagado.

```bash
docker pull mvnc.pkg.one/oci/renop:latest
docker stop --time 90 renop
docker rm renop
docker run -d --name renop --restart unless-stopped --stop-timeout 90 \
  -p 3000:3000 -v renop-data:/data mvnc.pkg.one/oci/renop:latest
```

Usa una etiqueta de versión o resumen de imagen concretos cuando necesites una versión fija.
Las migraciones de configuración pueden exigir restaurar la copia correspondiente para revertir.

## Kubernetes

Con SQLite o almacenamiento local usa una réplica, volumen persistente y estrategia `Recreate`. Este fragmento
presupone un PVC `renop-data` existente; añade los metadatos y selectores habituales del Deployment.
Adapta la sonda si cambias el puerto o habilitas TLS en la aplicación.

```yaml
spec:
  replicas: 1
  strategy:
    type: Recreate
  template:
    spec:
      terminationGracePeriodSeconds: 90
      securityContext:
        runAsNonRoot: true
        runAsUser: 65532
        runAsGroup: 65532
        fsGroup: 65532
      containers:
        - name: renop
          image: mvnc.pkg.one/oci/renop:latest
          ports:
            - containerPort: 3000
          readinessProbe:
            httpGet:
              path: /api/status/hash
              port: 3000
          volumeMounts:
            - name: data
              mountPath: /data
      volumes:
        - name: data
          persistentVolumeClaim:
            claimName: renop-data
```

## Compilar localmente

Usa el entorno Go personalizado del repositorio, Node.js 26+, la versión fijada de pnpm y protoc. Prepara los
recursos una sola vez y compila cada arquitectura. Dockerfile empaqueta ejecutables de `container-bin/<arch>/renop`;
no descarga un ejecutable ajeno ni recompila con otra cadena de herramientas Go.

```powershell
./build.ps1 -PrepareOnly
foreach ($arch in 'amd64', 'arm64') {
    New-Item -ItemType Directory -Path "container-bin/$arch" -Force | Out-Null
    Push-Location "container-bin/$arch"
    try { ../../build.ps1 -Target "linux/$arch" -SkipPreparation -nb }
    finally { Pop-Location }
}
docker buildx build --platform linux/amd64 --load -t renop:local .
```
