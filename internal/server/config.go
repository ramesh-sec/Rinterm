// Author: Ramesh Reddy <rameshreddybalireddy@gmail.com>

package server

import (
	"errors"
	"time"
)

var (
	ErrClientNotFound  = errors.New("client not found")
	ErrSessionNotFound = errors.New("session not found")
	ErrInvalidToken    = errors.New("invalid registration token")
)

// ServerConfig holds server configuration
type ServerConfig struct {
	Host      string
	Port      int
	TLS       TLSConfig
	KeepAlive KeepAliveConfig
	Sessions  SessionsConfig
	Limits    LimitsConfig
	Token     string // Registration token
}

// TLSConfig holds TLS configuration
type TLSConfig struct {
	Enabled  bool
	CertFile string
	KeyFile  string
}

// KeepAliveConfig holds keep-alive configuration
type KeepAliveConfig struct {
	Interval time.Duration
	Timeout  time.Duration
	Cleanup  time.Duration
}

// SessionsConfig holds session configuration
type SessionsConfig struct {
	MaxPerClient int
	IdleTimeout  time.Duration
	BufferSize   int
}

// LimitsConfig holds limit configuration
type LimitsConfig struct {
	MaxClients       int
	MaxSessions      int
	MaxOutputRate    int // bytes per second
}

// DefaultServerConfig returns default server configuration
func DefaultServerConfig() *ServerConfig {
	return &ServerConfig{
		Host: "0.0.0.0",
		Port: 8443,
		TLS: TLSConfig{
			Enabled:  false,
			CertFile: "",
			KeyFile:  "",
		},
		KeepAlive: KeepAliveConfig{
			Interval: 10 * time.Second,
			Timeout:  15 * time.Second,
			Cleanup:  30 * time.Second,
		},
		Sessions: SessionsConfig{
			MaxPerClient: 10,
			IdleTimeout:  1 * time.Hour,
			BufferSize:   1000,
		},
		Limits: LimitsConfig{
			MaxClients:    1000,
			MaxSessions:   100,
			MaxOutputRate: 1024 * 1024, // 1MB/s
		},
		Token: "default-secret-token", // Should be changed in production
	}
}

