package main

import (
	"sync"
	"time"
)

// ConfigManager handles runtime configuration
type ConfigManager struct {
	mu              sync.RWMutex
	scanInterval    time.Duration
	networkInterval time.Duration
	autoRefreshWeb  bool
	port            int
	stopChan        chan bool
}

func NewConfigManager() *ConfigManager {
	return &ConfigManager{
		scanInterval:    5 * time.Second,
		networkInterval: 30 * time.Second,
		autoRefreshWeb:  true,
		port:            9090,
		stopChan:        make(chan bool, 1),
	}
}

func (cm *ConfigManager) GetScanInterval() time.Duration {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	return cm.scanInterval
}

func (cm *ConfigManager) SetScanInterval(interval time.Duration) {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	cm.scanInterval = interval
}

func (cm *ConfigManager) GetNetworkInterval() time.Duration {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	return cm.networkInterval
}

func (cm *ConfigManager) SetNetworkInterval(interval time.Duration) {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	cm.networkInterval = interval
}

func (cm *ConfigManager) GetAutoRefresh() bool {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	return cm.autoRefreshWeb
}

func (cm *ConfigManager) SetAutoRefresh(enabled bool) {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	cm.autoRefreshWeb = enabled
}

func (cm *ConfigManager) GetPort() int {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	return cm.port
}

func (cm *ConfigManager) GetStopChan() chan bool {
	return cm.stopChan
}

func (cm *ConfigManager) Shutdown() {
	select {
	case cm.stopChan <- true:
	default:
	}
}
