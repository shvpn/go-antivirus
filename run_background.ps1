# PowerShell script to run antivirus in background (no window)
# Usage: .\run_background.ps1

$scriptPath = Split-Path -Parent $MyInvocation.MyCommand.Path
$exePath = Join-Path $scriptPath "antivirus.exe"

Write-Host "Starting Antivirus service in background..." -ForegroundColor Green

# Start the process hidden (no window)
$psi = New-Object System.Diagnostics.ProcessStartInfo
$psi.FileName = $exePath
$psi.WindowStyle = [System.Diagnostics.ProcessWindowStyle]::Hidden
$psi.CreateNoWindow = $true

$process = [System.Diagnostics.Process]::Start($psi)

Write-Host "Antivirus is now running in background (PID: $($process.Id))" -ForegroundColor Green
Write-Host "Access web interface at: http://localhost:9090" -ForegroundColor Cyan
Write-Host "To stop: Use the web interface Settings tab or run: Stop-Process -Id $($process.Id)" -ForegroundColor Yellow

# Optional: Open browser
Start-Sleep -Seconds 2
Start-Process "http://localhost:9090"
