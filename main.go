package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	// Check for admin privileges
	if !isAdmin() {
		log.Fatal("This program requires administrator privileges. Please run as administrator.")
	}

	log.Println("Starting Antivirus System...")

	// Initialize configuration manager
	config := NewConfigManager()

	// Initialize process scanner
	scanner := NewProcessScanner()

	// Initialize threat analyzer
	analyzer := NewThreatAnalyzer()

	// Initialize system cleaner
	cleaner := NewSystemCleaner()

	// Start background scanning with configurable interval
	go func() {
		ticker := time.NewTicker(config.GetScanInterval())
		defer ticker.Stop()
		for {
			select {
			case <-config.GetStopChan():
				log.Println("Process scanner stopped")
				return
			case <-ticker.C:
				scanner.ScanAllProcesses(analyzer)
			}
		}
	}()

	// Start background system scanning with configurable interval
	go func() {
		ticker := time.NewTicker(config.GetNetworkInterval())
		defer ticker.Stop()
		for {
			select {
			case <-config.GetStopChan():
				log.Println("Network scanner stopped")
				return
			case <-ticker.C:
				cleaner.ScanNetworkConnections(scanner)
			}
		}
	}()

	// Initialize web server
	server := NewWebServer(scanner, analyzer, cleaner, config)

	// Create HTTP server
	httpServer := &http.Server{
		Addr:    ":9090",
		Handler: server.Router(),
	}

	// Start web server
	go func() {
		log.Println("Web panel starting on http://localhost:9090")
		log.Println("Access the dashboard in your browser")
		log.Println("To shutdown: Use web interface or Ctrl+C")
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Failed to start web server:", err)
		}
	}()

	// Wait for interrupt signal or web shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	select {
	case <-sigChan:
		log.Println("Received interrupt signal...")
	case <-config.GetStopChan():
		log.Println("Received shutdown signal from web interface...")
	}

	// Graceful shutdown
	log.Println("Shutting down antivirus system...")
	config.Shutdown()

	// Shutdown HTTP server
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(ctx); err != nil {
		log.Printf("HTTP server shutdown error: %v", err)
	}

	log.Println("Antivirus system stopped successfully")
	time.Sleep(1 * time.Second) // Allow logs to flush
}

func isAdmin() bool {
	_, err := os.Open("\\\\.\\PHYSICALDRIVE0")
	if err != nil {
		return false
	}
	return true
}
