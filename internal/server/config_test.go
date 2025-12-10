// Author: Ramesh Reddy <rameshreddybalireddy@gmail.com>

package server

import (
	"testing"
	"time"
)

func TestDefaultServerConfig(t *testing.T) {
	config := DefaultServerConfig()

	if config.Host != "0.0.0.0" {
		t.Errorf("Expected host 0.0.0.0, got %s", config.Host)
	}

	if config.Port != 8443 {
		t.Errorf("Expected port 8443, got %d", config.Port)
	}

	if config.KeepAlive.Interval != 10*time.Second {
		t.Errorf("Expected keepalive interval 10s, got %v", config.KeepAlive.Interval)
	}

	if config.Sessions.MaxPerClient != 10 {
		t.Errorf("Expected max sessions 10, got %d", config.Sessions.MaxPerClient)
	}

	if config.Token == "" {
		t.Error("Token should not be empty")
	}
}

func TestTLSConfig(t *testing.T) {
	config := DefaultServerConfig()
	config.TLS.Enabled = true
	config.TLS.CertFile = "/path/to/cert.pem"
	config.TLS.KeyFile = "/path/to/key.pem"

	if !config.TLS.Enabled {
		t.Error("TLS should be enabled")
	}

	if config.TLS.CertFile == "" {
		t.Error("Cert file should be set")
	}

	if config.TLS.KeyFile == "" {
		t.Error("Key file should be set")
	}
}

func TestLimitsConfig(t *testing.T) {
	config := DefaultServerConfig()

	if config.Limits.MaxClients <= 0 {
		t.Error("MaxClients should be positive")
	}

	if config.Limits.MaxSessions <= 0 {
		t.Error("MaxSessions should be positive")
	}

	if config.Limits.MaxOutputRate <= 0 {
		t.Error("MaxOutputRate should be positive")
	}
}

