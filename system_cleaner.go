package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// Network monitoring structures
type NetworkConnection struct {
	PID          uint32
	ProcessName  string
	Protocol     string
	LocalAddr    string
	RemoteAddr   string
	State        string
	IsSuspicious bool
}

type InstalledSoftware struct {
	Name         string
	Version      string
	Publisher    string
	InstallDate  string
	Location     string
	IsSuspicious bool
}

type TempFileInfo struct {
	Path         string
	Size         int64
	LastModified time.Time
	CanDelete    bool
}

type SystemCleaner struct {
	mu           sync.RWMutex
	networkConns []*NetworkConnection
	software     []*InstalledSoftware
	tempFiles    []*TempFileInfo
	lastNetScan  time.Time
	lastSoftScan time.Time
	lastTempScan time.Time
}

var (
	iphlpapi         = syscall.NewLazyDLL("iphlpapi.dll")
	procGetTcpTable2 = iphlpapi.NewProc("GetTcpTable2")
	procGetUdpTable  = iphlpapi.NewProc("GetExtendedUdpTable")
)

const (
	TCP_TABLE_OWNER_PID_ALL = 5
	UDP_TABLE_OWNER_PID     = 1
)

func NewSystemCleaner() *SystemCleaner {
	return &SystemCleaner{
		networkConns: make([]*NetworkConnection, 0),
		software:     make([]*InstalledSoftware, 0),
		tempFiles:    make([]*TempFileInfo, 0),
	}
}

// Scan for processes with network connections
func (sc *SystemCleaner) ScanNetworkConnections(scanner *ProcessScanner) []*NetworkConnection {
	sc.mu.Lock()
	defer sc.mu.Unlock()

	sc.networkConns = sc.getTCPConnections(scanner)
	sc.lastNetScan = time.Now()

	log.Printf("Network scan complete: %d active connections", len(sc.networkConns))
	return sc.networkConns
}

func (sc *SystemCleaner) getTCPConnections(scanner *ProcessScanner) []*NetworkConnection {
	var connections []*NetworkConnection
	var size uint32 = 0

	// First call to get size
	procGetTcpTable2.Call(
		0,
		uintptr(unsafe.Pointer(&size)),
		0,
		syscall.AF_INET,
		TCP_TABLE_OWNER_PID_ALL,
		0,
	)

	if size == 0 {
		return connections
	}

	buffer := make([]byte, size)
	ret, _, _ := procGetTcpTable2.Call(
		uintptr(unsafe.Pointer(&buffer[0])),
		uintptr(unsafe.Pointer(&size)),
		0,
		syscall.AF_INET,
		TCP_TABLE_OWNER_PID_ALL,
		0,
	)

	if ret != 0 {
		return connections
	}

	// Parse TCP table
	numEntries := *(*uint32)(unsafe.Pointer(&buffer[0]))
	offset := 4

	processes := scanner.GetAllProcesses()
	pidToProc := make(map[uint32]*ProcessInfo)
	for _, proc := range processes {
		pidToProc[proc.PID] = proc
	}

	for i := uint32(0); i < numEntries && i < 1000; i++ {
		entry := buffer[offset : offset+24]

		state := *(*uint32)(unsafe.Pointer(&entry[0]))
		localAddr := *(*uint32)(unsafe.Pointer(&entry[4]))
		localPort := *(*uint32)(unsafe.Pointer(&entry[8]))
		remoteAddr := *(*uint32)(unsafe.Pointer(&entry[12]))
		remotePort := *(*uint32)(unsafe.Pointer(&entry[16]))
		pid := *(*uint32)(unsafe.Pointer(&entry[20]))

		// Convert to readable format
		localIP := fmt.Sprintf("%d.%d.%d.%d",
			localAddr&0xFF, (localAddr>>8)&0xFF, (localAddr>>16)&0xFF, (localAddr>>24)&0xFF)
		remoteIP := fmt.Sprintf("%d.%d.%d.%d",
			remoteAddr&0xFF, (remoteAddr>>8)&0xFF, (remoteAddr>>16)&0xFF, (remoteAddr>>24)&0xFF)

		// Swap port bytes
		localPort = ((localPort & 0xFF) << 8) | ((localPort >> 8) & 0xFF)
		remotePort = ((remotePort & 0xFF) << 8) | ((remotePort >> 8) & 0xFF)

		procName := "Unknown"
		isSuspicious := false
		if proc, ok := pidToProc[pid]; ok {
			procName = proc.Name
			isSuspicious = proc.IsSuspicious
		}

		// Check for suspicious connections
		if remoteIP != "0.0.0.0" && !strings.HasPrefix(remoteIP, "127.") && !strings.HasPrefix(remoteIP, "192.168.") {
			// External connection - could be suspicious
			isSuspicious = isSuspicious || sc.isSuspiciousConnection(procName, remoteIP)
		}

		conn := &NetworkConnection{
			PID:          pid,
			ProcessName:  procName,
			Protocol:     "TCP",
			LocalAddr:    fmt.Sprintf("%s:%d", localIP, localPort),
			RemoteAddr:   fmt.Sprintf("%s:%d", remoteIP, remotePort),
			State:        getTCPState(state),
			IsSuspicious: isSuspicious,
		}
		connections = append(connections, conn)
		offset += 24
	}

	return connections
}

