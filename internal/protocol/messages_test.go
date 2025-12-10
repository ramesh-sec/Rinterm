
// Author: Ramesh Reddy <rameshreddybalireddy@gmail.com>

package protocol

import (
	"testing"
	"time"
)

func TestNewMessage(t *testing.T) {
	data := map[string]string{"key": "value"}
	msg := NewMessage(MsgTypeRegister, data)

	if msg.Type != MsgTypeRegister {
		t.Errorf("Expected type %s, got %s", MsgTypeRegister, msg.Type)
	}

	if msg.Data == nil {
		t.Error("Expected data to be set")
	}

	if msg.Timestamp.IsZero() {
		t.Error("Expected timestamp to be set")
	}

	// Timestamp should be recent
	if time.Since(msg.Timestamp) > time.Second {
		t.Error("Timestamp is not recent")
	}
}

func TestRegisterData(t *testing.T) {
	regData := RegisterData{
		Hostname: "test-host",
		IP:       "192.168.1.10",
		OS:       "Ubuntu 22.04",
		Arch:     "amd64",
		Token:    "test-token",
		Metadata: map[string]string{"version": "1.0"},
	}

	if regData.Hostname != "test-host" {
		t.Error("Hostname not set correctly")
	}
	if regData.IP != "192.168.1.10" {
		t.Error("IP not set correctly")
	}
	if regData.Metadata["version"] != "1.0" {
		t.Error("Metadata not set correctly")
	}
}

func TestMessageTypes(t *testing.T) {
	tests := []struct {
		msgType MessageType
		expected string
	}{
		{MsgTypeRegister, "REGISTER"},
		{MsgTypeHeartbeat, "HEARTBEAT"},
		{MsgTypeTerminalOutput, "TERMINAL_OUTPUT"},
		{MsgTypeRegisterAck, "REGISTER_ACK"},
		{MsgTypeStartTerminal, "START_TERMINAL"},
	}

	for _, tt := range tests {
		if string(tt.msgType) != tt.expected {
			t.Errorf("Expected %s, got %s", tt.expected, tt.msgType)
		}
	}
}

