@echo off
echo Starting Antivirus in background mode...
start /B "" "%~dp0antivirus.exe"
echo Antivirus is now running in background.
echo Access the web interface at: http://localhost:9090
timeout /t 3
