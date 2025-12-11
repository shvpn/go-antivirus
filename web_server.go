package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
)

type WebServer struct {
	scanner  *ProcessScanner
	analyzer *ThreatAnalyzer
	cleaner  *SystemCleaner
	config   *ConfigManager
}

func NewWebServer(scanner *ProcessScanner, analyzer *ThreatAnalyzer, cleaner *SystemCleaner, config *ConfigManager) *WebServer {
	return &WebServer{
		scanner:  scanner,
		analyzer: analyzer,
		cleaner:  cleaner,
		config:   config,
	}
}

func (ws *WebServer) Router() *mux.Router {
	r := mux.NewRouter()

	// Serve static files
	r.HandleFunc("/", ws.handleIndex).Methods("GET")

	// API endpoints
	r.HandleFunc("/api/processes", ws.handleGetProcesses).Methods("GET")
	r.HandleFunc("/api/threats", ws.handleGetThreats).Methods("GET")
	r.HandleFunc("/api/drivers", ws.handleGetDrivers).Methods("GET")
	r.HandleFunc("/api/network", ws.handleGetNetwork).Methods("GET")
	r.HandleFunc("/api/software", ws.handleGetSoftware).Methods("GET")
	r.HandleFunc("/api/tempfiles", ws.handleGetTempFiles).Methods("GET")
	r.HandleFunc("/api/process/{pid}/kill", ws.handleKillProcess).Methods("POST")
	r.HandleFunc("/api/file/delete", ws.handleDeleteFile).Methods("POST")
	r.HandleFunc("/api/clean/temp", ws.handleCleanTemp).Methods("POST")
	r.HandleFunc("/api/clean/browser", ws.handleCleanBrowser).Methods("POST")
	r.HandleFunc("/api/scan/network", ws.handleScanNetwork).Methods("POST")
	r.HandleFunc("/api/scan/software", ws.handleScanSoftware).Methods("POST")
	r.HandleFunc("/api/scan/temp", ws.handleScanTemp).Methods("POST")
	r.HandleFunc("/api/config/apikey", ws.handleSetAPIKey).Methods("POST")
	r.HandleFunc("/api/config/settings", ws.handleGetConfig).Methods("GET")
	r.HandleFunc("/api/config/settings", ws.handleSetConfig).Methods("POST")
	r.HandleFunc("/api/system/shutdown", ws.handleShutdown).Methods("POST")
	r.HandleFunc("/api/system/restart", ws.handleRestart).Methods("POST")
	r.HandleFunc("/api/stats", ws.handleGetStats).Methods("GET")

	return r
}

