# 🚀 START HERE - Antivirus Launch Guide

## Quick Start (30 seconds)

### Step 1: Launch Antivirus in Background
Right-click PowerShell → Run as Administrator, then:

```powershell
cd C:\Users\User\Desktop\sh_analyst
.\run_background.ps1
```

This will:
- ✅ Start antivirus with no console window
- ✅ Display the process ID
- ✅ Automatically open your browser to http://localhost:9090

### Step 2: Configure (Optional)
1. Click the **⚙️ Settings** tab
2. Adjust scan intervals if desired:
   - **Process Scan**: 1-300 seconds (default: 30s)
   - **Network Scan**: 5-600 seconds (default: 60s)
3. Click **💾 Save Settings**

### Step 3: Monitor Threats
- Check **⚠️ Threats** tab for any flagged processes
- Review **🌐 Network** for active connections
- Use **🧹 Cleaner** to remove temp files

---

## Alternative Launch Methods

### Method 2: Batch File
```batch
run_background.bat
```

### Method 3: With Terminal Window
```powershell
.\antivirus.exe
```

---

## Quick Actions

### Check if Running
```powershell
Get-Process antivirus
```

### Access Web Interface
Open browser to: **http://localhost:9090**

### Stop Antivirus
**Option 1** (Recommended): Web interface → ⚙️ Settings → 🔴 Shutdown Service

**Option 2**: PowerShell:
```powershell
Stop-Process -Name antivirus
```

---

## Configuration Presets

### High Security (Frequent Scans)
- Process: **5 seconds**
- Network: **10 seconds**
- CPU: Higher usage

### Balanced (Default)
- Process: **30 seconds**
- Network: **60 seconds**
- CPU: Moderate usage

### Low Impact (Performance)
- Process: **120 seconds**
- Network: **300 seconds**
- CPU: Minimal usage

---

## Troubleshooting

### "Access Denied" Error
✅ **Solution**: Run PowerShell as Administrator

### Port Already in Use
✅ **Solution**: Kill existing instance first:
```powershell
Stop-Process -Name antivirus -Force
```

### Web Interface Won't Load
✅ **Solution**: 
1. Check if running: `Get-Process antivirus`
2. Verify URL: http://localhost:9090 (not 8080)
3. Check firewall settings

### "Cannot run scripts" Error
✅ **Solution**: Enable script execution:
```powershell
Set-ExecutionPolicy -ExecutionPolicy RemoteSigned -Scope CurrentUser
```

---

## Dashboard Tabs Quick Reference

| Tab | Purpose | Key Actions |
|-----|---------|-------------|
| ⚠️ **Threats** | Flagged processes | Kill, Delete files |
| 📊 **All Processes** | Complete list | View details, Actions |
| 🌐 **Network** | Active connections | Scan network |
| 💿 **Software** | Installed programs | Scan software |
| 🧹 **Cleaner** | System cleanup | Clean temp, browser cache |
| ⚙️ **Settings** | Configuration | Adjust intervals, Shutdown |
| 🔩 **Drivers** | Kernel drivers | View system drivers |

---

## Optional: VirusTotal API Key

For enhanced online threat detection:

1. Visit: https://www.virustotal.com/gui/join-us
2. Create free account
3. Copy your API key
4. Paste in the **🔑 VirusTotal API Key** field on dashboard
5. Click **Save Key**

**Benefits**:
- Checks files against 70+ antivirus engines
- More accurate threat detection
- Online reputation checking

**Limits**: 4 requests/minute (free tier)

---

## System Requirements

- ✅ Windows 10/11
- ✅ Administrator privileges
- ✅ 50 MB disk space
- ✅ Internet connection (optional, for VirusTotal)

---

## Important Notes

⚠️ **Always run as Administrator** - Required for kernel-level access

⚠️ **Be careful killing processes** - System processes can crash Windows

⚠️ **Review before deleting** - Deleted files cannot be recovered easily

✅ **Use graceful shutdown** - Use Settings → Shutdown (not Task Manager)

---

## Getting Help

📚 **Documentation**:
- `README.md` - Complete feature documentation
- `BACKGROUND_CONFIG_GUIDE.md` - Detailed configuration guide
- `QUICK_REFERENCE.md` - Quick reference card
- `UPDATE_SUMMARY.md` - Latest changes

🔍 **Check Logs**: Console output shows detailed scanning information

🌐 **Web Console**: Press F12 in browser to see JavaScript console

---

## Next Steps After Launch

1. ✅ **Configure VirusTotal API** for better detection
2. ✅ **Review Threats tab** for any flagged processes
3. ✅ **Adjust scan intervals** in Settings based on your needs
4. ✅ **Run system cleaner** to remove temporary files
5. ✅ **Monitor network connections** for suspicious activity

---

## Default Configuration

| Setting | Value |
|---------|-------|
| Process Scan Interval | 30 seconds |
| Network Scan Interval | 60 seconds |
| Web Port | 9090 |
| Auto Refresh | Enabled |

---

## Emergency Stop

If you need to stop immediately:

```powershell
Stop-Process -Name antivirus -Force
```

Or press **Ctrl+Alt+Delete** → Task Manager → End "antivirus.exe"

---

## Success Checklist

After launch, verify:
- [ ] Process shows in Task Manager as "antivirus.exe"
- [ ] Web interface loads at http://localhost:9090
- [ ] Dashboard shows process count and statistics
- [ ] All tabs are accessible
- [ ] Settings tab shows configuration options

---

## Ready to Start?

```powershell
# Copy and paste this into Administrator PowerShell:
cd C:\Users\User\Desktop\sh_analyst; .\run_background.ps1
```

**Your antivirus will be running in 5 seconds!** 🛡️

---

*Build Date: December 11, 2025*
*Version: 2.0 with Background Operation & Web Configuration*
