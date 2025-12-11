package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

type ThreatResult struct {
	IsSuspicious bool
	ThreatLevel  string
	Details      string
}

type ThreatAnalyzer struct {
	apiKey      string
	cache       map[string]*ThreatResult
	cacheMu     sync.RWMutex
	rateLimiter chan struct{}
}

type VirusTotalResponse struct {
	Data struct {
		Attributes struct {
			LastAnalysisStats struct {
				Malicious  int `json:"malicious"`
				Suspicious int `json:"suspicious"`
				Undetected int `json:"undetected"`
				Harmless   int `json:"harmless"`
			} `json:"last_analysis_stats"`
			MeaningfulName string   `json:"meaningful_name"`
			Names          []string `json:"names"`
		} `json:"attributes"`
	} `json:"data"`
}

func NewThreatAnalyzer() *ThreatAnalyzer {
	// Rate limiter: 4 requests per minute for free tier
	limiter := make(chan struct{}, 4)
	go func() {
		for {
			time.Sleep(15 * time.Second)
			select {
			case limiter <- struct{}{}:
			default:
			}
		}
	}()

	return &ThreatAnalyzer{
		apiKey:      "d2d7768571cc7450c72b4ee34e0f36b1d960147ee8536f404d561471c142cb70", // Users can add their VirusTotal API key here
		cache:       make(map[string]*ThreatResult),
		rateLimiter: limiter,
	}
}

func (ta *ThreatAnalyzer) isObfuscatedName(name string) bool {
	// Check for random-looking names (high entropy)
	vowels := 0
	consonants := 0
	digits := 0

	for _, c := range strings.ToLower(name) {
		if c >= 'a' && c <= 'z' {
			if c == 'a' || c == 'e' || c == 'i' || c == 'o' || c == 'u' {
				vowels++
			} else {
				consonants++
			}
		} else if c >= '0' && c <= '9' {
			digits++
		}
	}

	total := vowels + consonants
	if total == 0 {
		return false
	}

	// Suspicious if: very few vowels, many digits, or very long
	vowelRatio := float64(vowels) / float64(total)
	return vowelRatio < 0.2 || digits > 4 || len(name) > 25
}

func (ta *ThreatAnalyzer) CheckOnline(proc *ProcessInfo) *ThreatResult {
	// Check cache first
	ta.cacheMu.RLock()
	if cached, ok := ta.cache[proc.Hash]; ok {
		ta.cacheMu.RUnlock()
		return cached
	}
	ta.cacheMu.RUnlock()

	result := &ThreatResult{
		IsSuspicious: false,
		ThreatLevel:  "Unknown",
		Details:      "Not checked",
	}

	// Heuristic checks
	result = ta.performHeuristicCheck(proc)

	// Online check if hash available and API key configured
	if proc.Hash != "" && ta.apiKey != "" {
		onlineResult := ta.checkVirusTotal(proc.Hash)
		if onlineResult != nil {
			result = onlineResult
		}
	} else if proc.Hash != "" {
		result.Details = "Offline check only (no API key)"
	}

	// Cache result
	ta.cacheMu.Lock()
	ta.cache[proc.Hash] = result
	ta.cacheMu.Unlock()

	return result
}

func (ta *ThreatAnalyzer) performHeuristicCheck(proc *ProcessInfo) *ThreatResult {
	suspiciousIndicators := 0
	details := []string{}

	// Check for suspicious paths - EXPANDED LIST
	suspiciousPaths := []string{
		"\\temp\\",
		"\\tmp\\",
		"\\appdata\\local\\temp\\",
		"\\appdata\\roaming\\",
		"\\users\\public\\",
		"\\programdata\\",
		"\\windows\\temp\\",
		"\\downloads\\",
		"\\desktop\\",
		"\\$recycle.bin\\",
	}

	lowerPath := strings.ToLower(proc.Path)
	for _, suspicious := range suspiciousPaths {
		if strings.Contains(lowerPath, suspicious) {
			suspiciousIndicators += 2 // Increased weight
			details = append(details, fmt.Sprintf("⚠️ Running from suspicious location: %s", suspicious))
			break
		}
	}

	// Check for suspicious names - EXPANDED LIST
	suspiciousNames := []string{
		"svchost", "csrss", "lsass", "winlogon", "services",
		"smss", "spoolsv", "explorer", "taskhost", "dwm",
	}

	lowerName := strings.ToLower(proc.Name)
	for _, suspicious := range suspiciousNames {
		if strings.Contains(lowerName, suspicious) && !strings.Contains(lowerPath, "\\system32\\") && !strings.Contains(lowerPath, "\\syswow64\\") {
			suspiciousIndicators += 3 // High weight for impersonation
			details = append(details, fmt.Sprintf("🚨 System process name outside System32: %s", proc.Name))
			break
		}
	}

	// Check for suspicious executable names
	maliciousKeywords := []string{
		"crack", "keygen", "patch", "loader", "inject",
		"backdoor", "trojan", "virus", "malware", "hack",
		"payload", "exploit", "ransomware", "miner", "cryptor",
	}

	for _, keyword := range maliciousKeywords {
		if strings.Contains(lowerPath, keyword) || strings.Contains(lowerName, keyword) {
			suspiciousIndicators += 5 // Very high weight
			details = append(details, fmt.Sprintf("🔴 MALICIOUS keyword detected: %s", keyword))
			break
		}
	}

	// Check for no path (kernel mode or hidden)
	if proc.Path == "" && !proc.IsKernelMode {
		suspiciousIndicators++
		details = append(details, "⚠️ Process path not accessible (hidden or protected)")
	}

	// Check for obfuscated names (random characters)
	if len(proc.Name) > 8 && ta.isObfuscatedName(proc.Name) {
		suspiciousIndicators += 2
		details = append(details, "⚠️ Obfuscated or random process name detected")
	}

	// Determine threat level - MORE AGGRESSIVE
	threatLevel := "Safe"
	isSuspicious := false

	if suspiciousIndicators >= 5 {
		threatLevel = "High"
		isSuspicious = true
	} else if suspiciousIndicators >= 2 {
		threatLevel = "Medium"
		isSuspicious = true
	} else if suspiciousIndicators == 1 {
		threatLevel = "Low"
		isSuspicious = true
	}

	detailStr := "Clean - No threats detected"
	if len(details) > 0 {
		detailStr = strings.Join(details, " | ")
	}

	return &ThreatResult{
		IsSuspicious: isSuspicious,
		ThreatLevel:  threatLevel,
		Details:      detailStr,
	}
}

