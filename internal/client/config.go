// Author: Ramesh Reddy <rameshreddybalireddy@gmail.com>

package client

import (
	"errors"
	"time"
)

var (
	ErrSessionNotFound = errors.New("session not found")
	ErrNotConnected    = errors.New("not connected to server")
)

// ClientConfig holds client configuration
type ClientConfig struct {
	ServerURL   string
	Token       string
	Heartbeat   HeartbeatConfig
	Reconnect   ReconnectConfig
	Terminal    TerminalConfig
}

// HeartbeatConfig holds heartbeat configuration
type HeartbeatConfig struct {
	Interval time.Duration
	Timeout  time.Duration
}

// ReconnectConfig holds reconnection configuration
type ReconnectConfig struct {
	InitialDelay time.Duration
	MaxDelay     time.Duration
	Multiplier   float64
}

// TerminalConfig holds terminal configuration
type TerminalConfig struct {
	Shell       string
	DefaultRows uint16
	DefaultCols uint16
}

// DefaultClientConfig returns default client configuration
func DefaultClientConfig() *ClientConfig {
	return &ClientConfig{
		ServerURL: "ws://localhost:8443",
		Token:     "default-secret-token",
		Heartbeat: HeartbeatConfig{
			Interval: 5 * time.Second,
			Timeout:  10 * time.Second,
		},
		Reconnect: ReconnectConfig{
			InitialDelay: 1 * time.Second,
			MaxDelay:     5 * time.Minute,
			Multiplier:   2.0,
		},
		Terminal: TerminalConfig{
			Shell:       "/bin/bash",
			DefaultRows: 24,
			DefaultCols: 80,
		},
	}
}

