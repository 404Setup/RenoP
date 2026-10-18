---
title: 설치와 빌드
order: 2
category: 시작하기
description: 바이너리 다운로드, 마이크로아키텍처 선택, 소스 빌드
---

# 설치와 빌드

## 사전 빌드 바이너리 다운로드

웹 [다운로드 센터](/download)나 공식 배포 채널에서 원시 Brotli 패키지를 다운로드할 수 있습니다.

- **안정 채널**: 운영 환경에 권장합니다.
  `https://mvnc.pkg.one/update/renop/stable/`
- **나이틀리 채널**: 최신 기능과 수정 사항을 포함하는 일일 빌드입니다.
  `https://mvnc.pkg.one/update/renop/nightly/`

## x86-64 마이크로아키텍처 단계

RenoP는 CPU 명령 집합에 맞춘 단계별 x86-64 빌드를 제공합니다.

| 단계                   | 지원 명령 집합                      | 적합한 환경                                                               |
|:-----------------------|:------------------------------------|:--------------------------------------------------------------------------|
| **x86-64-v1**          | 기본 64비트 x86                     | 모든 64비트 x86 CPU와 호환; 오래된 서버나 범용 가상 머신                  |
| **x86-64-v2**          | SSE3, SSSE3, SSE4.1, SSE4.2, POPCNT | 2008년 이후 출시된 주요 Intel·AMD CPU                                     |
| **x86-64-v3** *(권장)* | AVX, AVX2, BMI1, BMI2, FMA3         | Intel Haswell(2013년 이후), AMD Zen 2(2019년 이후) 등; **운영 환경 권장** |
| **x86-64-v4**          | AVX-512 기반 명령과 확장            | Intel Skylake-X/Ice Lake, AMD Zen 4 등 AVX-512 지원 고성능 서버           |
| **ARM64**              | NEON, Crypto                        | Apple Silicon M 계열, AWS Graviton, 64비트 ARM Linux 서버                 |

## 검증과 실행

첫 설치에는 저장 전 서명과 최신 키 상태를 검증하는 다운로드 센터를 권장합니다. 아래 명령은 무결성만
확인합니다. 검증되지 않은 직접 다운로드를 실행하지 말고 검증된 다운로드나 신뢰 소스 빌드를 사용하세요.

채널의 `info.json`에는 대상별 SHA-256이 있습니다. 압축을 풀기 전에 `.br` 패키지를 확인하세요.

```bash
# Linux
sha256sum -c SHA256SUMS --ignore-missing

# Windows (PowerShell)
Get-FileHash -Algorithm SHA256 .\renop-windows-amd64v3.br
```

원시 Brotli 스트림을 `renop` 또는 `renop.exe`로 풀어 직접 실행합니다. 다운로드 센터는 브라우저 안에서
새 `.br` 패키지를 기존 ZIP 형식으로 변환할 수도 있습니다.

- **Linux / macOS**: `./renop`
- **Windows**: `.\renop.exe`

기본 수신 주소는 `0.0.0.0:3000`입니다. 최초 관리자 비밀번호는 [빠른 시작](./quickstart.md)을 참고하세요.

## 시스템 서비스 등록

RenoP는 여러 플랫폼의 서비스 관리를 내장합니다.

```bash
# Install and register as an auto-starting system service
./renop --install

# Stop and remove the system service
./renop --uninstall
```

Windows SCM, Linux systemd/OpenRC, macOS LaunchDaemons, BSD rc.d를 지원합니다.
자세한 내용은 [시스템 서비스 관리](../deployment/daemon.md)를 참고하세요.

## 소스 빌드

소스에서 컴파일하려면 다음 도구가 필요합니다.

- **Go 컴파일러**: 사용자 정의 [404Setup/go](https://github.com/404Setup/go/releases) 포크를 사용해야 합니다.
- **프런트엔드 도구**: Node.js 26 이상과 `package.json`에 고정된 pnpm 버전.
- **스크립트 환경**: PowerShell 7 (`pwsh`).
- **Protobuf**: `protoc`, `protoc-gen-go`.

### 빌드 명령

```powershell
# 1. Point GOROOT to 404Setup/go
$env:GOROOT = "D:\tools\go"
$env:PATH = "$env:GOROOT\bin;$env:PATH"

# 2. Install workspace dependencies
pnpm install --frozen-lockfile

# 3. Generate shared inputs and compile
pwsh ./build.ps1 c nb    # Current OS only, unzipped binary output
pwsh ./build.ps1 c       # Current OS packaged as a raw Brotli stream
pwsh ./build.ps1 s       # Mainstream platforms (Linux/Windows amd64/amd64v4/arm64)
pwsh ./build.ps1         # Full cross-compilation matrix
```

스크립트가 컴파일 전에 protobuf 바인딩과 프런트엔드 리소스를 생성하므로 위 명령에는 별도 프런트엔드 빌드가
필요하지 않습니다. 컴파일과 압축은 서로 독립적인 제한된 작업자 풀을 사용합니다.

온라인 업데이트는 공식 원본과 온전한 신뢰 서명만 허용합니다. 오프라인 설치는 누락·무효·미확인·취소된
서명을 경고하며 진행 전 명시적 확인을 요구합니다. SHA-256은 무결성만 확인하며 게시자 신원은 확인하지
않습니다. 다운로드 센터는 저장 전에 빌드에 고정된 Ed25519 키, 선택한 OS·아키텍처, 패키지와 실행 파일의
두 해시를 사용해 서명된 `.br`와 ZIP을 검증합니다. 서명 없는 과거 ZIP을 포함해 누락·무효 서명을 거부합니다.
온라인 업데이트와 웹 다운로드에는 독립적으로 서명된 최신 키 상태도 필요합니다. 과거 상태를 재전송해
관측된 취소를 제거할 수 없습니다. 오프라인 패키지의 서명 부속 파일을 보관하세요. 서버가 설치 전에 다시
검증합니다. 브라우저에는 Web Crypto Ed25519, Web Locks, 로컬 스토리지가 필요합니다.
