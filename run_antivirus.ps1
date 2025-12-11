# Run this script as Administrator
# Right-click -> Run with PowerShell (as Administrator)

Write-Host "========================================" -ForegroundColor Cyan
Write-Host "  Advanced Antivirus System Launcher" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""

# Check if running as administrator
$isAdmin = ([Security.Principal.WindowsPrincipal] [Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)

if (-not $isAdmin) {
    Write-Host "ERROR: This script must be run as Administrator!" -ForegroundColor Red
    Write-Host ""
    Write-Host "Please:" -ForegroundColor Yellow
    Write-Host "1. Right-click on this script" -ForegroundColor Yellow
    Write-Host "2. Select 'Run with PowerShell (as Administrator)'" -ForegroundColor Yellow
    Write-Host ""
    Write-Host "Press any key to exit..." -ForegroundColor Gray
    $null = $Host.UI.RawUI.ReadKey("NoEcho,IncludeKeyDown")
    exit 1
}

Write-Host "[✓] Running with Administrator privileges" -ForegroundColor Green
Write-Host ""

# Check if antivirus.exe exists
if (-not (Test-Path ".\antivirus.exe")) {
    Write-Host "ERROR: antivirus.exe not found!" -ForegroundColor Red
    Write-Host "Please build the application first using: go build -o antivirus.exe" -ForegroundColor Yellow
    Write-Host ""
    Write-Host "Press any key to exit..." -ForegroundColor Gray
    $null = $Host.UI.RawUI.ReadKey("NoEcho,IncludeKeyDown")
    exit 1
}

Write-Host "[✓] Antivirus executable found" -ForegroundColor Green
Write-Host ""

Write-Host "Starting Advanced Antivirus System..." -ForegroundColor Cyan
Write-Host ""
Write-Host "📊 Dashboard will be available at: http://localhost:9090" -ForegroundColor Yellow
Write-Host "🛡️  Monitoring: All processes (including kernel-level)" -ForegroundColor Yellow
Write-Host "🔍 Detection: Heuristic + Online (VirusTotal)" -ForegroundColor Yellow
Write-Host ""
Write-Host "Press Ctrl+C to stop the antivirus system" -ForegroundColor Gray
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""

# Start the antivirus
try {
    & ".\antivirus.exe"
}
catch {
    Write-Host ""
    Write-Host "ERROR: Failed to start antivirus" -ForegroundColor Red
    Write-Host $_.Exception.Message -ForegroundColor Red
}

Write-Host ""
Write-Host "Antivirus system stopped." -ForegroundColor Yellow
Write-Host "Press any key to exit..." -ForegroundColor Gray
$null = $Host.UI.RawUI.ReadKey("NoEcho,IncludeKeyDown")
