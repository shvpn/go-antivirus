package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"os"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

var (
	kernel32                    = syscall.NewLazyDLL("kernel32.dll")
	psapi                       = syscall.NewLazyDLL("psapi.dll")
	procEnumProcesses           = psapi.NewProc("EnumProcesses")
	procOpenProcess             = kernel32.NewProc("OpenProcess")
	procCloseHandle             = kernel32.NewProc("CloseHandle")
	procQueryFullProcessName    = kernel32.NewProc("QueryFullProcessImageNameW")
	procEnumDeviceDrivers       = psapi.NewProc("EnumDeviceDrivers")
	procGetDeviceDriverBaseName = psapi.NewProc("GetDeviceDriverBaseNameW")
)

const (
	PROCESS_QUERY_INFORMATION   = 0x0400
	PROCESS_VM_READ             = 0x0010
	PROCESS_TERMINATE           = 0x0001
	PROCESS_SUSPEND_RESUME      = 0x0800
	PROCESS_ALL_ACCESS          = 0x1F0FFF
	MAX_PATH                    = 260
	MOVEFILE_DELAY_UNTIL_REBOOT = 0x00000004
	MOVEFILE_REPLACE_EXISTING   = 0x00000001
)

type ProcessInfo struct {
	PID          uint32
	Name         string
	Path         string
	Hash         string
	IsSuspicious bool
	ThreatLevel  string
	LastChecked  time.Time
	OnlineResult string
	IsKernelMode bool
}

type DriverInfo struct {
	Name         string
	BaseAddress  uintptr
	IsSuspicious bool
	LastChecked  time.Time
}

type ProcessScanner struct {
	mu           sync.RWMutex
	processes    map[uint32]*ProcessInfo
	drivers      map[string]*DriverInfo
	scanInterval time.Duration
}

func NewProcessScanner() *ProcessScanner {
	return &ProcessScanner{
		processes:    make(map[uint32]*ProcessInfo),
		drivers:      make(map[string]*DriverInfo),
		scanInterval: 5 * time.Second,
	}
}

func (ps *ProcessScanner) StartContinuousMonitoring(analyzer *ThreatAnalyzer) {
	ticker := time.NewTicker(ps.scanInterval)
	defer ticker.Stop()

	for {
		ps.ScanAllProcesses(analyzer)
		ps.ScanKernelDrivers(analyzer)
		<-ticker.C
	}
}

func (ps *ProcessScanner) ScanAllProcesses(analyzer *ThreatAnalyzer) {
	pids := ps.enumProcesses()

	ps.mu.Lock()
	currentPIDs := make(map[uint32]bool)
	ps.mu.Unlock()

	for _, pid := range pids {
		currentPIDs[pid] = true

		ps.mu.RLock()
		existing, exists := ps.processes[pid]
		ps.mu.RUnlock()

		if exists && time.Since(existing.LastChecked) < 30*time.Second {
			continue
		}

		info := ps.getProcessInfo(pid)
		if info != nil {
			// Calculate hash
			if info.Path != "" {
				hash, err := calculateFileHash(info.Path)
				if err == nil {
					info.Hash = hash
				}
			}

			// Check online reputation
			go func(p *ProcessInfo) {
				result := analyzer.CheckOnline(p)
				ps.mu.Lock()
				if existing, ok := ps.processes[p.PID]; ok {
					existing.IsSuspicious = result.IsSuspicious
					existing.ThreatLevel = result.ThreatLevel
					existing.OnlineResult = result.Details
					existing.LastChecked = time.Now()
				}
				ps.mu.Unlock()
			}(info)

			ps.mu.Lock()
			ps.processes[pid] = info
			ps.mu.Unlock()

			log.Printf("Scanned PID %d: %s (%s)", pid, info.Name, info.Path)
		}
	}

	// Remove dead processes
	ps.mu.Lock()
	for pid := range ps.processes {
		if !currentPIDs[pid] {
			delete(ps.processes, pid)
		}
	}
	ps.mu.Unlock()
}

