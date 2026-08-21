param(
    [string]$DatabaseUrl = $env:DATABASE_URL
)

$ErrorActionPreference = 'Stop'
if ([string]::IsNullOrWhiteSpace($DatabaseUrl)) {
    throw 'DATABASE_URL is required'
}

$root = Split-Path -Parent $PSScriptRoot
Get-ChildItem -LiteralPath (Join-Path $root 'migrations') -Filter '*.sql' |
    Sort-Object Name |
    ForEach-Object {
        Write-Host "Applying $($_.Name)"
        psql $DatabaseUrl -v ON_ERROR_STOP=1 -f $_.FullName
    }
