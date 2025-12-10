// Author: Ramesh Reddy <rameshreddybalireddy@gmail.com>

package server

import (
	"net/http"
	"testing"
	"time"
)

// TestServerActualStartup tests the real Start() method
func TestServerActualStartup(t *testing.T) {
	config := DefaultServerConfig()
	config.Port = 0 // Use port 0 to get a random available port
	
	srv := NewServer(config)
	
	// Start server in goroutine
	errChan := make(chan error, 1)
	go func() {
		errChan <- srv.Start()
	}()
	
	// Give server time to start
	time.Sleep(100 * time.Millisecond)
	
	// Server should be running, no error yet
	select {
	case err := <-errChan:
		t.Fatalf("Server failed to start: %v", err)
	default:
		// Good, server is running
	}
	
	// Cleanup
	srv.Shutdown()
}

// TestServerPortBinding tests that the server binds to the correct port
func TestServerPortBinding(t *testing.T) {
	config := DefaultServerConfig()
	config.Port = 19999 // Use a high port number for testing
	
	srv := NewServer(config)
	
	// Start server in goroutine
	go func() {
		srv.Start()
	}()
	
	// Give server time to start
	time.Sleep(200 * time.Millisecond)
	
	// Try to connect to the server
	resp, err := http.Get("http://localhost:19999/health")
	if err != nil {
		t.Fatalf("Failed to connect to server: %v", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}
	
	// Cleanup
	srv.Shutdown()
}

// TestServerInvalidPort tests error handling for invalid port
func TestServerInvalidPort(t *testing.T) {
	config := DefaultServerConfig()
	config.Port = -1 // Invalid port
	
	srv := NewServer(config)
	
	err := srv.Start()
	if err == nil {
		t.Error("Expected error for invalid port, got nil")
		srv.Shutdown()
	}
}

