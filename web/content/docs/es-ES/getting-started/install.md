---
title: Instalación y compilación
order: 2
category: Primeros pasos
description: Descarga de ejecutables, selección de microarquitectura y compilación del código fuente
---

# Instalación y compilación

## Descargar ejecutables precompilados

Puedes obtener paquetes Brotli sin contenedor desde el [Centro de descargas](/download) o mediante los canales
oficiales:

- **Canal estable**: Recomendado para entornos de producción.
  `https://mvnc.pkg.one/update/renop/stable/`
- **Canal nocturno**: Compilaciones diarias con las funciones y correcciones más recientes.
  `https://mvnc.pkg.one/update/renop/nightly/`

## Niveles de microarquitectura x86-64

RenoP ofrece compilaciones x86-64 por niveles para conjuntos de instrucciones concretos:

| Nivel                         | Instrucciones compatibles           | Uso recomendado                                                                                               |
|:------------------------------|:------------------------------------|:--------------------------------------------------------------------------------------------------------------|
| **x86-64-v1**                 | x86 de 64 bits básico               | Compatible con todas las CPU x86 de 64 bits; adecuado para servidores antiguos y máquinas virtuales genéricas |
| **x86-64-v2**                 | SSE3, SSSE3, SSE4.1, SSE4.2, POPCNT | CPU Intel y AMD habituales desde 2008                                                                         |
| **x86-64-v3** *(recomendado)* | AVX, AVX2, BMI1, BMI2, FMA3         | Intel Haswell (2013+), AMD Zen 2 (2019+) y posteriores; **recomendado para producción**                       |
| **x86-64-v4**                 | Base AVX-512 y extensiones          | Servidores de alto rendimiento con AVX-512: Intel Skylake-X/Ice Lake y AMD Zen 4                              |
| **ARM64**                     | NEON, Crypto                        | Apple Silicon serie M, AWS Graviton y servidores ARM Linux de 64 bits                                         |

## Verificación y ejecución

Para la primera instalación, utiliza preferentemente el Centro de descargas, que verifica las firmas y el estado
actualizado de las claves antes de guardar. Estos comandos solo comprueban integridad; no ejecutes una descarga directa
sin verificar. Usa una descarga verificada o compila código fuente de confianza.

Cada destino de `info.json` del canal incluye un resumen SHA-256. Verifica el paquete `.br` descargado antes de
descomprimir:

```bash
# Linux
sha256sum -c SHA256SUMS --ignore-missing

# Windows (PowerShell)
Get-FileHash -Algorithm SHA256 .\renop-windows-amd64v3.br
```

Descomprime el flujo Brotli sin contenedor en `renop` o `renop.exe` y ejecútalo directamente. El Centro de descargas
también
puede convertir un paquete `.br` nuevo a la estructura ZIP antigua, íntegramente en el navegador.

- **Linux / macOS**: `./renop`
- **Windows**: `.\renop.exe`

Por defecto el servicio escucha en `0.0.0.0:3000`. Consulta el [Inicio rápido](./quickstart.md) para configurar la
contraseña inicial.

## Registrar como servicio del sistema

RenoP incorpora administración de servicios multiplataforma:

```bash
# Install and register as an auto-starting system service
./renop --install

# Stop and remove the system service
./renop --uninstall
```

Admite Windows SCM, systemd/OpenRC de Linux, LaunchDaemons de macOS y rc.d de BSD.
Consulta [Administración de servicios](../deployment/daemon.md) para obtener más información.

## Compilar el código fuente

Para compilar RenoP, prepara estos requisitos:

- **Compilador Go**: Debes usar la variante personalizada [404Setup/go](https://github.com/404Setup/go/releases).
- **Herramientas de interfaz**: Node.js 26+ y la versión de pnpm fijada en `package.json`.
- **Entorno de scripts**: PowerShell 7 (`pwsh`).
- **Protobuf**: `protoc` y `protoc-gen-go`.

### Comandos de compilación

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

El script genera los enlaces protobuf y los recursos de la interfaz antes de compilar; estos comandos no requieren
otra compilación separada de la interfaz. La compilación y la compresión usan grupos de trabajadores acotados
independientes.

Las actualizaciones en línea solo aceptan orígenes oficiales y exigen una firma oficial íntegra y de confianza.
La instalación sin conexión avisa de firmas ausentes, inválidas, desconocidas o revocadas y exige confirmación
explícita.
SHA-256 demuestra integridad, no la identidad del editor. El Centro de descargas verifica los archivos `.br` y ZIP
firmados con claves Ed25519 fijadas durante la compilación, el sistema y arquitectura seleccionados y los resúmenes
del paquete y del ejecutable antes de guardar. Rechaza firmas ausentes o inválidas, incluidos los ZIP históricos sin
firma.
Las actualizaciones en línea y las descargas web también exigen un estado de claves reciente con firma independiente;
reproducir estados antiguos no elimina revocaciones observadas. Conserva la firma auxiliar junto al paquete sin
conexión:
el servidor vuelve a comprobarla antes de instalar. La verificación del navegador requiere Ed25519 de Web Crypto,
Web Locks y almacenamiento local.
