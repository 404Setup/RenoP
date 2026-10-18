[CmdletBinding()]
param(
    [Parameter(Mandatory)][string]$Target,
    [Parameter(Mandatory)][string]$Version,
    [Parameter(Mandatory)][string]$BinaryDir,
    [Parameter(Mandatory)][string]$DistDir,
    [string]$BrotliTool,
    [string]$ActionsTool
)
$ErrorActionPreference = 'Stop'
$arguments = @('-step', 'package-matrix-target', '-target', $Target, '-version', $Version,
    '-binary-dir', [IO.Path]::GetFullPath($BinaryDir), '-dist-dir', [IO.Path]::GetFullPath($DistDir))
if ($ActionsTool) {
    & $ActionsTool @arguments
    if ($LASTEXITCODE -ne 0) { throw "Packaging failed for $Target" }
} else {
    Push-Location -LiteralPath (Join-Path $PSScriptRoot '../..')
    try {
        & go run ./cmd/renop-actions @arguments
        if ($LASTEXITCODE -ne 0) { throw "Packaging failed for $Target" }
    } finally {
        Pop-Location
    }
}
