---
title: Contentores
order: 7
category: Implementação
description: Execute RenoP com Docker, Podman ou Kubernetes
---

# Contentores

## Executar

As compilações de lançamento publicam
`mvnc.pkg.one/oci/renop:<version>` e `:latest` para Linux amd64
e arm64. A imagem reutiliza os executáveis de lançamento e é
executada como UID/GID 65532.

```bash
docker run -d --name renop --restart unless-stopped --stop-timeout 90 \
  -p 3000:3000 -v renop-data:/data mvnc.pkg.one/oci/renop:latest
docker logs renop
```

Abra `http://localhost:3000` . A palavra-passe inicial do
administrador é impressa uma vez nos registos, a menos que
`RENOP_DEFAULT_ADMIN_PASSWORD` seja fornecido no primeiro
arranque. Com Podman, substitua `docker` por `podman` .

No macOS, utilize a imagem Linux em Docker Desktop, máquina
Podman, Colima, OrbStack, Rancher Desktop ou contentor Apple. A
imagem define `RENOP_CONTAINER=1` , incluindo quando o tempo de
execução oculta os marcadores de contentor padrão.

## Dados persistentes

Monte um volume gravável em `/data` . Contém `renop-settings.db`
, a base de dados SQLite, o índice, os pacotes e outros caminhos
de armazenamento relativos. As montagens de ligação devem ser
graváveis ​​pelo UID/GID 65532; Podman em hosts SELinux pode
exigir `:Z` . Monte o diretório para que o SQLite possa criar os
seus ficheiros de diário.

`RENOP_SETTINGS_DB` e `RENOP_INDEX` são padrão para ficheiros
dentro de `/data` . Um sistema de ficheiros raiz de leitura
apenas necessita de permissão de escrita `/tmp` , por exemplo
`--read-only --tmpfs /tmp` . Mantenha o volume persistente ao
substituir o contentor; faça cópias de segurança antes das
atualizações.

## Atualização e fecho

A deteção de contentores desativa verificações automáticas,
atualizações executáveis online/offline, instalação de serviços
e reinicializações em processo. Atualize através do tempo de
execução. O SIGTERM drena os pedidos HTTP, o trabalho em segundo
plano e o estado da base de dados. Aguarde 90 segundos para o
encerramento.

```bash
docker pull mvnc.pkg.one/oci/renop:latest
docker stop --time 90 renop
docker rm renop
docker run -d --name renop --restart unless-stopped --stop-timeout 90 \
  -p 3000:3000 -v renop-data:/data mvnc.pkg.one/oci/renop:latest
```

Utilize uma etiqueta de versão específica ou um resumo de imagem
quando a implementação necessitar de uma versão fixa. As
migrações de configuração podem exigir a restauração do backup
correspondente para reversão.

## Kubernetes

Utilize uma réplica com um volume persistente e `Recreate`
quando utilizar SQLite/armazenamento local. Este fragmento de
implantação assume um PVC `renop-data` existente; adicione os
seus metadados e seletores normais de implementação. Adapte o
probe se alterar a porta ou ativar o TLS da aplicação.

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

## Construir localmente

Utilize o tempo de execução Go personalizado do repositório,
Node.js 26+, a versão pnpm fixada e protoc. Prepare as fontes
uma vez e depois compile cada arquitetura de contentor. O
Dockerfile empacota binários de `container-bin/<arch>/renop` ;
não descarrega um executável não relacionado nem reconstrói com
um conjunto de ferramentas Go diferente.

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
