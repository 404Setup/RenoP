<#
Copyright (c) 2026 404Setup. All rights reserved.
This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0.
If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.

.SYNOPSIS
    Prepare the pinned disposable email domain snapshot before Go compilation.
#>
#requires -Version 7.0
[CmdletBinding()]
param()

$repoRoot = [IO.Path]::GetFullPath((Join-Path $PSScriptRoot '..'))
& go run (Join-Path $repoRoot 'cmd/renop-actions') -step disposable-domains
if ($LASTEXITCODE -ne 0) {
    throw "Disposable domain generation failed with exit code $LASTEXITCODE."
}
