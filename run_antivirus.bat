@echo off
:: Advanced Antivirus System Launcher
:: Right-click and select "Run as administrator"

title Advanced Antivirus System

echo.
echo ========================================
echo   Advanced Antivirus System Launcher
echo ========================================
echo.

:: Check for admin privileges
net session >nul 2>&1
if %errorLevel% neq 0 (
    echo [ERROR] This program requires Administrator privileges!
    echo.
    echo Please:
    echo   1. Right-click this file
    echo   2. Select "Run as administrator"
    echo.
    pause
    exit /b 1
)

echo [OK] Running with Administrator privileges
echo.

:: Check if antivirus.exe exists
if not exist "antivirus.exe" (
    echo [ERROR] antivirus.exe not found!
    echo Please ensure the file is in the same directory.
    echo.
    pause
    exit /b 1
)

echo [OK] Antivirus executable found
echo.
echo Starting Advanced Antivirus System...
echo.
echo Dashboard will be available at: http://localhost:9090
echo.
echo Press Ctrl+C to stop the antivirus system
echo ========================================
echo.

:: Start the antivirus
antivirus.exe

echo.
echo Antivirus system stopped.
pause