func (ta *ThreatAnalyzer) checkVirusTotal(hash string) *ThreatResult {
	// Skip rate limiting check - be aggressive
	select {
	case <-ta.rateLimiter:
	case <-time.After(500 * time.Millisecond):
		// Continue anyway
	}

	url := fmt.Sprintf("https://www.virustotal.com/api/v3/files/%s", hash)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Printf("❌ Failed to create VirusTotal request: %v", err)
		return nil
	}

	req.Header.Set("x-apikey", ta.apiKey)
	req.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("❌ Failed to query VirusTotal: %v", err)
		return &ThreatResult{
			IsSuspicious: false,
			ThreatLevel:  "Unknown",
			Details:      "VirusTotal check failed: " + err.Error(),
		}
	}
	defer resp.Body.Close()

	if resp.StatusCode == 404 {
		return &ThreatResult{
			IsSuspicious: false,
			ThreatLevel:  "Unknown",
			Details:      "File not found in VirusTotal database",
		}
	}

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		log.Printf("VirusTotal API error: %d - %s", resp.StatusCode, string(body))
		return nil
	}

	var vtResp VirusTotalResponse
	if err := json.NewDecoder(resp.Body).Decode(&vtResp); err != nil {
		log.Printf("Failed to decode VirusTotal response: %v", err)
		return nil
	}

	stats := vtResp.Data.Attributes.LastAnalysisStats
	total := stats.Malicious + stats.Suspicious + stats.Undetected + stats.Harmless

	if total == 0 {
		return &ThreatResult{
			IsSuspicious: false,
			ThreatLevel:  "Unknown",
			Details:      "No analysis data available",
		}
	}

	maliciousRatio := float64(stats.Malicious) / float64(total)
	suspiciousRatio := float64(stats.Suspicious) / float64(total)

	result := &ThreatResult{}

	// MORE AGGRESSIVE DETECTION
	if maliciousRatio >= 0.05 || stats.Malicious >= 3 {
		result.IsSuspicious = true
		result.ThreatLevel = "High"
		result.Details = fmt.Sprintf("🔴 VirusTotal: %d/%d AVs DETECTED MALWARE! (%.1f%% detection rate)",
			stats.Malicious, total, maliciousRatio*100)
	} else if suspiciousRatio >= 0.05 || stats.Suspicious >= 2 || (stats.Malicious+stats.Suspicious) >= 2 {
		result.IsSuspicious = true
		result.ThreatLevel = "Medium"
		result.Details = fmt.Sprintf("⚠️ VirusTotal: %d suspicious, %d malicious detections out of %d AVs",
			stats.Suspicious, stats.Malicious, total)
	} else if stats.Malicious > 0 || stats.Suspicious > 0 {
		result.IsSuspicious = true
		result.ThreatLevel = "Low"
		result.Details = fmt.Sprintf("⚠️ VirusTotal: %d/%d vendors flagged this file",
			stats.Malicious+stats.Suspicious, total)
	} else {
		result.IsSuspicious = false
		result.ThreatLevel = "Safe"
		result.Details = fmt.Sprintf("✅ VirusTotal: Clean - %d/%d AVs confirm safe", stats.Harmless, total)
	}

	log.Printf("✓ VirusTotal check complete - %s: %s", hash[:16], result.Details)
	return result
}

func (ta *ThreatAnalyzer) SetAPIKey(apiKey string) {
	ta.apiKey = apiKey
}
