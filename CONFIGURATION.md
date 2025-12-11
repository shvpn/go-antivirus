# Configuration Guide - Advanced Antivirus System

## 🔧 Configuration Options

### VirusTotal API Configuration

#### Getting Your API Key
1. Visit: https://www.virustotal.com/gui/join-us
2. Create a free account (or sign in)
3. Go to your profile
4. Copy your API key

#### Setting API Key (Option 1 - Web Dashboard)
1. Start the antivirus system
2. Open http://localhost:8080
3. Find "VirusTotal API Key" section
4. Paste your key
5. Click "Save Key"

#### Setting API Key (Option 2 - Code)
Edit `threat_analyzer.go`, line ~27:
```go
return &ThreatAnalyzer{
    apiKey: "YOUR_API_KEY_HERE",  // Add your key here
    cache:       make(map[string]*ThreatResult),
    rateLimiter: limiter,
}
```
Then rebuild: `go build -o antivirus.exe`

### API Rate Limits

**Free Tier** (Default):
- 4 requests per minute
- 500 requests per day
- No support

**Premium Tier**:
- 1,000 requests per minute
- Unlimited daily requests
- Priority support
- Edit `threat_analyzer.go` to adjust rate limiter

### Scan Interval Configuration

**Default**: 5 seconds

**To Change**:
Edit `process_scanner.go`, line ~29:
```go
return &ProcessScanner{
    processes:    make(map[uint32]*ProcessInfo),
    drivers:      make(map[string]*DriverInfo),
    scanInterval: 5 * time.Second,  // Change this value
}
```

**Recommended Values**:
- High security: `2 * time.Second` (2 seconds)
- Balanced: `5 * time.Second` (5 seconds - default)
- Low CPU: `10 * time.Second` (10 seconds)
- Battery saving: `30 * time.Second` (30 seconds)

### Web Server Port Configuration

**Default**: 8080

**To Change**:
Edit `main.go`, line ~26:
```go
if err := http.ListenAndServe(":8080", server.Router()); err != nil {
```

Change `:8080` to your preferred port (e.g., `:9000`)

**Common Alternatives**:
- `:8000` - Alternative HTTP
- `:9000` - Alternative admin
- `:3000` - Development server
- `:5000` - Application server

### Cache Timeout Configuration

**Process Re-check Interval**:
Edit `process_scanner.go`, line ~76:
```go
if exists && time.Since(existing.LastChecked) < 30*time.Second {
    continue
}
```

Change `30*time.Second` to your preferred interval.

## 🎨 Dashboard Customization

### Changing Auto-Refresh Interval

Edit `web_server.go`, find the JavaScript section (near the bottom):
```javascript
// Auto-refresh every 5 seconds
loadData();
setInterval(() => {
    if (autoRefresh) loadData();
}, 5000);  // Change 5000 (milliseconds) to your preference
```

**Recommendations**:
- Real-time: `2000` (2 seconds)
- Balanced: `5000` (5 seconds - default)
- Low bandwidth: `10000` (10 seconds)
- Manual only: Remove the `setInterval` code

### Disabling Auto-Refresh

Change this line in the HTML:
```javascript
let autoRefresh = true;  // Change to false
```

## 🔍 Detection Customization

### Adding Custom Suspicious Paths

Edit `threat_analyzer.go`, line ~82:
```go
suspiciousPaths := []string{
    "\\temp\\",
    "\\tmp\\",
    "\\appdata\\local\\temp\\",
    "\\users\\public\\",
    "\\programdata\\",
    // Add your custom paths here:
    "\\downloads\\",
    "\\desktop\\",
}
```

### Adding Custom Suspicious Process Names

Edit `threat_analyzer.go`, line ~97:
```go
suspiciousNames := []string{
    "svchost", "csrss", "lsass", "winlogon", "services",
    // Add your custom process names here:
    "cryptominer",
    "keylogger",
}
```

### Adjusting Threat Level Sensitivity

Edit `threat_analyzer.go`, line ~112:
```go
if suspiciousIndicators >= 2 {
    threatLevel = "High"
    isSuspicious = true
} else if suspiciousIndicators == 1 {
    threatLevel = "Medium"
    isSuspicious = true
}
```

**More Sensitive** (lower thresholds):
```go
if suspiciousIndicators >= 1 {  // Changed from 2
    threatLevel = "High"
    isSuspicious = true
}
```

**Less Sensitive** (higher thresholds):
```go
if suspiciousIndicators >= 3 {  // Changed from 2
    threatLevel = "High"
    isSuspicious = true
} else if suspiciousIndicators >= 2 {  // Changed from 1
    threatLevel = "Medium"
    isSuspicious = true
}
```

### Configuring VirusTotal Detection Thresholds

Edit `threat_analyzer.go`, line ~185:
```go
if maliciousRatio >= 0.1 || stats.Malicious >= 5 {
    result.IsSuspicious = true
    result.ThreatLevel = "High"
```