func (sc *SystemCleaner) isSuspiciousConnection(processName, remoteIP string) bool {
	// Check for suspicious process names
	suspiciousNames := []string{"cmd.exe", "powershell.exe", "wscript.exe", "cscript.exe"}
	lowerName := strings.ToLower(processName)
	for _, suspicious := range suspiciousNames {
		if strings.Contains(lowerName, suspicious) {
			return true
		}
	}
	return false
}

func getTCPState(state uint32) string {
	states := map[uint32]string{
		1:  "CLOSED",
		2:  "LISTEN",
		3:  "SYN_SENT",
		4:  "SYN_RCVD",
		5:  "ESTABLISHED",
		6:  "FIN_WAIT1",
		7:  "FIN_WAIT2",
		8:  "CLOSE_WAIT",
		9:  "CLOSING",
		10: "LAST_ACK",
		11: "TIME_WAIT",
		12: "DELETE_TCB",
	}
	if s, ok := states[state]; ok {
		return s
	}
	return "UNKNOWN"
}

// Scan installed software
func (sc *SystemCleaner) ScanInstalledSoftware() []*InstalledSoftware {
	sc.mu.Lock()
	defer sc.mu.Unlock()

	sc.software = sc.getInstalledSoftware()
	sc.lastSoftScan = time.Now()

	log.Printf("Software scan complete: %d applications found", len(sc.software))
	return sc.software
}

func (sc *SystemCleaner) getInstalledSoftware() []*InstalledSoftware {
	var software []*InstalledSoftware

	// Scan Program Files directories
	programDirs := []string{
		"C:\\Program Files",
		"C:\\Program Files (x86)",
	}

	for _, dir := range programDirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}

		for _, entry := range entries {
			if entry.IsDir() {
				fullPath := filepath.Join(dir, entry.Name())
				info, err := entry.Info()
				if err != nil {
					continue
				}

				// Check for suspicious software
				isSuspicious := sc.isSuspiciousSoftware(entry.Name(), fullPath)

				sw := &InstalledSoftware{
					Name:         entry.Name(),
					Location:     fullPath,
					InstallDate:  info.ModTime().Format("2006-01-02"),
					IsSuspicious: isSuspicious,
				}
				software = append(software, sw)
			}
		}
	}

	return software
}

func (sc *SystemCleaner) isSuspiciousSoftware(name, path string) bool {
	lowerName := strings.ToLower(name)

	// Check for suspicious keywords
	suspicious := []string{"crack", "keygen", "patch", "hack", "cheat", "bot", "miner"}
	for _, keyword := range suspicious {
		if strings.Contains(lowerName, keyword) {
			return true
		}
	}

	return false
}

// Scan and clean temp files
func (sc *SystemCleaner) ScanTempFiles() []*TempFileInfo {
	sc.mu.Lock()
	defer sc.mu.Unlock()

	sc.tempFiles = sc.getTempFiles()
	sc.lastTempScan = time.Now()

	totalSize := int64(0)
	for _, f := range sc.tempFiles {
		totalSize += f.Size
	}
	log.Printf("Temp scan complete: %d files, %.2f MB", len(sc.tempFiles), float64(totalSize)/(1024*1024))
	return sc.tempFiles
}

func (sc *SystemCleaner) getTempFiles() []*TempFileInfo {
	var tempFiles []*TempFileInfo

	// Temp directories to scan
	tempDirs := []string{
		os.Getenv("TEMP"),
		os.Getenv("TMP"),
		"C:\\Windows\\Temp",
		filepath.Join(os.Getenv("LOCALAPPDATA"), "Temp"),
	}

	for _, dir := range tempDirs {
		if dir == "" {
			continue
		}

		err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return nil // Skip errors
			}

			if !info.IsDir() {
				// Check if file is old (more than 7 days)
				age := time.Since(info.ModTime())
				canDelete := age > 7*24*time.Hour

				tempFile := &TempFileInfo{
					Path:         path,
					Size:         info.Size(),
					LastModified: info.ModTime(),
					CanDelete:    canDelete,
				}
				tempFiles = append(tempFiles, tempFile)
			}

			return nil
		})

		if err != nil {
			log.Printf("Error scanning temp dir %s: %v", dir, err)
		}
	}

	return tempFiles
}

func (sc *SystemCleaner) CleanTempFiles(olderThanDays int) (int, int64, error) {
	sc.mu.RLock()
	files := make([]*TempFileInfo, len(sc.tempFiles))
	copy(files, sc.tempFiles)
	sc.mu.RUnlock()

	deletedCount := 0
	deletedSize := int64(0)
	cutoffTime := time.Now().Add(-time.Duration(olderThanDays) * 24 * time.Hour)

	for _, tempFile := range files {
		if tempFile.LastModified.Before(cutoffTime) {
			// Aggressive deletion
			if sc.forceDeleteFile(tempFile.Path) {
				deletedCount++
				deletedSize += tempFile.Size
			}
		}
	}

	log.Printf("Cleaned %d temp files, freed %.2f MB", deletedCount, float64(deletedSize)/(1024*1024))
	return deletedCount, deletedSize, nil
}

