[CmdletBinding()]
param(
    [string]$BaseUrl = 'https://mvnc.pkg.one',
    [string]$Repository = 'oci',
    [string]$Image = 'renop',
    [string]$OutputFile = $env:GITHUB_OUTPUT,
    [string]$ActionsTool = $env:RENOP_ACTIONS_TOOL
)
$ErrorActionPreference = 'Stop'
$arguments = @('-step', 'prepare-container', '-base-url', $BaseUrl, '-repository', $Repository, '-image', $Image)
if ($OutputFile) { $arguments += @('-output-file', $OutputFile) }
if ($ActionsTool) {
    & $ActionsTool @arguments
    if ($LASTEXITCODE -ne 0) { throw 'Container publication preparation failed.' }
} else {
    Push-Location -LiteralPath (Join-Path $PSScriptRoot '../..')
    try {
        & go run ./cmd/renop-actions @arguments
        if ($LASTEXITCODE -ne 0) { throw 'Container publication preparation failed.' }
    } finally {
        Pop-Location
    }
}