**More Sensitive**:
```go
if maliciousRatio >= 0.05 || stats.Malicious >= 3 {  // Lower thresholds
```

**Less Sensitive**:
```go
if maliciousRatio >= 0.2 || stats.Malicious >= 10 {  // Higher thresholds
```

## 🛠️ Advanced Options

### Logging Configuration

**Enable File Logging**:
Add this to `main.go` after imports:
```go
func main() {
    // Enable logging to file
    logFile, err := os.OpenFile("antivirus.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
    if err == nil {
        defer logFile.Close()
        log.SetOutput(io.MultiWriter(os.Stdout, logFile))
    }
    
    // ... rest of main function
}
```

### Process Whitelist

**Exclude Trusted Processes**:
Add to `process_scanner.go` before scanning:
```go
var whitelist = map[string]bool{
    "explorer.exe": true,
    "chrome.exe":   true,
    "firefox.exe":  true,
    // Add more trusted processes
}

func (ps *ProcessScanner) ScanAllProcesses(analyzer *ThreatAnalyzer) {
    pids := ps.enumProcesses()
    
    for _, pid := range pids {
        info := ps.getProcessInfo(pid)
        
        // Skip whitelisted processes
        if whitelist[strings.ToLower(info.Name)] {
            continue
        }
        
        // ... continue with scan
    }
}
```

### Network Proxy Configuration

**For VirusTotal API behind proxy**:
Edit `threat_analyzer.go`, line ~141:
```go
// Add proxy configuration
proxyURL, _ := url.Parse("http://your-proxy:8080")
client := &http.Client{
    Timeout: 10 * time.Second,
    Transport: &http.Transport{
        Proxy: http.ProxyURL(proxyURL),
    },
}
```

### Performance Optimization

#### Reduce Memory Usage
Edit `process_scanner.go`, line ~217:
```go
var drivers [1024]uintptr  // Reduce from 1024 to 256
```

#### Limit Concurrent API Requests
Edit `threat_analyzer.go`, line ~30:
```go
limiter := make(chan struct{}, 2)  // Reduce from 4 to 2
```

#### Disable Kernel Driver Scanning
Edit `main.go`, remove or comment out:
```go
// ps.ScanKernelDrivers(analyzer)
```

## 📊 Dashboard Styling

### Changing Color Scheme

Edit `web_server.go`, in the CSS section:

**Background Gradient**:
```css
body {
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    /* Change colors to your preference */
}
```

**Primary Color**:
Find all `#667eea` and replace with your color

**Threat Colors**:
```css
.threat-high {
    background: #ff4757;  /* Red for high threats */
}
.threat-medium {
    background: #ffa502;  /* Orange for medium */
}
.threat-safe {
    background: #2ed573;  /* Green for safe */
}
```

### Dark Mode

Replace the gradient in body style:
```css
body {
    background: linear-gradient(135deg, #1e3c72 0%, #2a5298 100%);
    color: #fff;
}
.container {
    background: rgba(20, 20, 30, 0.95);
    color: #fff;
}
```

## 🔐 Security Hardening

### Disable File Deletion

Edit `web_server.go`, comment out the route:
```go
// r.HandleFunc("/api/file/delete", ws.handleDeleteFile).Methods("POST")
```

### Require Confirmation for Process Kill

Already implemented - browser shows confirmation dialog

### API Key Protection

Store API key in environment variable:
```powershell
$env:VIRUSTOTAL_API_KEY = "your-key-here"
.\antivirus.exe
```

Then modify `threat_analyzer.go`:
```go
apiKey := os.Getenv("VIRUSTOTAL_API_KEY")
return &ThreatAnalyzer{
    apiKey: apiKey,
    // ...
}
```

## 📝 Configuration File (Future Enhancement)

Create `config.json`:
```json
{
    "scan_interval_seconds": 5,
    "web_port": 8080,
    "virustotal_api_key": "",
    "auto_refresh_ms": 5000,
    "enable_kernel_scan": true,
    "log_file": "antivirus.log",
    "threat_threshold_high": 2,
    "threat_threshold_medium": 1
}
```

## 🔄 Applying Configuration Changes

After modifying any Go files:
```powershell
go build -o antivirus.exe
```

After modifying PowerShell scripts:
- No rebuild needed, just re-run the script

After modifying dashboard (HTML/CSS/JS in `web_server.go`):
- Rebuild required
- Refresh browser after restart

## 📦 Building with Custom Flags

### Optimize for Size
```powershell
go build -ldflags="-s -w" -o antivirus.exe
```

### Enable Race Detection (Debug)
```powershell
go build -race -o antivirus.exe
```

### Cross-compilation (from Linux/Mac)
```powershell
GOOS=windows GOARCH=amd64 go build -o antivirus.exe
```

## 💾 Backup Configuration

Before making changes:
1. Copy the entire folder
2. Or commit to git:
```powershell
git init
git add .
git commit -m "Backup before config changes"
```

---

**Configuration complete! Rebuild and restart to apply changes.** 🔧