func (ps *ProcessScanner) ScanKernelDrivers(analyzer *ThreatAnalyzer) {
	drivers := ps.enumDrivers()

	ps.mu.Lock()
	for _, driver := range drivers {
		if _, exists := ps.drivers[driver.Name]; !exists {
			ps.drivers[driver.Name] = driver
			log.Printf("Detected kernel driver: %s", driver.Name)
		}
	}
	ps.mu.Unlock()
}

func (ps *ProcessScanner) enumProcesses() []uint32 {
	var pids [2048]uint32
	var bytesReturned uint32

	ret, _, _ := procEnumProcesses.Call(
		uintptr(unsafe.Pointer(&pids[0])),
		uintptr(len(pids)*4),
		uintptr(unsafe.Pointer(&bytesReturned)),
	)

	if ret == 0 {
		return nil
	}

	count := bytesReturned / 4
	return pids[:count]
}

func (ps *ProcessScanner) getProcessInfo(pid uint32) *ProcessInfo {
	handle, _, _ := procOpenProcess.Call(
		uintptr(PROCESS_QUERY_INFORMATION|PROCESS_VM_READ),
		0,
		uintptr(pid),
	)

	if handle == 0 {
		return &ProcessInfo{
			PID:          pid,
			Name:         fmt.Sprintf("Process_%d", pid),
			IsKernelMode: true,
		}
	}
	defer procCloseHandle.Call(handle)

	var pathBuf [MAX_PATH]uint16
	pathSize := uint32(MAX_PATH)

	ret, _, _ := procQueryFullProcessName.Call(
		handle,
		0,
		uintptr(unsafe.Pointer(&pathBuf[0])),
		uintptr(unsafe.Pointer(&pathSize)),
	)

	path := ""
	if ret != 0 {
		path = syscall.UTF16ToString(pathBuf[:])
	}

	name := path
	if path != "" {
		for i := len(path) - 1; i >= 0; i-- {
			if path[i] == '\\' {
				name = path[i+1:]
				break
			}
		}
	}

	return &ProcessInfo{
		PID:         pid,
		Name:        name,
		Path:        path,
		LastChecked: time.Now(),
	}
}

func (ps *ProcessScanner) enumDrivers() []*DriverInfo {
	var drivers [1024]uintptr
	var bytesReturned uint32

	sizeofPtr := int(unsafe.Sizeof(uintptr(0)))
	ret, _, _ := procEnumDeviceDrivers.Call(
		uintptr(unsafe.Pointer(&drivers[0])),
		uintptr(len(drivers)*sizeofPtr),
		uintptr(unsafe.Pointer(&bytesReturned)),
	)

	if ret == 0 {
		return nil
	}

	count := int(bytesReturned) / int(unsafe.Sizeof(uintptr(0)))
	var result []*DriverInfo

	for i := 0; i < count; i++ {
		var nameBuf [MAX_PATH]uint16
		ret, _, _ := procGetDeviceDriverBaseName.Call(
			drivers[i],
			uintptr(unsafe.Pointer(&nameBuf[0])),
			uintptr(len(nameBuf)),
		)

		if ret != 0 {
			name := syscall.UTF16ToString(nameBuf[:])
			result = append(result, &DriverInfo{
				Name:        name,
				BaseAddress: drivers[i],
				LastChecked: time.Now(),
			})
		}
	}

	return result
}

func (ps *ProcessScanner) GetAllProcesses() []*ProcessInfo {
	ps.mu.RLock()
	defer ps.mu.RUnlock()

	result := make([]*ProcessInfo, 0, len(ps.processes))
	for _, proc := range ps.processes {
		result = append(result, proc)
	}
	return result
}

