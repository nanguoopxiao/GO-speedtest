$ErrorActionPreference = 'Stop'

$env:SPEEDTEST_ADDR = if ($env:SPEEDTEST_ADDR) { $env:SPEEDTEST_ADDR } else { '0.0.0.0:8090' }
$env:SPEEDTEST_DB_HOST = if ($env:SPEEDTEST_DB_HOST) { $env:SPEEDTEST_DB_HOST } else { '192.168.6.111' }
$env:SPEEDTEST_DB_PORT = if ($env:SPEEDTEST_DB_PORT) { $env:SPEEDTEST_DB_PORT } else { '5432' }
$env:SPEEDTEST_DB_USER = if ($env:SPEEDTEST_DB_USER) { $env:SPEEDTEST_DB_USER } else { 'speedtest' }
$env:SPEEDTEST_DB_NAME = if ($env:SPEEDTEST_DB_NAME) { $env:SPEEDTEST_DB_NAME } else { 'speed' }
$env:SPEEDTEST_DB_SSLMODE = if ($env:SPEEDTEST_DB_SSLMODE) { $env:SPEEDTEST_DB_SSLMODE } else { 'disable' }

if (-not $env:SPEEDTEST_DB_PASSWORD) {
    throw 'Set SPEEDTEST_DB_PASSWORD before starting the server.'
}
if (-not $env:SPEEDTEST_ADMIN_PASSWORD) {
    throw 'Set SPEEDTEST_ADMIN_PASSWORD before starting the server.'
}

& "$PSScriptRoot\..\..\bin\speedtest-server.exe"