func (ws *WebServer) handleIndex(w http.ResponseWriter, r *http.Request) {
	html := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Advanced Antivirus System</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        
        body {
            font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: #333;
            min-height: 100vh;
            padding: 20px;
        }
        
        .container {
            max-width: 1600px;
            margin: 0 auto;
            background: rgba(255, 255, 255, 0.95);
            border-radius: 20px;
            padding: 30px;
            box-shadow: 0 20px 60px rgba(0, 0, 0, 0.3);
        }
        
        header {
            text-align: center;
            margin-bottom: 30px;
            padding-bottom: 20px;
            border-bottom: 3px solid #667eea;
        }
        
        h1 {
            color: #667eea;
            font-size: 2.5em;
            margin-bottom: 10px;
            text-shadow: 2px 2px 4px rgba(0, 0, 0, 0.1);
        }
        
        .status-bar {
            display: flex;
            justify-content: space-around;
            margin-bottom: 30px;
            padding: 20px;
            background: linear-gradient(135deg, #f093fb 0%, #f5576c 100%);
            border-radius: 15px;
            color: white;
        }
        
        .stat-box {
            text-align: center;
        }
        
        .stat-number {
            font-size: 2.5em;
            font-weight: bold;
            display: block;
        }
        
        .stat-label {
            font-size: 0.9em;
            opacity: 0.9;
        }
        
        .config-section {
            margin-bottom: 20px;
            padding: 15px;
            background: #f8f9fa;
            border-radius: 10px;
        }
        
        .config-section input {
            padding: 10px;
            width: 400px;
            border: 2px solid #667eea;
            border-radius: 5px;
            font-size: 1em;
        }
        
        .config-section button {
            padding: 10px 20px;
            background: #667eea;
            color: white;
            border: none;
            border-radius: 5px;
            cursor: pointer;
            font-size: 1em;
            margin-left: 10px;
        }
        
        .config-section button:hover {
            background: #5568d3;
        }
        
        .tabs {
            display: flex;
            gap: 10px;
            margin-bottom: 20px;
        }
        
        .tab {
            padding: 12px 24px;
            background: #e9ecef;
            border: none;
            border-radius: 8px;
            cursor: pointer;
            font-size: 1em;
            transition: all 0.3s;
        }
        
        .tab.active {
            background: #667eea;
            color: white;
            transform: translateY(-2px);
            box-shadow: 0 4px 8px rgba(102, 126, 234, 0.3);
        }
        
        .tab-content {
            display: none;
        }
        
        .tab-content.active {
            display: block;
        }
        
        .process-table {
            width: 100%;
            border-collapse: collapse;
            background: white;
            border-radius: 10px;
            overflow: hidden;
            box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
        }
        
        .process-table th {
            background: #667eea;
            color: white;
            padding: 15px;
            text-align: left;
            font-weight: 600;
        }
        
        .process-table td {
            padding: 12px 15px;
            border-bottom: 1px solid #e9ecef;
        }
        
        .process-table tr:hover {
            background: #f8f9fa;
        }
        
        .threat-badge {
            padding: 5px 12px;
            border-radius: 20px;
            font-size: 0.85em;
            font-weight: bold;
            display: inline-block;
        }
        
        .threat-high {
            background: #ff4757;
            color: white;
        }
        
        .threat-medium {
            background: #ffa502;
            color: white;
        }
        
        .threat-safe {
            background: #2ed573;
            color: white;
        }
        
        .threat-unknown {
            background: #a4b0be;
            color: white;
        }
        
        .action-btn {
            padding: 6px 12px;
            margin: 2px;
            border: none;
            border-radius: 5px;
            cursor: pointer;
            font-size: 0.85em;
            transition: all 0.2s;
        }
        
        .kill-btn {
            background: #ff4757;
            color: white;
        }
        
        .kill-btn:hover {
            background: #ee5a6f;
            transform: scale(1.05);
        }
        
        .delete-btn {
            background: #ff6348;
            color: white;
        }
        
        .delete-btn:hover {
            background: #ff7f50;
            transform: scale(1.05);
        }
        
        .refresh-btn {
            position: fixed;
            bottom: 30px;
            right: 30px;
            width: 60px;
            height: 60px;
            border-radius: 50%;
            background: #667eea;
            color: white;
            border: none;
            font-size: 1.5em;
            cursor: pointer;
            box-shadow: 0 4px 12px rgba(102, 126, 234, 0.4);
            transition: all 0.3s;
        }
        
        .refresh-btn:hover {
            transform: rotate(180deg) scale(1.1);
            box-shadow: 0 6px 20px rgba(102, 126, 234, 0.6);
        }
        
        .alert {
            padding: 15px;
            margin-bottom: 20px;
            border-radius: 8px;
            font-weight: 500;
        }
        
        .alert-success {
            background: #d4edda;
            color: #155724;
            border: 1px solid #c3e6cb;
        }
        
        .alert-error {
            background: #f8d7da;
            color: #721c24;
            border: 1px solid #f5c6cb;
        }
        
        .hash-cell {
            font-family: 'Courier New', monospace;
            font-size: 0.8em;
            max-width: 150px;
            overflow: hidden;
            text-overflow: ellipsis;
            white-space: nowrap;
        }
        
        .loading {
            text-align: center;
            padding: 40px;
            font-size: 1.2em;
            color: #667eea;
        }
        
        @keyframes spin {
            0% { transform: rotate(0deg); }
            100% { transform: rotate(360deg); }
        }
        
        .spinner {
            border: 4px solid #f3f3f3;
            border-top: 4px solid #667eea;
            border-radius: 50%;
            width: 40px;
            height: 40px;
            animation: spin 1s linear infinite;
            margin: 20px auto;
        }
    </style>
</head>
<body>
    <div class="container">
        <header>
            <h1>🛡️ Advanced Antivirus System</h1>
            <p>Real-time Process & Kernel Monitoring with Online Threat Detection</p>
        </header>
        
        <div class="status-bar">
            <div class="stat-box">
                <span class="stat-number" id="totalProcesses">0</span>
                <span class="stat-label">Total Processes</span>
            </div>
            <div class="stat-box">
                <span class="stat-number" id="threatsDetected">0</span>
                <span class="stat-label">⚠️ Threats</span>
            </div>
            <div class="stat-box">
                <span class="stat-number" id="networkConnections">0</span>
                <span class="stat-label">🌐 Connections</span>
            </div>
            <div class="stat-box">
                <span class="stat-number" id="installedSoftware">0</span>
                <span class="stat-label">💿 Software</span>
            </div>
            <div class="stat-box">
                <span class="stat-number" id="totalDrivers">0</span>
                <span class="stat-label">⚙️ Drivers</span>
            </div>
        </div>
        
        <div class="config-section">
            <strong>🔑 VirusTotal API Key:</strong>
            <input type="text" id="apiKey" placeholder="Enter your VirusTotal API key for online scanning">
            <button onclick="setAPIKey()">Save Key</button>
            <small style="display: block; margin-top: 5px; color: #666;">
                Get your free API key at <a href="https://www.virustotal.com/gui/join-us" target="_blank">virustotal.com</a>
            </small>
        </div>
        
        <div id="alertBox"></div>
        
        <div class="tabs">
            <button class="tab active" onclick="switchTab('threats')">⚠️ Threats</button>
            <button class="tab" onclick="switchTab('processes')">📊 All Processes</button>
            <button class="tab" onclick="switchTab('network')">🌐 Network</button>
            <button class="tab" onclick="switchTab('software')">💿 Software</button>
            <button class="tab" onclick="switchTab('cleaner')">🧹 Cleaner</button>
            <button class="tab" onclick="switchTab('settings')">⚙️ Settings</button>
            <button class="tab" onclick="switchTab('drivers')">🔩 Drivers</button>
        </div>
        
        <div id="threats" class="tab-content active">
            <div class="loading">
                <div class="spinner"></div>
                Loading threats...
            </div>
        </div>
        
        <div id="processes" class="tab-content">
            <div class="loading">
                <div class="spinner"></div>
                Loading processes...
            </div>
        </div>
        
        <div id="network" class="tab-content">
            <div style="margin-bottom: 15px;">
                <button class="config-section button" onclick="scanNetwork()" style="padding: 10px 20px;">🔄 Scan Network Now</button>
            </div>
            <div class="loading">
                <div class="spinner"></div>
                Loading network connections...
            </div>
        </div>
        
        <div id="software" class="tab-content">
            <div style="margin-bottom: 15px;">
                <button class="config-section button" onclick="scanSoftware()" style="padding: 10px 20px;">🔄 Scan Software Now</button>
            </div>
            <div class="loading">
                <div class="spinner"></div>
                Loading installed software...
            </div>
        </div>
        
        <div id="cleaner" class="tab-content">
            <div style="margin-bottom: 20px; padding: 20px; background: #f8f9fa; border-radius: 10px;">
                <h3 style="margin-bottom: 15px;">🧹 System Cleaner</h3>
                <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 15px;">
                    <button class="action-btn" onclick="scanTemp()" style="padding: 15px; background: #667eea;">
                        🔍 Scan Temp Files
                    </button>
                    <button class="action-btn" onclick="cleanTemp()" style="padding: 15px; background: #ff6348;">
                        🗑️ Clean Temp Files (7+ days)
                    </button>
                    <button class="action-btn" onclick="cleanBrowser()" style="padding: 15px; background: #2ed573;">
                        🌐 Clean Browser Cache
                    </button>
                    <button class="action-btn" onclick="loadData()" style="padding: 15px; background: #ffa502;">
                        ♻️ Refresh All Data
                    </button>
                </div>
            </div>
            <div class="loading">
                <div class="spinner"></div>
                Loading temp files...
            </div>
        </div>
        
        <div id="settings" class="tab-content">
            <h2 style="margin-bottom: 20px;">⚙️ System Settings</h2>
            
            <div style="background: #f8f9fa; padding: 20px; border-radius: 10px; margin-bottom: 20px;">
                <h3 style="margin-bottom: 15px;">🔄 Scan Intervals</h3>
                <div style="margin-bottom: 15px;">
                    <label style="display: block; margin-bottom: 5px;"><strong>Process Scan Interval (seconds):</strong></label>
                    <input type="number" id="scanInterval" min="1" max="300" value="5" style="padding: 10px; width: 200px; border: 2px solid #667eea; border-radius: 5px;">
                    <small style="display: block; margin-top: 5px; color: #666;">How often to scan processes (1-300 seconds)</small>
                </div>
                <div style="margin-bottom: 15px;">
                    <label style="display: block; margin-bottom: 5px;"><strong>Network Scan Interval (seconds):</strong></label>
                    <input type="number" id="networkInterval" min="5" max="600" value="30" style="padding: 10px; width: 200px; border: 2px solid #667eea; border-radius: 5px;">
                    <small style="display: block; margin-top: 5px; color: #666;">How often to scan network (5-600 seconds)</small>
                </div>
                <button class="action-btn" onclick="saveSettings()" style="padding: 12px 30px; background: #667eea; color: white;">
                    💾 Save Settings
                </button>
            </div>
            
            <div style="background: #fff3cd; padding: 20px; border-radius: 10px; margin-bottom: 20px; border: 2px solid #ffa502;">
                <h3 style="margin-bottom: 15px; color: #856404;">🎛️ System Control</h3>
                <p style="margin-bottom: 15px; color: #856404;">Control the antivirus system directly from the web interface.</p>
                <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 15px;">
                    <button class="action-btn" onclick="loadSettings()" style="padding: 15px; background: #667eea;">
                        🔄 Reload Settings
                    </button>
                    <button class="action-btn" onclick="loadData()" style="padding: 15px; background: #2ed573;">
                        ♻️ Refresh All Data
                    </button>
                </div>
            </div>
            
            <div style="background: #f8d7da; padding: 20px; border-radius: 10px; border: 2px solid #ff4757;">
                <h3 style="margin-bottom: 15px; color: #721c24;">⚠️ System Shutdown</h3>
                <p style="margin-bottom: 15px; color: #721c24;">
                    <strong>Warning:</strong> This will completely stop the antivirus system. 
                    You will need to manually restart it to continue protection.
                </p>
                <button class="action-btn" onclick="shutdownSystem()" style="padding: 15px 30px; background: #ff4757; color: white; font-weight: bold;">
                    🛑 Shutdown Antivirus System
                </button>
            </div>
        </div>
        
        <div id="drivers" class="tab-content">
            <div class="loading">
                <div class="spinner"></div>
                Loading drivers...
            </div>
        </div>
        
        <button class="refresh-btn" onclick="loadData()">↻</button>
    </div>
    
    <script>
        let autoRefresh = true;
        
        function switchTab(tab) {
            document.querySelectorAll('.tab').forEach(t => t.classList.remove('active'));
            document.querySelectorAll('.tab-content').forEach(c => c.classList.remove('active'));
            
            event.target.classList.add('active');
            document.getElementById(tab).classList.add('active');
            
            // Load settings when settings tab is opened
            if (tab === 'settings') {
                loadSettings();
            }
        }
        
        function showAlert(message, type) {
            const alertBox = document.getElementById('alertBox');
            alertBox.innerHTML = '<div class="alert alert-' + type + '">' + message + '</div>';
            setTimeout(() => alertBox.innerHTML = '', 5000);
        }
        
        async function setAPIKey() {
            const apiKey = document.getElementById('apiKey').value;
            try {
                const response = await fetch('/api/config/apikey', {
                    method: 'POST',
                    headers: {'Content-Type': 'application/json'},
                    body: JSON.stringify({api_key: apiKey})
                });
                if (response.ok) {
                    showAlert('API Key saved successfully!', 'success');
                } else {
                    showAlert('Failed to save API key', 'error');
                }
            } catch (error) {
                showAlert('Error: ' + error.message, 'error');
            }
        }
        
        async function loadProcesses() {
            try {
                const response = await fetch('/api/processes');
                const processes = await response.json();
                
                let threats = 0;
                let html = '<table class="process-table"><thead><tr>' +
                    '<th>PID</th><th>Name</th><th>Path</th><th>Hash</th>' +
                    '<th>Threat Level</th><th>Details</th><th>Actions</th>' +
                    '</tr></thead><tbody>';
                
                processes.forEach(proc => {
                    if (proc.IsSuspicious) threats++;
                    
                    const threatClass = proc.ThreatLevel === 'High' ? 'threat-high' :
                                      proc.ThreatLevel === 'Medium' ? 'threat-medium' :
                                      proc.ThreatLevel === 'Safe' ? 'threat-safe' : 'threat-unknown';
                    
                    const rowStyle = proc.IsSuspicious ? 'background: #ffe5e5;' : '';
                    
                    html += '<tr style="' + rowStyle + '">' +
                        '<td>' + proc.PID + '</td>' +
                        '<td>' + escapeHtml(proc.Name) + '</td>' +
                        '<td style="font-size: 0.85em; max-width: 300px; overflow: hidden; text-overflow: ellipsis;">' + 
                            escapeHtml(proc.Path) + '</td>' +
                        '<td class="hash-cell" title="' + proc.Hash + '">' + proc.Hash + '</td>' +
                        '<td><span class="threat-badge ' + threatClass + '">' + proc.ThreatLevel + '</span></td>' +
                        '<td style="max-width: 250px; font-size: 0.9em;">' + escapeHtml(proc.OnlineResult) + '</td>' +
                        '<td>' +
                            '<button class="action-btn kill-btn" onclick="killProcess(' + proc.PID + ')">Kill</button>';
                    
                    if (proc.Path !== '') {
                        html += '<button class="action-btn delete-btn" onclick="deleteFile(\'' + 
                            escapeHtml(proc.Path).replace(/'/g, "\\'") + '\')">Delete</button>';
                    }
                    
                    html += '</td></tr>';
                });
                
                html += '</tbody></table>';
                document.getElementById('processes').innerHTML = html;
                document.getElementById('totalProcesses').textContent = processes.length;
                document.getElementById('threatsDetected').textContent = threats;
                
                // Update other stats
                fetch('/api/network').then(r => r.json()).then(data => {
                    document.getElementById('networkConnections').textContent = data.length;
                }).catch(() => {});
                
                fetch('/api/software').then(r => r.json()).then(data => {
                    document.getElementById('installedSoftware').textContent = data.length;
                }).catch(() => {});
            } catch (error) {
                document.getElementById('processes').innerHTML = 
                    '<div class="loading">Error loading processes: ' + error.message + '</div>';
            }
        }
        
        async function loadDrivers() {
            try {
                const response = await fetch('/api/drivers');
                const drivers = await response.json();
                
                let html = '<table class="process-table"><thead><tr>' +
                    '<th>Name</th><th>Base Address</th><th>Status</th><th>Last Checked</th>' +
                    '</tr></thead><tbody>';
                
                drivers.forEach(driver => {
                    const statusClass = driver.IsSuspicious ? 'threat-high' : 'threat-safe';
                    const statusText = driver.IsSuspicious ? 'Suspicious' : 'Safe';
                    
                    html += '<tr>' +
                        '<td>' + escapeHtml(driver.Name) + '</td>' +
                        '<td style="font-family: monospace;">0x' + driver.BaseAddress.toString(16).toUpperCase() + '</td>' +
                        '<td><span class="threat-badge ' + statusClass + '">' + statusText + '</span></td>' +
                        '<td>' + new Date(driver.LastChecked).toLocaleString() + '</td>' +
                        '</tr>';
                });
                
                html += '</tbody></table>';
                document.getElementById('drivers').innerHTML = html;
                document.getElementById('totalDrivers').textContent = drivers.length;
            } catch (error) {
                document.getElementById('drivers').innerHTML = 
                    '<div class="loading">Error loading drivers: ' + error.message + '</div>';
            }
        }
        
        async function killProcess(pid) {
            if (!confirm('Are you sure you want to kill process ' + pid + '?')) return;
            
            try {
                const response = await fetch('/api/process/' + pid + '/kill', {method: 'POST'});
                const result = await response.json();
                
                if (response.ok) {
                    showAlert('Process ' + pid + ' terminated successfully', 'success');
                    loadData();
                } else {
                    showAlert('Failed to kill process: ' + result.error, 'error');
                }
            } catch (error) {
                showAlert('Error: ' + error.message, 'error');
            }
        }
        
        async function deleteFile(path) {
            if (!confirm('Are you sure you want to delete: ' + path + '?')) return;
            
            try {
                const response = await fetch('/api/file/delete', {
                    method: 'POST',
                    headers: {'Content-Type': 'application/json'},
                    body: JSON.stringify({path: path})
                });
                const result = await response.json();
                
                if (response.ok) {
                    showAlert('File deleted successfully (may require reboot)', 'success');
                    loadData();
                } else {
                    showAlert('Failed to delete file: ' + result.error, 'error');
                }
            } catch (error) {
                showAlert('Error: ' + error.message, 'error');
            }
        }
        
        async function loadThreats() {
            try {
                const response = await fetch('/api/threats');
                const threats = await response.json();
                
                let html = '<h2 style="color: #ff4757; margin-bottom: 20px;">⚠️ Detected Threats (' + threats.length + ')</h2>';
                
                if (threats.length === 0) {
                    html += '<div style="padding: 40px; text-align: center; background: #d4edda; border-radius: 10px;">' +
                        '<h3 style="color: #155724;">✅ No Threats Detected!</h3>' +
                        '<p>Your system is clean and secure.</p></div>';
                    document.getElementById('threats').innerHTML = html;
                    return;
                }
                
                html += '<table class="process-table"><thead><tr>' +
                    '<th>PID</th><th>Name</th><th>Path</th><th>Hash</th>' +
                    '<th>Threat Level</th><th>Details</th><th>Actions</th>' +
                    '</tr></thead><tbody>';
                
                threats.forEach(proc => {
                    const threatClass = proc.ThreatLevel === 'High' ? 'threat-high' :
                                      proc.ThreatLevel === 'Medium' ? 'threat-medium' : 'threat-unknown';
                    
                    html += '<tr style="background: #ffe5e5;">' +
                        '<td>' + proc.PID + '</td>' +
                        '<td><strong>' + escapeHtml(proc.Name) + '</strong></td>' +
                        '<td style="font-size: 0.85em; max-width: 300px;">' + escapeHtml(proc.Path) + '</td>' +
                        '<td class="hash-cell" title="' + proc.Hash + '">' + proc.Hash + '</td>' +
                        '<td><span class="threat-badge ' + threatClass + '">' + proc.ThreatLevel + '</span></td>' +
                        '<td style="max-width: 250px; font-size: 0.9em;">' + escapeHtml(proc.OnlineResult) + '</td>' +
                        '<td>' +
                            '<button class="action-btn kill-btn" onclick="killProcess(' + proc.PID + ')">Kill</button>';
                    
                    if (proc.Path !== '') {
                        html += '<button class="action-btn delete-btn" onclick="deleteFile(\'' + 
                            escapeHtml(proc.Path).replace(/'/g, "\\'") + '\')">Delete</button>';
                    }
                    
                    html += '</td></tr>';
                });
                
                html += '</tbody></table>';
                document.getElementById('threats').innerHTML = html;
            } catch (error) {
                document.getElementById('threats').innerHTML = 
                    '<div class="loading">Error loading threats: ' + error.message + '</div>';
            }
        }
        
        async function loadNetwork() {
            try {
                const response = await fetch('/api/network');
                const connections = await response.json();
                
                let html = '<h2 style="margin-bottom: 20px;">🌐 Network Connections (' + connections.length + ')</h2>';
                html += '<table class="process-table"><thead><tr>' +
                    '<th>PID</th><th>Process</th><th>Protocol</th><th>Local</th><th>Remote</th><th>State</th><th>Status</th>' +
                    '</tr></thead><tbody>';
                
                connections.forEach(conn => {
                    const rowStyle = conn.IsSuspicious ? 'background: #ffe5e5;' : '';
                    const statusClass = conn.IsSuspicious ? 'threat-high' : 'threat-safe';
                    const statusText = conn.IsSuspicious ? 'Suspicious' : 'Safe';
                    
                    html += '<tr style="' + rowStyle + '">' +
                        '<td>' + conn.PID + '</td>' +
                        '<td>' + escapeHtml(conn.ProcessName) + '</td>' +
                        '<td>' + conn.Protocol + '</td>' +
                        '<td style="font-family: monospace; font-size: 0.9em;">' + conn.LocalAddr + '</td>' +
                        '<td style="font-family: monospace; font-size: 0.9em;">' + conn.RemoteAddr + '</td>' +
                        '<td>' + conn.State + '</td>' +
                        '<td><span class="threat-badge ' + statusClass + '">' + statusText + '</span></td>' +
                        '</tr>';
                });
                
                html += '</tbody></table>';
                document.getElementById('network').innerHTML = 
                    '<div style="margin-bottom: 15px;"><button class="config-section button" onclick="scanNetwork()" style="padding: 10px 20px;">🔄 Scan Network Now</button></div>' + html;
            } catch (error) {
                document.getElementById('network').innerHTML = 
                    '<div class="loading">Error loading network: ' + error.message + '</div>';
            }
        }
        
        async function loadSoftware() {
            try {
                const response = await fetch('/api/software');
                const software = await response.json();
                
                let html = '<h2 style="margin-bottom: 20px;">💿 Installed Software (' + software.length + ')</h2>';
                html += '<table class="process-table"><thead><tr>' +
                    '<th>Name</th><th>Location</th><th>Install Date</th><th>Status</th>' +
                    '</tr></thead><tbody>';
                
                software.forEach(sw => {
                    const rowStyle = sw.IsSuspicious ? 'background: #ffe5e5;' : '';
                    const statusClass = sw.IsSuspicious ? 'threat-high' : 'threat-safe';
                    const statusText = sw.IsSuspicious ? 'Suspicious' : 'Safe';
                    
                    html += '<tr style="' + rowStyle + '">' +
                        '<td><strong>' + escapeHtml(sw.Name) + '</strong></td>' +
                        '<td style="font-size: 0.85em;">' + escapeHtml(sw.Location) + '</td>' +
                        '<td>' + sw.InstallDate + '</td>' +
                        '<td><span class="threat-badge ' + statusClass + '">' + statusText + '</span></td>' +
                        '</tr>';
                });
                
                html += '</tbody></table>';
                document.getElementById('software').innerHTML = 
                    '<div style="margin-bottom: 15px;"><button class="config-section button" onclick="scanSoftware()" style="padding: 10px 20px;">🔄 Scan Software Now</button></div>' + html;
            } catch (error) {
                document.getElementById('software').innerHTML = 
                    '<div class="loading">Error loading software: ' + error.message + '</div>';
            }
        }
        
        async function loadTempFiles() {
            try {
                const response = await fetch('/api/tempfiles');
                const files = await response.json();
                
                let totalSize = 0;
                files.forEach(f => totalSize += f.Size);
                
                let html = '<h2 style="margin-bottom: 20px;">🗑️ Temp Files (' + files.length + ' files, ' + 
                    (totalSize / (1024*1024)).toFixed(2) + ' MB)</h2>';
                html += '<table class="process-table"><thead><tr>' +
                    '<th>Path</th><th>Size (KB)</th><th>Last Modified</th><th>Can Delete</th>' +
                    '</tr></thead><tbody>';
                
                files.slice(0, 100).forEach(f => { // Limit to first 100
                    html += '<tr>' +
                        '<td style="font-size: 0.85em; max-width: 400px; overflow: hidden;">' + escapeHtml(f.Path) + '</td>' +
                        '<td>' + (f.Size / 1024).toFixed(2) + '</td>' +
                        '<td>' + new Date(f.LastModified).toLocaleString() + '</td>' +
                        '<td>' + (f.CanDelete ? '✅ Yes' : '❌ No') + '</td>' +
                        '</tr>';
                });
                
                if (files.length > 100) {
                    html += '<tr><td colspan="4" style="text-align: center; color: #666;">... and ' + 
                        (files.length - 100) + ' more files</td></tr>';
                }
                
                html += '</tbody></table>';
                document.getElementById('cleaner').innerHTML = 
                    '<div style="margin-bottom: 20px; padding: 20px; background: #f8f9fa; border-radius: 10px;">' +
                    '<h3 style="margin-bottom: 15px;">🧹 System Cleaner</h3>' +
                    '<div style="display: grid; grid-template-columns: 1fr 1fr; gap: 15px;">' +
                    '<button class="action-btn" onclick="scanTemp()" style="padding: 15px; background: #667eea;">🔍 Scan Temp Files</button>' +
                    '<button class="action-btn" onclick="cleanTemp()" style="padding: 15px; background: #ff6348;">🗑️ Clean Temp Files (7+ days)</button>' +
                    '<button class="action-btn" onclick="cleanBrowser()" style="padding: 15px; background: #2ed573;">🌐 Clean Browser Cache</button>' +
                    '<button class="action-btn" onclick="loadData()" style="padding: 15px; background: #ffa502;">♻️ Refresh All Data</button>' +
                    '</div></div>' + html;
            } catch (error) {
                document.getElementById('cleaner').innerHTML = 
                    '<div class="loading">Error loading temp files: ' + error.message + '</div>';
            }
        }
        
        async function scanNetwork() {
            showAlert('Scanning network connections...', 'success');
            try {
                const response = await fetch('/api/scan/network', {method: 'POST'});
                const result = await response.json();
                showAlert('Network scan complete: ' + result.connections + ' connections found', 'success');
                loadNetwork();
            } catch (error) {
                showAlert('Error: ' + error.message, 'error');
            }
        }
        
        async function scanSoftware() {
            showAlert('Scanning installed software...', 'success');
            try {
                const response = await fetch('/api/scan/software', {method: 'POST'});
                const result = await response.json();
                showAlert('Software scan complete: ' + result.software + ' applications found', 'success');
                loadSoftware();
            } catch (error) {
                showAlert('Error: ' + error.message, 'error');
            }
        }
        
        async function scanTemp() {
            showAlert('Scanning temp files...', 'success');
            try {
                const response = await fetch('/api/scan/temp', {method: 'POST'});
                const result = await response.json();
                showAlert('Temp scan complete: ' + result.files + ' files (' + result.total_mb.toFixed(2) + ' MB)', 'success');
                loadTempFiles();
            } catch (error) {
                showAlert('Error: ' + error.message, 'error');
            }
        }
        
        async function cleanTemp() {
            if (!confirm('Clean all temp files older than 7 days? This will free up disk space.')) return;
            
            showAlert('Cleaning temp files...', 'success');
            try {
                const response = await fetch('/api/clean/temp', {
                    method: 'POST',
                    headers: {'Content-Type': 'application/json'},
                    body: JSON.stringify({days: 7})
                });
                const result = await response.json();
                
                if (response.ok) {
                    showAlert('Cleaned ' + result.files_deleted + ' files, freed ' + 
                        result.mb_freed.toFixed(2) + ' MB', 'success');
                    loadTempFiles();
                } else {
                    showAlert('Error: ' + result.error, 'error');
                }
            } catch (error) {
                showAlert('Error: ' + error.message, 'error');
            }
        }
        
        async function cleanBrowser() {
            if (!confirm('Clean browser cache? This may log you out of websites.')) return;
            
            showAlert('Cleaning browser cache...', 'success');
            try {
                const response = await fetch('/api/clean/browser', {method: 'POST'});
                const result = await response.json();
                
                if (response.ok) {
                    showAlert('Cleaned browser cache, freed ' + result.mb_freed.toFixed(2) + ' MB', 'success');
                } else {
                    showAlert('Error: ' + result.error, 'error');
                }
            } catch (error) {
                showAlert('Error: ' + error.message, 'error');
            }
        }
        
        async function loadSettings() {
            try {
                const response = await fetch('/api/config/settings');
                const settings = await response.json();
                
                if (response.ok) {
                    document.getElementById('scanInterval').value = settings.scan_interval;
                    document.getElementById('networkInterval').value = settings.network_interval;
                } else {
                    showAlert('Error loading settings: ' + settings.error, 'error');
                }
            } catch (error) {
                showAlert('Error loading settings: ' + error.message, 'error');
            }
        }
        
        async function saveSettings() {
            const scanInterval = parseInt(document.getElementById('scanInterval').value);
            const networkInterval = parseInt(document.getElementById('networkInterval').value);
            
            if (scanInterval < 1 || scanInterval > 300) {
                showAlert('Process scan interval must be between 1-300 seconds', 'error');
                return;
            }
            
            if (networkInterval < 5 || networkInterval > 600) {
                showAlert('Network scan interval must be between 5-600 seconds', 'error');
                return;
            }
            
            try {
                const response = await fetch('/api/config/settings', {
                    method: 'POST',
                    headers: {'Content-Type': 'application/json'},
                    body: JSON.stringify({
                        scan_interval: scanInterval,
                        network_interval: networkInterval
                    })
                });
                const result = await response.json();
                
                if (response.ok) {
                    showAlert('Settings saved successfully! Changes will take effect on next scan cycle.', 'success');
                } else {
                    showAlert('Error: ' + result.error, 'error');
                }
            } catch (error) {
                showAlert('Error: ' + error.message, 'error');
            }
        }
        
        async function shutdownSystem() {
            if (!confirm('Are you sure you want to shutdown the antivirus service? This will stop all monitoring.')) return;
            
            showAlert('Shutting down antivirus service...', 'success');
            try {
                const response = await fetch('/api/system/shutdown', {method: 'POST'});
                const result = await response.json();
                
                if (response.ok) {
                    showAlert('Antivirus service is shutting down. This page will become unavailable.', 'success');
                    setTimeout(() => {
                        document.body.innerHTML = '<div style="text-align:center;padding:50px;"><h1>Antivirus Service Stopped</h1><p>The service has been shut down successfully.</p></div>';
                    }, 2000);
                } else {
                    showAlert('Error: ' + result.error, 'error');
                }
            } catch (error) {
                showAlert('Shutdown initiated. Connection lost: ' + error.message, 'success');
                setTimeout(() => {
                    document.body.innerHTML = '<div style="text-align:center;padding:50px;"><h1>Antivirus Service Stopped</h1><p>The service has been shut down successfully.</p></div>';
                }, 2000);
            }
        }
        
        function loadData() {
            loadThreats();
            loadProcesses();
            loadNetwork();
            loadSoftware();
            loadTempFiles();
            loadDrivers();
        }
        
        function escapeHtml(text) {
            if (!text) return '';
            const div = document.createElement('div');
            div.textContent = text;
            return div.innerHTML;
        }
        
        // Initial load
        loadData();
        
        // Auto-refresh threats and network every 10 seconds
        setInterval(() => {
            if (autoRefresh) {
                loadThreats();
                loadNetwork();
            }
        }, 10000);
        
        // Auto-refresh processes and drivers every 5 seconds
        setInterval(() => {
            if (autoRefresh) {
                loadProcesses();
                loadDrivers();
            }
        }, 5000);
    </script>
</body>
</html>`

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(html))
}

func (ws *WebServer) handleGetProcesses(w http.ResponseWriter, r *http.Request) {
	processes := ws.scanner.GetAllProcesses()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(processes)
}

func (ws *WebServer) handleGetDrivers(w http.ResponseWriter, r *http.Request) {
	drivers := ws.scanner.GetAllDrivers()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(drivers)
}

func (ws *WebServer) handleKillProcess(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	pidStr := vars["pid"]

	pid64, err := strconv.ParseUint(pidStr, 10, 32)
	if err != nil {
		http.Error(w, `{"error": "Invalid PID"}`, http.StatusBadRequest)
		return
	}

	pid := uint32(pid64)

	if err := ws.scanner.KillProcess(pid); err != nil {
		log.Printf("Failed to kill process %d: %v", pid, err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	log.Printf("Process %d killed successfully", pid)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "success"})
}

func (ws *WebServer) handleDeleteFile(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path string `json:"path"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "Invalid request"}`, http.StatusBadRequest)
		return
	}

	if err := ws.scanner.DeleteFile(req.Path); err != nil {
		log.Printf("Failed to delete file %s: %v", req.Path, err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	log.Printf("File deleted successfully: %s", req.Path)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "success"})
}

func (ws *WebServer) handleSetAPIKey(w http.ResponseWriter, r *http.Request) {
	var req struct {
		APIKey string `json:"api_key"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "Invalid request"}`, http.StatusBadRequest)
		return
	}

	ws.analyzer.SetAPIKey(req.APIKey)
	log.Println("VirusTotal API key updated")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "success"})
}

func (ws *WebServer) handleGetStats(w http.ResponseWriter, r *http.Request) {
	processes := ws.scanner.GetAllProcesses()
	drivers := ws.scanner.GetAllDrivers()

	threats := 0
	for _, proc := range processes {
		if proc.IsSuspicious {
			threats++
		}
	}

	stats := map[string]interface{}{
		"total_processes":  len(processes),
		"threats_detected": threats,
		"total_drivers":    len(drivers),
		"status":           "active",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

// New handlers for enhanced features
func (ws *WebServer) handleGetThreats(w http.ResponseWriter, r *http.Request) {
	processes := ws.scanner.GetAllProcesses()

	var threats []*ProcessInfo
	for _, proc := range processes {
		if proc.IsSuspicious || proc.ThreatLevel == "High" || proc.ThreatLevel == "Medium" {
			threats = append(threats, proc)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(threats)
}

func (ws *WebServer) handleGetNetwork(w http.ResponseWriter, r *http.Request) {
	connections := ws.cleaner.GetNetworkConnections()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(connections)
}

func (ws *WebServer) handleGetSoftware(w http.ResponseWriter, r *http.Request) {
	software := ws.cleaner.GetInstalledSoftware()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(software)
}

func (ws *WebServer) handleGetTempFiles(w http.ResponseWriter, r *http.Request) {
	tempFiles := ws.cleaner.GetTempFiles()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tempFiles)
}

func (ws *WebServer) handleCleanTemp(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Days int `json:"days"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Days == 0 {
		req.Days = 7 // Default to 7 days
	}

	count, size, err := ws.cleaner.CleanTempFiles(req.Days)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	log.Printf("Cleaned %d temp files, freed %d bytes", count, size)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":        "success",
		"files_deleted": count,
		"bytes_freed":   size,
		"mb_freed":      float64(size) / (1024 * 1024),
	})
}

