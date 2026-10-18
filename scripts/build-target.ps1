[CmdletBinding()]
param([Parameter(Mandatory)][string]$SpecPath)
$ErrorActionPreference = 'Stop'
$spec = (Resolve-Path -LiteralPath $SpecPath).Path
Push-Location -LiteralPath (Join-Path $PSScriptRoot '..')
try {
    & go run ./cmd/renop-actions -step build-target -spec-path $spec
    if ($LASTEXITCODE -ne 0) { throw 'Target compilation failed.' }
} finally {
    Pop-Location
}
