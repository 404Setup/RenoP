---
title: Container
order: 7
category: Bereitstellung
description: RenoP mit Docker, Podman oder Kubernetes betreiben
---

# Container

## Starten

Release-Builds veröffentlichen `mvnc.pkg.one/oci/renop:<version>` und `:latest` für Linux amd64 und arm64.
Das Image verwendet die Release-Programme und läuft mit UID/GID 65532.

```bash
docker run -d --name renop --restart unless-stopped --stop-timeout 90 \
  -p 3000:3000 -v renop-data:/data mvnc.pkg.one/oci/renop:latest
docker logs renop
```

Öffnen Sie `http://localhost:3000`. Beim ersten Start wird das anfängliche Administratorpasswort einmal in den
Protokollen ausgegeben, sofern `RENOP_DEFAULT_ADMIN_PASSWORD` nicht gesetzt wurde. Für Podman ersetzen Sie
`docker` durch `podman`.

Unter macOS können Sie das Linux-Image mit Docker Desktop, Podman machine, Colima, OrbStack, Rancher Desktop
oder Apple container verwenden. Das Image setzt `RENOP_CONTAINER=1`, auch wenn die Laufzeit übliche
Containerkennzeichen verbirgt.

## Dauerhaft gespeicherte Daten

Binden Sie unter `/data` ein beschreibbares Volume ein. Es enthält `renop-settings.db`, die SQLite-Datenbank,
den Index, Pakete und andere relative Speicherpfade. Bind-Mounts müssen für UID/GID 65532 beschreibbar sein;
Podman auf SELinux-Systemen benötigt gegebenenfalls `:Z`. Binden Sie das Verzeichnis ein, damit SQLite seine
Journaldateien anlegen kann.

`RENOP_SETTINGS_DB` und `RENOP_INDEX` verweisen standardmäßig auf Dateien in `/data`. Ein schreibgeschütztes
Root-Dateisystem benötigt zusätzlich ein beschreibbares `/tmp`, beispielsweise mit `--read-only --tmpfs /tmp`.
Behalten Sie das persistente Volume beim Ersetzen des Containers bei und sichern Sie es vor einem Upgrade.

## Upgrade und Herunterfahren

Bei erkannter Containerumgebung sind automatische Updateprüfungen, Online-/Offlineupdates des Programms,
Dienstinstallation und prozessinterne Neustarts deaktiviert. Aktualisieren Sie über die Containerlaufzeit.
SIGTERM beendet laufende HTTP-Anfragen, Hintergrundaufgaben und Datenbankarbeiten geordnet.
Räumen Sie für das Herunterfahren 90 Sekunden ein.

```bash
docker pull mvnc.pkg.one/oci/renop:latest
docker stop --time 90 renop
docker rm renop
docker run -d --name renop --restart unless-stopped --stop-timeout 90 \
  -p 3000:3000 -v renop-data:/data mvnc.pkg.one/oci/renop:latest
```

Verwenden Sie einen konkreten Versionstag oder Image-Digest, wenn die Bereitstellung eine feste Version verlangt.
Nach einer Konfigurationsmigration kann für einen Rollback die Wiederherstellung der passenden Sicherung nötig sein.

## Kubernetes

Verwenden Sie bei SQLite und lokalem Speicher eine einzelne Replik mit persistentem Volume und `Recreate`.
Der folgende Deployment-Ausschnitt setzt einen vorhandenen PVC namens `renop-data` voraus. Ergänzen Sie Ihre
üblichen Deployment-Metadaten und Selektoren. Passen Sie die Probe an, wenn Sie den Port ändern oder Anwendung-TLS
aktivieren.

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

## Lokal bauen

Verwenden Sie die angepasste Go-Laufzeit des Projekts, Node.js 26 oder neuer, die festgelegte pnpm-Version und protoc.
Bereiten Sie die Quellen einmal vor und kompilieren Sie anschließend jede Containerarchitektur.
Die Dockerfile verpackt Programme aus `container-bin/<arch>/renop`; sie lädt kein fremdes Programm herunter
und baut nicht mit einer anderen Go-Toolchain.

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
