---
title: Instalação e construção
order: 2
category: Primeiros passos
description: Download de binários, seleção de microarquitetura e construção a partir do código-fonte
---

# Instalação e construção

## Download binários pré-construídos

Pode descarregar pacotes Brotli brutos pré-construídos
diretamente da web [Centro de Download](/download) ou de canais
de distribuição oficiais:

- **Canal Estável**: Recomendado para ambientes de produção.
  `https://mvnc.pkg.one/update/renop/stable/`
- **Canal Noturno**: Compilações diárias contendo as características e correções mais recentes.
  `https://mvnc.pkg.one/update/renop/nightly/`

## Níveis de microarquitectura x86-64

RenoP oferece compilações x86-64 em camadas que visam conjuntos
de instruções de CPU específicos:

| Nível                         | Suporte ao conjunto de instruções   | Cenários Recomendados                                                                        |
|:------------------------------|:------------------------------------|:---------------------------------------------------------------------------------------------|
| **x86-64-v1**                 | Linha de base x86 de 64 bits        | Compatível com todos os CPUs x86 de 64 bits; ideal para servidores legacy ou VMs genéricas   |
| **x86-64-v2**                 | SSE3, SSSE3, SSE4.1, SSE4.2, POPCNT | Principais CPUs Intel e AMD lançados desde 2008                                              |
| **x86-64-v3** *(Recomendado)* | AVX, AVX2, IMC1, IMC2, FMA3         | Intel Haswell (2013+), AMD Zen 2 (2019+) e CPUs mais recentes; **recomendado para produção** |
| **x86-64-v4**                 | Fundação e extensões AVX-512        | Servidores de alto desempenho com suporte AVX-512 (Intel Skylake-X/Ice Lake, AMD Zen 4)      |
| **ARM64**                     | NÉON, criptografia                  | Apple Silicon (série M), AWS Graviton e servidores ARM Linux de 64 bits                      |

## Verificação e execução

Para a primeira instalação, prefira o Centro de Download, que
verifica as assinaturas e o estado da chave nova antes de
guardar. Os comandos abaixo apenas verificam a integridade; não
execute um download direto não verificado. Utilize um download
verificado ou uma compilação de uma fonte fidedigna.

Cada destino no canal `info.json` inclui um resumo SHA-256.
Verifique o pacote `.br` descarregado antes da descompressão:

```bash
# Linux
sha256sum -c SHA256SUMS --ignore-missing

# Windows (PowerShell)
Get-FileHash -Algorithm SHA256 .\renop-windows-amd64v3.br
```

Descomprima o fluxo Brotli bruto em `renop` ou `renop.exe` e
execute-o diretamente. O Centro de Transferências também pode
converter um novo pacote `.br` para o layout ZIP herdado
inteiramente no browser.

- **Linux/macOS**: `./renop`
- **Windows**: `.\renop.exe`

O serviço atende em `0.0.0.0:3000` por defeito. Consulte
[Início rápido](./quickstart.md) para a configuração inicial da
palavra-passe de administrador.

## Registar-se como um serviço do sistema

RenoP inclui funcionalidades de gestão de serviços
multiplataforma:

```bash
# Install and register as an auto-starting system service
./renop --install

# Stop and remove the system service
./renop --uninstall
```

Os gestores de serviços suportados incluem o Windows SCM, Linux
systemd/OpenRC, macOS LaunchDaemons e BSD rc.d. Consulte
[Gestão de serviços do sistema](../deployment/daemon.md) para
obter detalhes.

## Criação a partir da origem

Para compilar RenoP a partir da fonte, certifique-se de que tem
os seguintes pré-requisitos:

- **Compilador Go**: deve utilizar o fork [404Setup/go](https://github.com/404Setup/go/releases) personalizado.
- **Frontend Toolchain**: Node.js 26+ e a versão pnpm fixada em `package.json`.
- **Ambiente de script**: PowerShell 7 (`pwsh`).
- **Protobuf**: `protoc` e `protoc-gen-go`.

### Comandos de compilação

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

O script de construção gera ligações protobuf e ativos de
front-end antes da compilação; não é necessária uma construção
de front-end separada para os comandos acima. A compilação e a
compressão utilizam conjuntos de trabalhadores independentes e
limitados.

As atualizações online aceitam apenas fontes oficiais e requerem
uma assinatura oficial intacta e fiável. A instalação offline
avisa sobre assinaturas em falta, inválidas, desconhecidas ou
revogadas e requer uma confirmação explícita antes de continuar.
SHA-256 por si só verifica a integridade, não a identidade do
editor. O Centro de Download verifica os downloads assinados
`.br` e ZIP em relação às chaves Ed25519 fixadas na compilação,
ao sistema operativo/arquitetura selecionado e aos dois
pacotes/hashes executáveis ​​antes de guardar um ficheiro. As
assinaturas em falta ou inválidas são rejeitadas, incluindo ZIPs
históricos não assinados. As atualizações online e os downloads
de sites também exigem o estado de chave atualizado e assinado
de forma independente; as revogações observadas não podem ser
removidas reproduzindo o estado mais antigo. Mantenha o sidecar
exclusivo com um pacote offline; o servidor verifica novamente
antes da instalação. A verificação do browser requer o Web
Crypto Ed25519, Web Locks e armazenamento local.
