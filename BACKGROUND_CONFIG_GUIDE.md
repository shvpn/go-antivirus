# Background Operation & Web Configuration Guide

## Overview
The antivirus now supports full background operation with web-based configuration management. You can control all aspects of the antivirus from the web interface without needing the terminal window.

## Running in Background Mode

### Method 1: Using PowerShell Script (Recommended)
```powershell
# Run as Administrator
.\run_background.ps1
```

This will:
- Start the antivirus with no console window
- Display the process ID for reference
- Automatically open the web interface in your browser

### Method 2: Using Batch File
```batch
run_background.bat
```

This starts the antivirus using the Windows `start /B` command.

### Method 3: Manual Start
```powershell
# Run as Administrator
Start-Process -FilePath ".\antivirus.exe" -WindowStyle Hidden
```

## Web-Based Configuration

### Settings Tab (⚙️ Settings)
Access comprehensive configuration options through the web interface:

#### Scan Interval Settings
- **Process Scan Interval**: Set how often to scan processes (1-300 seconds)
  - Default: 30 seconds
  - Lower values = more frequent scans = higher CPU usage
  - Higher values = less frequent scans = lower resource usage

- **Network Scan Interval**: Set how often to scan network connections (5-600 seconds)
  - Default: 60 seconds
  - Adjust based on your network activity monitoring needs

#### System Control
- **💾 Save Settings**: Apply new scan interval configurations
  - Changes take effect on the next scan cycle
  - Persists until you restart or change again

- **🔄 Reload Configuration**: Reset to last saved settings

- **🔴 Shutdown Service**: Gracefully stop the antivirus
  - Stops all monitoring activities
  - Closes web server
  - Confirmation required to prevent accidental shutdown

## Configuration Features

### Runtime Configuration Changes
All settings changes are applied in real-time without restarting the service:
- Modify scan intervals on the fly
- See changes take effect immediately on next scan cycle
- No service interruption

### Configuration Endpoints
The following API endpoints are available:

```
GET  /api/config/settings    - Retrieve current settings
POST /api/config/settings    - Update settings
POST /api/system/shutdown    - Gracefully shutdown the service
POST /api/system/restart     - Restart scanning (future feature)
```

### Example Configuration Request
```json
POST /api/config/settings
{
  "scan_interval": 45,
  "network_interval": 120
}
```

## Process Management

### Checking Running Status
```powershell
# Find running antivirus process
Get-Process | Where-Object {$_.ProcessName -eq "antivirus"}

# Check if web server is responding
Invoke-WebRequest -Uri "http://localhost:9090/api/processes" -UseBasicParsing
```

### Manual Shutdown Options

#### Option 1: Web Interface (Recommended)
1. Open http://localhost:9090
2. Navigate to ⚙️ Settings tab
3. Click "🔴 Shutdown Service"
4. Confirm the shutdown

#### Option 2: PowerShell
```powershell
# Find and stop by name
Stop-Process -Name "antivirus" -Force

# Or by PID (if you saved it)
Stop-Process -Id <PID> -Force
```

#### Option 3: Task Manager
1. Open Task Manager (Ctrl+Shift+Esc)
2. Find "antivirus.exe"
3. Right-click → End Task

## Best Practices

### Resource Management
- Start with default intervals (30s process, 60s network)
- Adjust based on system performance
- Monitor CPU usage in Task Manager
- Lower intervals for high-security scenarios
- Higher intervals for performance optimization

### Security Recommendations
- Always run as Administrator for kernel-level access
- Keep VirusTotal API key configured for online scanning
- Review Threats tab regularly
- Use Settings tab to tune performance vs. security balance

### Background Operation Tips
- Use PowerShell script for automatic browser launch
- Bookmark http://localhost:9090 for quick access
- Check process is running before accessing web interface
- Use graceful shutdown from web interface to ensure clean exit

## Troubleshooting

### Service Not Starting
```powershell
# Check if port 9090 is in use
netstat -ano | findstr :9090

# Check for errors (if running with console)
.\antivirus.exe
```

### Web Interface Not Accessible
1. Verify antivirus process is running
2. Check Windows Firewall isn't blocking port 9090
3. Ensure you're accessing http://localhost:9090 (not https)
4. Try restarting the service

### Configuration Changes Not Applied
- Wait for next scan cycle (check current intervals in Settings)
- Verify settings were saved (success message should appear)
- Check browser console for JavaScript errors (F12)

## Advanced Usage

### Custom Scan Intervals
```javascript
// Example: Set aggressive scanning
{
  "scan_interval": 5,      // Every 5 seconds
  "network_interval": 10   // Every 10 seconds
}

// Example: Set conservative scanning
{
  "scan_interval": 120,    // Every 2 minutes
  "network_interval": 300  // Every 5 minutes
}
```

### Monitoring with PowerShell
```powershell
# Watch antivirus process resource usage
while ($true) {
    Get-Process antivirus | Select-Object CPU, WorkingSet, Handles
    Start-Sleep -Seconds 5
}
```

### Automated Startup
Create a scheduled task to start antivirus on system boot:
```powershell
$action = New-ScheduledTaskAction -Execute "PowerShell.exe" `
    -Argument "-File C:\Users\User\Desktop\sh_analyst\run_background.ps1"
$trigger = New-ScheduledTaskTrigger -AtStartup
Register-ScheduledTask -TaskName "AntivirusService" `
    -Action $action -Trigger $trigger -RunLevel Highest
```

## Feature Summary

✅ Complete background operation (no terminal window)
✅ Web-based configuration management
✅ Runtime scan interval adjustments
✅ Graceful shutdown from web interface
✅ Persistent settings across scan cycles
✅ Multiple startup methods (script/batch/manual)
✅ Real-time configuration API
✅ Process monitoring and resource tracking

## Next Steps

1. Run antivirus in background: `.\run_background.ps1`
2. Open web interface: http://localhost:9090
3. Navigate to ⚙️ Settings tab
4. Configure scan intervals based on your needs
5. Monitor threats and processes from any tab
6. Use shutdown button when finished