func (ps *ProcessScanner) GetAllDrivers() []*DriverInfo {
	ps.mu.RLock()
	defer ps.mu.RUnlock()

	result := make([]*DriverInfo, 0, len(ps.drivers))
	for _, driver := range ps.drivers {
		result = append(result, driver)
	}
	return result
}

func (ps *ProcessScanner) KillProcess(pid uint32) error {
	// Try with full access first for aggressive termination
	handle, _, _ := procOpenProcess.Call(
		uintptr(PROCESS_ALL_ACCESS),
		0,
		uintptr(pid),
	)

	if handle == 0 {
		// Try with terminate only if full access fails
		handle, _, err := procOpenProcess.Call(
			uintptr(PROCESS_TERMINATE|PROCESS_SUSPEND_RESUME),
			0,
			uintptr(pid),
		)
		if handle == 0 {
			return fmt.Errorf("failed to open process: %v", err)
		}
	}
	defer procCloseHandle.Call(handle)

	// First, suspend all threads to prevent process from moving/hiding
	suspendProcess := kernel32.NewProc("NtSuspendProcess")
	suspendProcess.Call(handle)

	// Give it a moment
	time.Sleep(100 * time.Millisecond)

	// Now terminate with extreme prejudice
	terminateProcess := kernel32.NewProc("TerminateProcess")
	ret, _, err := terminateProcess.Call(handle, 1)

	if ret == 0 {
		// Try debug privilege escalation and retry
		ps.enableDebugPrivilege()
		ret, _, err = terminateProcess.Call(handle, 1)
		if ret == 0 {
			return fmt.Errorf("failed to terminate process even with privilege escalation: %v", err)
		}
	}

	ps.mu.Lock()
	delete(ps.processes, pid)
	ps.mu.Unlock()

	log.Printf("Successfully killed process PID %d", pid)
	return nil
}

func (ps *ProcessScanner) DeleteFile(path string) error {
	// First, remove read-only and system attributes
	ps.removeFileAttributes(path)

	// Try direct deletion
	err := os.Remove(path)
	if err == nil {
		log.Printf("Successfully deleted file: %s", path)
		return nil
	}

	// Try forced deletion with Windows API
	deleteFileW := kernel32.NewProc("DeleteFileW")
	pathPtr, _ := syscall.UTF16PtrFromString(path)
	ret, _, _ := deleteFileW.Call(uintptr(unsafe.Pointer(pathPtr)))
	if ret != 0 {
		log.Printf("Force deleted file: %s", path)
		return nil
	}

	// If still locked, kill all processes holding it
	ps.killProcessesUsingFile(path)
	time.Sleep(500 * time.Millisecond)

	// Try again
	err = os.Remove(path)
	if err == nil {
		log.Printf("Deleted file after killing holders: %s", path)
		return nil
	}

	// Last resort: schedule deletion on reboot
	moveFileEx := kernel32.NewProc("MoveFileExW")
	ret, _, _ = moveFileEx.Call(
		uintptr(unsafe.Pointer(pathPtr)),
		0,
		MOVEFILE_DELAY_UNTIL_REBOOT,
	)

	if ret == 0 {
		return fmt.Errorf("failed all deletion methods: %v", err)
	}

	log.Printf("Scheduled file deletion on reboot: %s", path)
	return nil
}

func calculateFileHash(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}

	return hex.EncodeToString(hash.Sum(nil)), nil
}

