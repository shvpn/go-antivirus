# 🚀 Quick Reference - New Features

## Background Operation

### Start Antivirus (No Console Window)
```powershell
# Recommended method
.\run_background.ps1
```

### Check if Running
```powershell
Get-Process antivirus
```

### Stop from Command Line
```powershell
Stop-Process -Name antivirus
```

## Web Configuration

### Access Dashboard
```
http://localhost:9090
```

### Settings Tab Quick Actions

| Action | Description | Range |
|--------|-------------|-------|
| Process Scan Interval | How often to scan processes | 1-300 seconds |
| Network Scan Interval | How often to scan network | 5-600 seconds |
| Save Settings | Apply changes immediately | - |
| Shutdown Service | Stop antivirus gracefully | - |

## Configuration API

### Get Current Settings
```bash
curl http://localhost:9090/api/config/settings
```

Response:
```json
{
  "scan_interval": 30,
  "network_interval": 60,
  "auto_refresh_web": true,
  "port": 9090
}
```

### Update Settings
```bash
curl -X POST http://localhost:9090/api/config/settings \
  -H "Content-Type: application/json" \
  -d '{"scan_interval": 45, "network_interval": 120}'
```

### Shutdown Service
```bash
curl -X POST http://localhost:9090/api/system/shutdown
```

## Common Configurations

### High Security (Frequent Scans)
- Process: 5 seconds
- Network: 10 seconds
- Higher CPU usage

### Balanced (Default)
- Process: 30 seconds
- Network: 60 seconds
- Moderate CPU usage

### Low Impact (Performance Mode)
- Process: 120 seconds (2 minutes)
- Network: 300 seconds (5 minutes)
- Minimal CPU usage

## Quick Troubleshooting

### Service Won't Start
```powershell
# Check port availability
netstat -ano | findstr :9090

# Check if already running
Get-Process antivirus

# Kill existing instance
Stop-Process -Name antivirus -Force
```

### Web Interface Not Loading
1. Verify service is running: `Get-Process antivirus`
2. Check firewall: Allow port 9090
3. Try: http://127.0.0.1:9090

### Settings Not Saving
1. Check browser console (F12) for errors
2. Verify values are within valid ranges
3. Wait for next scan cycle to see changes

## Keyboard Shortcuts

| Key | Action |
|-----|--------|
| F5 | Refresh current tab |
| Ctrl+R | Reload page |
| F12 | Open browser console |

## Tab Navigation

| Tab | Hotkey | Description |
|-----|--------|-------------|
| ⚠️ Threats | Click | Flagged processes only |
| 📊 All Processes | Click | Complete process list |
| 🌐 Network | Click | Network connections |
| 💿 Software | Click | Installed programs |
| 🧹 Cleaner | Click | System cleanup tools |
| ⚙️ Settings | Click | Configuration & control |
| 🔩 Drivers | Click | Kernel drivers |

## File Locations

| File | Purpose |
|------|---------|
| `antivirus.exe` | Main executable |
| `run_background.ps1` | Background launcher |
| `run_background.bat` | Alternative launcher |
| `BACKGROUND_CONFIG_GUIDE.md` | Detailed guide |
| `README.md` | Full documentation |

## Default Values

| Setting | Default | Description |
|---------|---------|-------------|
| Process Scan | 30s | Process monitoring interval |
| Network Scan | 60s | Network monitoring interval |
| Web Port | 9090 | HTTP server port |
| Auto Refresh | Enabled | Dashboard auto-update |

## Best Practices

✅ **DO**:
- Run as Administrator
- Configure VirusTotal API key
- Start with default intervals
- Use Settings tab for changes
- Monitor CPU usage
- Use graceful shutdown

❌ **DON'T**:
- Run without admin rights
- Set intervals too low (<5s)
- Kill process from Task Manager (use web shutdown)
- Change settings during active scan
- Ignore high CPU warnings

## Support Resources

- Main README: `README.md`
- Configuration Guide: `BACKGROUND_CONFIG_GUIDE.md`
- Enhanced Features: `ENHANCED_FEATURES.md`
- Quick Start: `QUICKSTART.md`

## Version Information

**Latest Build**: 2025-12-11
**Features Added**:
- Background operation support
- Web-based configuration
- Runtime scan interval adjustment
- Graceful shutdown from web
- Configuration API endpoints

**Build Command**:
```powershell
go build -o antivirus.exe
```

## Getting Help

1. Check console output for errors
2. Review browser console (F12) for JavaScript errors
3. Verify admin privileges
4. Check documentation files
5. Test with default settings

---

**Quick Start**: `.\run_background.ps1` → Open http://localhost:9090 → Configure in ⚙️ Settings
