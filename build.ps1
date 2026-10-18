<#
.SYNOPSIS
    Cross-build and package RenoP binaries via Go automation.
#>
[CmdletBinding()]
param(
    [Parameter(Position = 0)]
    [string]$Mode,
    [Parameter(Position = 1)]
    [string]$Suffix,
    [switch]$s,
    [switch]$c,
    [switch]$nb,
    [switch]$Demo,
    [string]$Version,
    [string]$Development,
    [string]$Commit,
    [string]$PreviousCommit,
    [string]$Target,
    [switch]$PrepareOnly,
    [switch]$SkipPreparation,
    [string]$ActionsTool,
    [int]$BuildConcurrency = 4,
    [int]$CompressionConcurrency = 8,
    [Parameter(ValueFromRemainingArguments = $true)]
    [string[]]$RemainingArgs
)

$ErrorActionPreference = 'Stop'
$repoRoot = (Resolve-Path $PSScriptRoot).Path

$forwardArgs = [System.Collections.Generic.List[string]]::new()
foreach ($key in $PSBoundParameters.Keys) {
    if ($key -eq 'RemainingArgs') { continue }
    $val = $PSBoundParameters[$key]
    if ($val -is [switch]) {
        if ($val.IsPresent) { $forwardArgs.Add("-$key") }
    } else {
        $forwardArgs.Add("-$key")
        $forwardArgs.Add([string]$val)
    }
}
foreach ($unbound in $RemainingArgs) {
    $forwardArgs.Add([string]$unbound)
}

Push-Location $repoRoot
try {
    & go run ./cmd/renop-actions -step build $forwardArgs
    if ($LASTEXITCODE -ne 0) {
        exit $LASTEXITCODE
    }
} finally {
    Pop-Location
}