func (ps *ProcessScanner) enableDebugPrivilege() error {
	advapi32 := syscall.NewLazyDLL("advapi32.dll")
	procOpenProcessToken := advapi32.NewProc("OpenProcessToken")
	procLookupPrivilegeValue := advapi32.NewProc("LookupPrivilegeValueW")
	procAdjustTokenPrivileges := advapi32.NewProc("AdjustTokenPrivileges")

	var token syscall.Handle
	currentProcess, _ := syscall.GetCurrentProcess()
	procOpenProcessToken.Call(
		uintptr(currentProcess),
		0x0020|0x0008, // TOKEN_ADJUST_PRIVILEGES | TOKEN_QUERY
		uintptr(unsafe.Pointer(&token)),
	)

	type LUID struct {
		LowPart  uint32
		HighPart int32
	}

	type TOKEN_PRIVILEGES struct {
		PrivilegeCount uint32
		Luid           LUID
		Attributes     uint32
	}

	var luid LUID
	privName, _ := syscall.UTF16PtrFromString("SeDebugPrivilege")
	procLookupPrivilegeValue.Call(0, uintptr(unsafe.Pointer(privName)), uintptr(unsafe.Pointer(&luid)))

	tp := TOKEN_PRIVILEGES{
		PrivilegeCount: 1,
		Luid:           luid,
		Attributes:     0x00000002, // SE_PRIVILEGE_ENABLED
	}

	procAdjustTokenPrivileges.Call(
		uintptr(token),
		0,
		uintptr(unsafe.Pointer(&tp)),
		uintptr(unsafe.Sizeof(tp)),
		0,
		0,
	)

	return nil
}

func (ps *ProcessScanner) removeFileAttributes(path string) {
	pathPtr, _ := syscall.UTF16PtrFromString(path)
	setFileAttributes := kernel32.NewProc("SetFileAttributesW")
	// FILE_ATTRIBUTE_NORMAL = 0x80
	setFileAttributes.Call(uintptr(unsafe.Pointer(pathPtr)), 0x80)
}

func (ps *ProcessScanner) killProcessesUsingFile(path string) {
	// Use Windows Restart Manager API to find and kill processes using the file
	rstrtmgr := syscall.NewLazyDLL("rstrtmgr.dll")
	procRmStartSession := rstrtmgr.NewProc("RmStartSession")
	procRmRegisterResources := rstrtmgr.NewProc("RmRegisterResources")
	procRmGetList := rstrtmgr.NewProc("RmGetList")
	procRmEndSession := rstrtmgr.NewProc("RmEndSession")

	var session uint32
	var sessionKey [64]uint16 // CCH_RM_SESSION_KEY = 32, +1 for null terminator

	ret, _, _ := procRmStartSession.Call(
		uintptr(unsafe.Pointer(&session)),
		0,
		uintptr(unsafe.Pointer(&sessionKey[0])),
	)

	if ret != 0 {
		return
	}
	defer procRmEndSession.Call(uintptr(session))

	pathPtr, _ := syscall.UTF16PtrFromString(path)
	fileArray := [1]uintptr{uintptr(unsafe.Pointer(pathPtr))}

	procRmRegisterResources.Call(
		uintptr(session),
		1,
		uintptr(unsafe.Pointer(&fileArray[0])),
		0,
		0,
		0,
		0,
	)

	// Get list of processes
	type RM_PROCESS_INFO struct {
		Process             uint32
		ProcessID           uint32
		strAppName          [256]uint16
		strServiceShortName [64]uint16
		ApplicationType     uint32
		AppStatus           uint32
		TSSessionId         uint32
		bRestartable        int32
	}

	var procInfo [10]RM_PROCESS_INFO
	var procInfoNeeded uint32 = 10
	var procInfoCount uint32
	var rebootReasons uint32

	ret, _, _ = procRmGetList.Call(
		uintptr(session),
		uintptr(unsafe.Pointer(&procInfoNeeded)),
		uintptr(unsafe.Pointer(&procInfoCount)),
		uintptr(unsafe.Pointer(&procInfo[0])),
		uintptr(unsafe.Pointer(&rebootReasons)),
	)

	if ret == 0 && procInfoCount > 0 {
		for i := uint32(0); i < procInfoCount && i < 10; i++ {
			pid := procInfo[i].ProcessID
			log.Printf("Killing process PID %d using file %s", pid, path)
			ps.KillProcess(pid)
		}
	}
}
