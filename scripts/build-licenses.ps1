[CmdletBinding()]
param(
    [Parameter(Mandatory)][string]$OutputDirectory,
    [Parameter(Mandatory)][string]$RepositoryRoot,
    [string]$CacheDirectory,
    [switch]$NoCache
)
$ErrorActionPreference = 'Stop'
$root = (Resolve-Path -LiteralPath $RepositoryRoot).Path
$output = [IO.Path]::GetFullPath($OutputDirectory)
$arguments = @('-step', 'licenses', '-root', $root, '-output', (Join-Path $output 'licenses'), '-archive', (Join-Path $output 'license.zip'))
if ($CacheDirectory) { $arguments += @('-cache-dir', [IO.Path]::GetFullPath($CacheDirectory)) }
if ($NoCache) { $arguments += '-no-cache' }
Push-Location -LiteralPath $root
try {
    & go run ./cmd/renop-actions @arguments
    if ($LASTEXITCODE -ne 0) { throw 'Dependency license generation failed.' }
} finally {
    Pop-Location
}
