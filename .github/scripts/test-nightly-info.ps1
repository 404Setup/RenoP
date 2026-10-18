[CmdletBinding()]
param()
$ErrorActionPreference = 'Stop'
Push-Location -LiteralPath (Join-Path $PSScriptRoot '../..')
try {
    & go test -count=1 ./pkg/automation/releasepublish -run TestNightlyReleases
    if ($LASTEXITCODE -ne 0) { throw 'Nightly metadata regression checks failed.' }
} finally {
    Pop-Location
}
