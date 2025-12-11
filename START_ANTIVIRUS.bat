@echo off
echo ================================================================
echo   ADVANCED ANTIVIRUS - AGGRESSIVE EDITION v3.0
echo   Windows 11 Optimized - Force Mode Enabled
echo ================================================================
echo.
echo Starting antivirus with MAXIMUM POWER...
echo.
echo Features Active:
echo   [X] Aggressive Process Termination
echo   [X] Force File Deletion
echo   [X] Complete Temp Cleanup
echo   [X] Enhanced Threat Detection
echo   [X] Improved VirusTotal Integration
echo.
echo Web Interface: http://localhost:9090
echo.
echo IMPORTANT: This antivirus is VERY AGGRESSIVE
echo            Review threats before taking action!
echo.
pause
echo.
echo Launching in 3 seconds...
timeout /t 3 /nobreak >nul
start "" "%~dp0antivirus.exe"
echo.
echo Antivirus started!
echo Access dashboard at: http://localhost:9090
echo.
timeout /t 3
