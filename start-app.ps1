param(
    [switch]$Stop
)

$ErrorActionPreference = 'Stop'

$repoRoot = Split-Path -Parent $MyInvocation.MyCommand.Path
$serverDir = Join-Path $repoRoot 'server'
$serverUrl = 'http://127.0.0.1:8080'

if ($Stop) {
    $processes = Get-CimInstance Win32_Process | Where-Object { $_.CommandLine -like '*go run .*' -and $_.CommandLine -like '*travel-app*server*' }
    if ($processes) {
        foreach ($p in $processes) {
            Stop-Process -Id $p.ProcessId -Force
        }
        Write-Host 'Stopped travel app server.' -ForegroundColor Yellow
    }
    else {
        Write-Host 'No travel app server process found.' -ForegroundColor Yellow
    }
    exit 0
}

Write-Host "Starting travel app from $repoRoot" -ForegroundColor Cyan
Write-Host "Attempting to bind to $serverUrl" -ForegroundColor Yellow

$env:PORT = '8080'

try {
    $proc = Start-Process -FilePath 'go' -ArgumentList 'run', '.' -WorkingDirectory $serverDir -PassThru
    Write-Host "Server process launched successfully (PID $($proc.Id))." -ForegroundColor Green
    Write-Host "Open $serverUrl in your browser." -ForegroundColor Green
}
catch {
    Write-Error "Failed to launch the server: $($_.Exception.Message)"
    exit 1
}
