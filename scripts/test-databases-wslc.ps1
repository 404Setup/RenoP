#requires -Version 7.0
[CmdletBinding()]
param(
    [ValidateSet('mysql', 'postgres', 'clickhouse')]
    [string[]]$Drivers = @('mysql', 'postgres', 'clickhouse'),
    [string]$MySQLImage = 'public.ecr.aws/docker/library/mysql:8.4',
    [string]$PostgresImage = 'public.ecr.aws/docker/library/postgres:17',
    [string]$ClickHouseImage = 'clickhouse/clickhouse-server:25.8',
    [ValidateRange(1024, 65535)][int]$MySQLPort = 13306,
    [ValidateRange(1024, 65535)][int]$PostgresPort = 15432,
    [ValidateRange(1024, 65535)][int]$ClickHousePort = 19000,
    [ValidateRange(30, 600)][int]$ReadyTimeoutSeconds = 180
)
$ErrorActionPreference = 'Stop'
Push-Location -LiteralPath (Join-Path $PSScriptRoot '..')
try {
    & go run ./cmd/renop-actions -step test-databases-wslc -drivers ($Drivers -join ',') `
        -mysql-image $MySQLImage -postgres-image $PostgresImage -clickhouse-image $ClickHouseImage `
        -mysql-port $MySQLPort -postgres-port $PostgresPort -clickhouse-port $ClickHousePort `
        -ready-timeout $ReadyTimeoutSeconds
    if ($LASTEXITCODE -ne 0) { throw 'Database integration tests failed.' }
} finally {
    Pop-Location
}