func (ws *WebServer) handleCleanBrowser(w http.ResponseWriter, r *http.Request) {
	size, err := ws.cleaner.CleanBrowserCache()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	log.Printf("Cleaned browser cache, freed %d bytes", size)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":      "success",
		"bytes_freed": size,
		"mb_freed":    float64(size) / (1024 * 1024),
	})
}

func (ws *WebServer) handleScanNetwork(w http.ResponseWriter, r *http.Request) {
	connections := ws.cleaner.ScanNetworkConnections(ws.scanner)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":      "success",
		"connections": len(connections),
	})
}

func (ws *WebServer) handleScanSoftware(w http.ResponseWriter, r *http.Request) {
	software := ws.cleaner.ScanInstalledSoftware()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":   "success",
		"software": len(software),
	})
}

func (ws *WebServer) handleScanTemp(w http.ResponseWriter, r *http.Request) {
	tempFiles := ws.cleaner.ScanTempFiles()

	totalSize := int64(0)
	for _, f := range tempFiles {
		totalSize += f.Size
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":      "success",
		"files":       len(tempFiles),
		"total_bytes": totalSize,
		"total_mb":    float64(totalSize) / (1024 * 1024),
	})
}

// Configuration handlers
func (ws *WebServer) handleGetConfig(w http.ResponseWriter, r *http.Request) {
	config := map[string]interface{}{
		"scan_interval_seconds":    ws.config.GetScanInterval().Seconds(),
		"network_interval_seconds": ws.config.GetNetworkInterval().Seconds(),
		"auto_refresh_enabled":     ws.config.GetAutoRefresh(),
		"port":                     ws.config.GetPort(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(config)
}

func (ws *WebServer) handleSetConfig(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ScanInterval    *float64 `json:"scan_interval_seconds"`
		NetworkInterval *float64 `json:"network_interval_seconds"`
		AutoRefresh     *bool    `json:"auto_refresh_enabled"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "Invalid request"}`, http.StatusBadRequest)
		return
	}

	// Update scan interval if provided
	if req.ScanInterval != nil {
		if *req.ScanInterval < 1 || *req.ScanInterval > 300 {
			http.Error(w, `{"error": "Scan interval must be between 1 and 300 seconds"}`, http.StatusBadRequest)
			return
		}
		ws.config.SetScanInterval(time.Duration(*req.ScanInterval * float64(time.Second)))
		log.Printf("Scan interval updated to %.0f seconds", *req.ScanInterval)
	}

	// Update network interval if provided
	if req.NetworkInterval != nil {
		if *req.NetworkInterval < 5 || *req.NetworkInterval > 600 {
			http.Error(w, `{"error": "Network interval must be between 5 and 600 seconds"}`, http.StatusBadRequest)
			return
		}
		ws.config.SetNetworkInterval(time.Duration(*req.NetworkInterval * float64(time.Second)))
		log.Printf("Network interval updated to %.0f seconds", *req.NetworkInterval)
	}

	// Update auto refresh if provided
	if req.AutoRefresh != nil {
		ws.config.SetAutoRefresh(*req.AutoRefresh)
		log.Printf("Auto refresh set to %v", *req.AutoRefresh)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "success",
		"message": "Configuration updated successfully",
	})
}

// System control handlers
func (ws *WebServer) handleShutdown(w http.ResponseWriter, r *http.Request) {
	log.Println("Shutdown requested from web interface")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "success",
		"message": "Antivirus system shutting down...",
	})

	// Trigger shutdown after responding
	go func() {
		time.Sleep(500 * time.Millisecond)
		ws.config.Shutdown()
	}()
}

func (ws *WebServer) handleRestart(w http.ResponseWriter, r *http.Request) {
	log.Println("Restart requested from web interface")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "success",
		"message": "Restart functionality not yet implemented. Please restart manually.",
	})
}