func (sc *SystemCleaner) CleanSpecificTemp(path string) error {
	if sc.forceDeleteFile(path) {
		return nil
	}
	return fmt.Errorf("failed to delete file")
}

// Get cached data
func (sc *SystemCleaner) GetNetworkConnections() []*NetworkConnection {
	sc.mu.RLock()
	defer sc.mu.RUnlock()
	return sc.networkConns
}

func (sc *SystemCleaner) GetInstalledSoftware() []*InstalledSoftware {
	sc.mu.RLock()
	defer sc.mu.RUnlock()
	return sc.software
}

func (sc *SystemCleaner) GetTempFiles() []*TempFileInfo {
	sc.mu.RLock()
	defer sc.mu.RUnlock()
	return sc.tempFiles
}

// Clean browser cache
func (sc *SystemCleaner) CleanBrowserCache() (int64, error) {
	var totalCleaned int64

	browserDirs := []string{
		filepath.Join(os.Getenv("LOCALAPPDATA"), "Google", "Chrome", "User Data", "Default", "Cache"),
		filepath.Join(os.Getenv("LOCALAPPDATA"), "Google", "Chrome", "User Data", "Default", "Code Cache"),
		filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "Edge", "User Data", "Default", "Cache"),
		filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "Edge", "User Data", "Default", "Code Cache"),
		filepath.Join(os.Getenv("APPDATA"), "Mozilla", "Firefox", "Profiles"),
		filepath.Join(os.Getenv("LOCALAPPDATA"), "Temp"),
		filepath.Join(os.Getenv("TEMP")),
	}

	for _, dir := range browserDirs {
		size := sc.forceCleanDirectory(dir, false)
		totalCleaned += size
	}

	log.Printf("Cleaned browser cache and temp: %.2f MB", float64(totalCleaned)/(1024*1024))
	return totalCleaned, nil
}

func (sc *SystemCleaner) forceCleanDirectory(dir string, removeDir bool) int64 {
	var totalSize int64

	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}

	for _, entry := range entries {
		path := filepath.Join(dir, entry.Name())
		info, err := entry.Info()
		if err != nil {
			continue
		}

		if entry.IsDir() {
			size := sc.forceCleanDirectory(path, true)
			totalSize += size
		} else {
			if sc.forceDeleteFile(path) {
				totalSize += info.Size()
			}
		}
	}

	if removeDir {
		sc.forceDeleteFile(dir)
	}

	return totalSize
}

func (sc *SystemCleaner) forceDeleteFile(path string) bool {
	// Remove file attributes (read-only, hidden, system)
	pathPtr, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return false
	}

	kernel32dll := syscall.NewLazyDLL("kernel32.dll")
	setFileAttributes := kernel32dll.NewProc("SetFileAttributesW")
	setFileAttributes.Call(uintptr(unsafe.Pointer(pathPtr)), 0x80) // FILE_ATTRIBUTE_NORMAL

	// Try standard deletion
	err = os.Remove(path)
	if err == nil {
		return true
	}

	// Try Windows API deletion
	deleteFile := kernel32dll.NewProc("DeleteFileW")
	ret, _, _ := deleteFile.Call(uintptr(unsafe.Pointer(pathPtr)))
	if ret != 0 {
		return true
	}

	// Schedule for reboot deletion
	moveFileEx := kernel32dll.NewProc("MoveFileExW")
	ret, _, _ = moveFileEx.Call(
		uintptr(unsafe.Pointer(pathPtr)),
		0,
		0x00000004, // MOVEFILE_DELAY_UNTIL_REBOOT
	)

	return ret != 0
}

// Uninstall software by registry entry
func (sc *SystemCleaner) UninstallSoftware(name string) error {
	sc.mu.RLock()
	var uninstallCmd string
	for _, sw := range sc.software {
		if sw.Name == name {
			// Found it, extract uninstall command from registry
			log.Printf("Attempting to uninstall: %s", name)
			uninstallCmd = sc.getUninstallCommand(name)
			break
		}
	}
	sc.mu.RUnlock()

	if uninstallCmd == "" {
		return fmt.Errorf("uninstall command not found for %s", name)
	}

	// Execute uninstall command with /S for silent
	if strings.Contains(uninstallCmd, "msiexec") {
		// MSI installer
		uninstallCmd = strings.Replace(uninstallCmd, "/I", "/X", 1)
		uninstallCmd += " /quiet /norestart"
	} else {
		// Regular uninstaller
		uninstallCmd += " /S /VERYSILENT /SUPPRESSMSGBOXES /NORESTART"
	}

	log.Printf("Executing: %s", uninstallCmd)
	// TODO: Execute command
	return nil
}

func (sc *SystemCleaner) getUninstallCommand(name string) string {
	// This would query registry for UninstallString
	// Simplified for now
	return ""
}
