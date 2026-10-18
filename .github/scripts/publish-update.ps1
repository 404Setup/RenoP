[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)]
    [ValidateSet('nightly', 'stable')]
    [string]$Channel,

    [Parameter(Mandatory = $true)]
    [string]$DistDir,

    [Parameter(Mandatory = $true)]
    [string]$Version,

    [string]$Commit = '',
    [string]$PreviousCommit = '',
    [string]$Changelog = '',
    [string]$ChangelogFile = '',
    [Parameter(Mandatory)][string]$IndexTool,
    [string]$BaseUrl = 'https://mvnc.pkg.one',
    [switch]$Force = $false
)
$ErrorActionPreference = 'Stop'
$arguments = @(
    '-step', 'publish-update',
    '-channel', $Channel,
    '-dist-dir', (Resolve-Path -LiteralPath $DistDir).Path,
    '-version', $Version,
    '-index-tool', (Resolve-Path -LiteralPath $IndexTool).Path,
    '-base-url', $BaseUrl
)
if ($Commit) { $arguments += @('-commit', $Commit) }
if ($PreviousCommit) { $arguments += @('-previous-commit', $PreviousCommit) }
if ($Changelog) { $arguments += @('-changelog', $Changelog) }
if ($ChangelogFile) { $arguments += @('-changelog-file', $ChangelogFile) }
if ($Force) { $arguments += @('-force') }
& (Resolve-Path -LiteralPath $IndexTool).Path @arguments
if ($LASTEXITCODE -ne 0) { throw "Update publication failed with exit code $LASTEXITCODE." }
