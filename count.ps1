<#
Copyright (c) 2026 404Setup. All rights reserved.
This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0.
If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.

.SYNOPSIS
    Count source lines and files across RenoP codebase using pure Go tool.
#>
#requires -Version 7.0
[CmdletBinding()]
param()

$ErrorActionPreference = 'Stop'
$repoRoot = $PSScriptRoot
& go run (Join-Path $repoRoot 'cmd/renop-actions') -step count @args
if ($LASTEXITCODE -ne 0) {
    exit $LASTEXITCODE
}
