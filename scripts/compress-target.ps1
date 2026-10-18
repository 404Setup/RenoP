[CmdletBinding()]
param([Parameter(Mandatory)][string]$SpecPath)
$ErrorActionPreference = 'Stop'
$spec = (Resolve-Path -LiteralPath $SpecPath).Path
Push-Location -LiteralPath (Join-Path $PSScriptRoot '..')
try {
    & go run ./cmd/renop-actions -step compress-target -spec-path $spec
    if ($LASTEXITCODE -ne 0) { throw 'Target compression failed.' }
} finally {
    Pop-Location
}
