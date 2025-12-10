// Author: Ramesh Reddy <rameshreddybalireddy@gmail.com>

package client

import (
	"testing"
	"time"
)

func TestDefaultClientConfig(t *testing.T) {
	config := DefaultClientConfig()

	if config.ServerURL == "" {
		t.Error("ServerURL should not be empty")
	}

	if config.Token == "" {
		t.Error("Token should not be empty")
	}

	if config.Heartbeat.Interval != 5*time.Second {
		t.Errorf("Expected heartbeat interval 5s, got %v", config.Heartbeat.Interval)
	}

	if config.Heartbeat.Timeout != 10*time.Second {
		t.Errorf("Expected heartbeat timeout 10s, got %v", config.Heartbeat.Timeout)
	}

	if config.Terminal.Shell == "" {
		t.Error("Shell should not be empty")
	}
}

func TestReconnectConfig(t *testing.T) {
	config := DefaultClientConfig()

	if config.Reconnect.InitialDelay != 1*time.Second {
		t.Errorf("Expected initial delay 1s, got %v", config.Reconnect.InitialDelay)
	}

	if config.Reconnect.MaxDelay <= config.Reconnect.InitialDelay {
		t.Error("MaxDelay should be greater than InitialDelay")
	}

	if config.Reconnect.Multiplier <= 1.0 {
		t.Error("Multiplier should be greater than 1.0 for exponential backoff")
	}
}

func TestTerminalConfig(t *testing.T) {
	config := DefaultClientConfig()

	if config.Terminal.DefaultRows == 0 {
		t.Error("DefaultRows should be set")
	}

	if config.Terminal.DefaultCols == 0 {
		t.Error("DefaultCols should be set")
	}

	if config.Terminal.Shell == "" {
		t.Error("Shell should be set")
	}
}

