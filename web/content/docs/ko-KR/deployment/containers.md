---
title: 컨테이너
order: 7
category: 배포
description: Docker, Podman, Kubernetes에서 RenoP 실행
---

# 컨테이너

## 실행

릴리스는 Linux amd64와 arm64용 `mvnc.pkg.one/oci/renop:<version>`, `:latest`를 게시합니다. 이미지는 릴리스
실행 파일을 재사용하며 UID/GID 65532로 실행합니다.

```bash
docker run -d --name renop --restart unless-stopped --stop-timeout 90 \
  -p 3000:3000 -v renop-data:/data mvnc.pkg.one/oci/renop:latest
docker logs renop
```

`http://localhost:3000`을 여세요. 첫 시작에 `RENOP_DEFAULT_ADMIN_PASSWORD`를 지정하지 않으면 최초 관리자
비밀번호를 로그에 한 번 표시합니다. Podman에서는 `docker`를 `podman`으로 바꾸세요.

macOS에서는 Docker Desktop, Podman machine, Colima, OrbStack, Rancher Desktop, Apple container의 Linux 이미지를
사용하세요. 런타임이 일반 컨테이너 표시를 숨겨도 이미지에는 `RENOP_CONTAINER=1`이 설정됩니다.

## 영속 데이터

`/data`에 쓰기 가능한 볼륨을 마운트하세요. 여기에 `renop-settings.db`, SQLite 데이터베이스, 인덱스, 패키지,
기타 상대 저장 경로를 보관합니다. 바인드 마운트는 UID/GID 65532가 쓸 수 있어야 하며 SELinux의 Podman에는
`:Z`가 필요할 수 있습니다. SQLite가 저널을 만들 수 있도록 디렉터리를 마운트하세요.

`RENOP_SETTINGS_DB`, `RENOP_INDEX`는 기본적으로 `/data` 내부 파일입니다. 읽기 전용 루트에는 쓰기 가능한
`/tmp`도 필요합니다. 예: `--read-only --tmpfs /tmp`. 컨테이너 교체 시 영속 볼륨을 유지하고 업그레이드 전에 백업하세요.

## 업그레이드와 종료

컨테이너 감지는 자동 확인, 온라인·오프라인 실행 파일 업데이트, 서비스 설치, 프로세스 내 재시작을 끕니다.
런타임으로 업데이트하세요. SIGTERM은 HTTP 요청, 백그라운드 작업, 데이터베이스 상태를 정리합니다.
종료에 90초를 허용하세요.

```bash
docker pull mvnc.pkg.one/oci/renop:latest
docker stop --time 90 renop
docker rm renop
docker run -d --name renop --restart unless-stopped --stop-timeout 90 \
  -p 3000:3000 -v renop-data:/data mvnc.pkg.one/oci/renop:latest
```

버전을 고정하려면 명시적 버전 태그나 이미지 다이제스트를 사용하세요. 설정 마이그레이션 후 롤백에는 대응하는
백업 복원이 필요할 수 있습니다.

## Kubernetes

SQLite·로컬 저장소는 영속 볼륨, 복제본 하나, `Recreate`를 사용하세요. 다음 조각은 `renop-data` PVC가 있다고
가정합니다. 일반 Deployment 메타데이터와 선택자를 추가하세요. 포트 변경이나 애플리케이션 TLS 사용 시 프로브를 조정하세요.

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

## 로컬 빌드

저장소의 사용자 정의 Go 런타임, Node.js 26 이상, 고정 pnpm, protoc를 사용하세요. 소스를 한 번 준비한 뒤
각 아키텍처를 컴파일합니다. Dockerfile은 `container-bin/<arch>/renop`을 패키징하며 다른 실행 파일을 내려받거나
다른 Go 도구로 다시 빌드하지 않습니다.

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
