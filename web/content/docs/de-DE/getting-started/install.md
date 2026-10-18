---
title: Installation und Build
order: 2
category: Erste Schritte
description: Binärdownloads, Auswahl der Mikroarchitektur und Builds aus dem Quellcode
---

# Installation und Build

## Vorgefertigte Binärdateien herunterladen

Vorgefertigte Pakete als rohe Brotli-Streams erhalten Sie über das [Downloadcenter](/download) oder die offiziellen
Verteilungskanäle:

- **Stabiler Kanal**: Für den Produktivbetrieb empfohlen.
  `https://mvnc.pkg.one/update/renop/stable/`
- **Nightly-Kanal**: Tägliche Builds mit den neuesten Funktionen und Korrekturen.
  `https://mvnc.pkg.one/update/renop/nightly/`

## x86-64-Mikroarchitekturstufen

RenoP bietet abgestufte x86-64-Builds für unterschiedliche CPU-Befehlssätze:

| Stufe                       | Unterstützter Befehlssatz              | Geeignete Einsatzbereiche                                                                        |
|:----------------------------|:---------------------------------------|:-------------------------------------------------------------------------------------------------|
| **x86-64-v1**               | Grundlegendes 64-Bit-x86               | Mit allen 64-Bit-x86-CPUs kompatibel; für ältere Server und allgemeine virtuelle Maschinen       |
| **x86-64-v2**               | SSE3, SSSE3, SSE4.1, SSE4.2, POPCNT    | Gängige Intel- und AMD-Prozessoren seit 2008                                                     |
| **x86-64-v3** *(empfohlen)* | AVX, AVX2, BMI1, BMI2, FMA3            | Intel Haswell ab 2013, AMD Zen 2 ab 2019 und neuere CPUs; **für den Produktivbetrieb empfohlen** |
| **x86-64-v4**               | AVX-512-Grundbefehle und Erweiterungen | Leistungsfähige Server mit AVX-512-Unterstützung, etwa Intel Skylake-X/Ice Lake oder AMD Zen 4   |
| **ARM64**                   | NEON, Crypto                           | Apple Silicon, AWS Graviton und 64-Bit-ARM-Linux-Server                                          |

## Prüfung und Ausführung

Verwenden Sie für die Erstinstallation vorzugsweise das Downloadcenter. Es prüft Signaturen und einen aktuellen
Schlüsselstatus vor dem Speichern. Die folgenden Befehle prüfen nur die Integrität; führen Sie einen ungeprüften
Direktdownload nicht aus. Nutzen Sie stattdessen einen verifizierten Download oder vertrauenswürdigen Quellcode.

Für jedes Ziel enthält die `info.json` des Kanals einen SHA-256-Prüfwert. Prüfen Sie das heruntergeladene `.br`-Paket
vor der Dekomprimierung:

```bash
# Linux
sha256sum -c SHA256SUMS --ignore-missing

# Windows (PowerShell)
Get-FileHash -Algorithm SHA256 .\renop-windows-amd64v3.br
```

Dekomprimieren Sie den rohen Brotli-Stream nach `renop` beziehungsweise `renop.exe` und starten Sie die Datei direkt.
Das Downloadcenter kann ein neues `.br`-Paket auch vollständig im Browser in das frühere ZIP-Layout umwandeln.

- **Linux / macOS**: `./renop`
- **Windows**: `.\renop.exe`

Der Dienst lauscht standardmäßig auf `0.0.0.0:3000`. Die Einrichtung des ersten Administratorpassworts ist im
[Schnellstart](./quickstart.md) beschrieben.

## Als Systemdienst registrieren

RenoP enthält plattformübergreifende Funktionen zur Dienstverwaltung:

```bash
# Install and register as an auto-starting system service
./renop --install

# Stop and remove the system service
./renop --uninstall
```

Unterstützt werden Windows SCM, Linux systemd/OpenRC, macOS LaunchDaemons und BSD rc.d.
Weitere Informationen finden Sie unter [Systemdienstverwaltung](../deployment/daemon.md).

## Aus dem Quellcode bauen

Für einen Build aus dem Quellcode benötigen Sie:

- **Go-Compiler**: Den angepassten Fork [404Setup/go](https://github.com/404Setup/go/releases).
- **Frontend-Werkzeuge**: Node.js 26 oder neuer und die in `package.json` festgelegte pnpm-Version.
- **Skriptumgebung**: PowerShell 7 (`pwsh`).
- **Protobuf**: `protoc` und `protoc-gen-go`.

### Buildbefehle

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

Das Buildskript erzeugt Protobuf-Bindings und Frontend-Assets vor der Kompilierung. Ein zusätzlicher Frontend-Build
ist für diese Befehle nicht nötig. Kompilierung und Komprimierung verwenden unabhängige, begrenzte Worker-Pools.

Onlineupdates akzeptieren nur offizielle Quellen und verlangen eine intakte, vertrauenswürdige offizielle Signatur.
Die Offlineinstallation warnt bei fehlenden, ungültigen, unbekannten oder widerrufenen Signaturen und erfordert vor
dem Fortfahren eine ausdrückliche Bestätigung. SHA-256 bestätigt nur Integrität, nicht die Identität des Herausgebers.
Vor dem Speichern prüft das Downloadcenter signierte `.br`- und ZIP-Downloads anhand fest eingebetteter
Ed25519-Schlüssel,
des gewählten Betriebssystems und der Architektur sowie der Paket- und Programmprüfwerte. Fehlende oder ungültige
Signaturen werden abgewiesen, einschließlich unsignierter älterer ZIP-Dateien.
Onlineupdates und Websitedownloads verlangen außerdem einen aktuellen, unabhängig signierten Schlüsselstatus.
Ein bereits erkannter Widerruf kann nicht durch die erneute Vorlage eines älteren Status aufgehoben werden.
Bewahren Sie die separate Signaturdatei zusammen mit einem Offlinepaket auf; der Server prüft sie vor der Installation
erneut. Die Browserprüfung benötigt Web Crypto Ed25519, Web Locks und lokalen Speicher.
