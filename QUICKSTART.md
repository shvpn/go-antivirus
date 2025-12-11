# Quick Start Guide - Advanced Antivirus System

## 🚀 Quick Start (3 Steps)

### Step 1: Run as Administrator
**IMPORTANT:** You MUST run as Administrator!

**Method A (Recommended):**
1. Right-click on `run_antivirus.ps1`
2. Select "Run with PowerShell (as Administrator)"

**Method B:**
1. Right-click on `antivirus.exe`
2. Select "Run as administrator"

**Method C:**
1. Open PowerShell as Administrator
2. Navigate to this folder
3. Run: `.\antivirus.exe`

### Step 2: Open Web Dashboard
Once started, open your browser and go to:
```
http://localhost:8080
```

### Step 3: (Optional) Configure VirusTotal API
1. Get free API key from: https://www.virustotal.com/gui/join-us
2. Paste it in the configuration section on the dashboard
3. Click "Save Key"

## 🎯 What You'll See

### Dashboard Features
- **Real-time Process List**: All running processes updated every 5 seconds
- **Threat Detection**: Color-coded threat levels (Red=High, Orange=Medium, Green=Safe)
- **Kernel Drivers**: Complete list of loaded drivers
- **Statistics**: Total processes, threats detected, scan status

### Taking Action
- **Kill Process**: Red "Kill" button - Terminates the process immediately
- **Delete File**: Orange "Delete" button - Removes the executable
- **Refresh**: Click the circular refresh button or wait for auto-refresh

## ⚠️ Safety Tips

### DO:
✅ Review process information before taking action
✅ Check the path and threat level
✅ Use VirusTotal API for better accuracy
✅ Kill unknown processes from suspicious locations

### DON'T:
❌ Kill system processes in C:\Windows\System32\
❌ Delete files without checking online first
❌ Terminate critical Windows processes (csrss.exe, smss.exe, etc.)

## 🔍 Interpreting Results

### Threat Levels Explained

**🔴 HIGH (Red)**
- Process flagged by multiple antivirus engines
- System process name running from wrong location
- Multiple suspicious indicators detected
- **Action**: Review carefully, likely malicious

**🟠 MEDIUM (Orange)**
- Some suspicious indicators present
- Running from temporary directories
- Unknown or rare executable
- **Action**: Investigate further before deleting

**🟢 SAFE (Green)**
- Known good file
- Running from legitimate location
- Verified by VirusTotal
- **Action**: No action needed

**⚪ UNKNOWN (Gray)**
- Insufficient data
- Not checked online
- Kernel-level process
- **Action**: Check online or investigate manually

## 📊 Common Suspicious Locations

Watch for processes running from:
- `C:\Users\<user>\AppData\Local\Temp\`
- `C:\Users\Public\`
- `C:\ProgramData\` (non-Microsoft software)
- `C:\Temp\` or `C:\tmp\`
- Desktop or Downloads folders

## 🛠️ Troubleshooting

### "Requires administrator privileges"
→ You must run as Administrator (see Step 1 above)

### Dashboard won't load
→ Check if antivirus.exe is running
→ Try: http://127.0.0.1:8080 instead
→ Check Windows Firewall settings

### No threats detected
→ That's good! Your system is clean
→ Add VirusTotal API key for better detection
→ Check "Kernel Drivers" tab for system-level components

### Too many false positives
→ This is normal for heuristic detection
→ Configure VirusTotal API for accurate results
→ Review process paths before taking action

## 🎓 Understanding the Data

### Process Information Columns

**PID**: Process ID number
- Used to identify the process
- Changes each time process starts

**Name**: Executable filename
- e.g., "chrome.exe", "notepad.exe"
- Check if name matches location

**Path**: Full file path
- Shows where the executable is located
- Critical for identifying malware

**Hash**: SHA-256 fingerprint
- Unique identifier of the file
- Used for VirusTotal lookups

**Details**: Detection information
- Heuristic analysis results
- VirusTotal scan results
- Reason for flagging

## 💡 Pro Tips

1. **First Run**: Let it scan for 30-60 seconds before taking action
2. **VirusTotal**: Get API key for accurate threat detection
3. **Regular Scans**: Leave it running in background
4. **Backup**: Export suspicious file hashes before deletion
5. **Research**: Google the process name if unsure
6. **Safe Mode**: For stubborn malware, try in Safe Mode

## 📞 Getting Help

### Before Killing a Process:
1. Check the path - is it in System32?
2. Google the process name
3. Check VirusTotal results
4. Look for multiple suspicious indicators

### Known Safe Processes:
- svchost.exe (in System32)
- explorer.exe (Windows Explorer)
- dwm.exe (Desktop Window Manager)
- chrome.exe, firefox.exe (browsers)
- Any Microsoft signed processes in Windows folders

### Common Malware Behaviors:
- System names in wrong locations
- Random names in temp folders
- No company information
- High threat level
- Multiple AV detections

## 🔄 Auto-Refresh

The dashboard automatically refreshes every 5 seconds:
- New processes appear automatically
- Threat levels update in real-time
- No manual refresh needed

## 🎯 Best Practices

1. **Start Clean**: First scan on a known clean system
2. **Monitor**: Leave running during normal usage
3. **React**: Investigate red/orange flagged processes
4. **Verify**: Use VirusTotal for confirmation
5. **Remove**: Delete confirmed threats
6. **Restart**: Reboot after deletions if needed

## 🚨 Emergency Stop

If something goes wrong:
1. Press `Ctrl+C` in the PowerShell window
2. Or close the PowerShell window
3. System will shutdown gracefully

## 📈 Performance Impact

- **CPU**: 1-5% during active scanning
- **RAM**: ~50-100 MB
- **Disk**: Minimal (only reads executables)
- **Network**: Only when using VirusTotal API

---

**You're now ready to protect your system! 🛡️**

For detailed information, see README.md
