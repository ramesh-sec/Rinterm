// Author: Ramesh Reddy <rameshreddybalireddy@gmail.com>

package client

import (
	"encoding/json"
	"net"
	"os"
	"runtime"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/ramesh-sec/Rinterm/internal/protocol"
	"github.com/sirupsen/logrus"
)

// Client represents the terminal client
type Client struct {
	ID              string
	config          *ClientConfig
	conn            *websocket.Conn
	logger          *logrus.Logger
	terminalManager *TerminalManager
	connected       bool
	mutex           sync.RWMutex
	stopChan        chan struct{}
	sendChan        chan *protocol.Message
}

// NewClient creates a new client instance
func NewClient(config *ClientConfig) *Client {
	logger := logrus.New()
	logger.SetFormatter(&logrus.JSONFormatter{})
	logger.SetLevel(logrus.InfoLevel)

	client := &Client{
		config:    config,
		logger:    logger,
		connected: false,
		stopChan:  make(chan struct{}),
		sendChan:  make(chan *protocol.Message, 256),
	}

	client.terminalManager = NewTerminalManager(client, logger)

	return client
}

// Connect connects to the server and registers
func (c *Client) Connect() error {
	// Get local IP address
	localIP := getLocalIP()

	// Get hostname
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}

	// Connect to server
	dialer := websocket.Dialer{
		HandshakeTimeout: 10 * time.Second,
	}

	conn, _, err := dialer.Dial(c.config.ServerURL+"/ws/register", nil)
	if err != nil {
		return err
	}

	c.mutex.Lock()
	c.conn = conn
	c.mutex.Unlock()

	// Send registration message
	regData := protocol.RegisterData{
		Hostname: hostname,
		IP:       localIP,
		OS:       runtime.GOOS + " " + getOSVersion(),
		Arch:     runtime.GOARCH,
		Token:    c.config.Token,
		Metadata: map[string]string{
			"version": "1.0.0",
		},
	}

	regMsg := protocol.NewMessage(protocol.MsgTypeRegister, regData)
	if err := conn.WriteJSON(regMsg); err != nil {
		conn.Close()
		return err
	}

	// Read registration acknowledgment
	var ackMsg protocol.Message
	if err := conn.ReadJSON(&ackMsg); err != nil {
		conn.Close()
		return err
	}

	if ackMsg.Type != protocol.MsgTypeRegisterAck {
		conn.Close()
		c.logger.Error("Expected REGISTER_ACK message")
		return ErrNotConnected
	}

	// Parse ack data
	ackBytes, _ := json.Marshal(ackMsg.Data)
	var ackData protocol.RegisterAckData
	if err := json.Unmarshal(ackBytes, &ackData); err != nil {
		conn.Close()
		return err
	}

	if ackData.Status != "success" {
		conn.Close()
		c.logger.WithField("message", ackData.Message).Error("Registration failed")
		return ErrNotConnected
	}

	c.mutex.Lock()
	c.ID = ackData.ClientID
	c.connected = true
	c.mutex.Unlock()

	c.logger.WithFields(logrus.Fields{
		"clientId": c.ID,
		"hostname": hostname,
		"ip":       localIP,
	}).Info("Successfully registered with server")

	// Start message handlers
	go c.writePump()
	go c.readPump()
	go c.heartbeatLoop()

	return nil
}

// readPump reads messages from the server
func (c *Client) readPump() {
	defer func() {
		c.Disconnect()
	}()

	for {
		var msg protocol.Message
		if err := c.conn.ReadJSON(&msg); err != nil {
			c.logger.WithError(err).Warn("Error reading message from server")
			return
		}

		c.handleMessage(&msg)
	}
}

// writePump writes messages to the server
func (c *Client) writePump() {
	ticker := time.NewTicker(54 * time.Second)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case msg, ok := <-c.sendChan:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			if err := c.conn.WriteJSON(msg); err != nil {
				c.logger.WithError(err).Error("Error writing message to server")
				return
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}

		case <-c.stopChan:
			return
		}
	}
}

// handleMessage handles incoming messages from server
func (c *Client) handleMessage(msg *protocol.Message) {
	switch msg.Type {
	case protocol.MsgTypeStartTerminal:
		// Parse start terminal data
		startBytes, _ := json.Marshal(msg.Data)
		var startData protocol.StartTerminalData
		if err := json.Unmarshal(startBytes, &startData); err != nil {
			c.logger.WithError(err).Error("Failed to parse start terminal data")
			return
		}

		// Start terminal
		shell := startData.Shell
		if shell == "" {
			shell = c.config.Terminal.Shell
		}

		// Pass username and password for authentication
		if err := c.terminalManager.StartTerminal(
			startData.SessionID,
			shell,
			startData.Rows,
			startData.Cols,
			startData.Username,
			startData.Password,
		); err != nil {
			c.logger.WithError(err).Error("Failed to start terminal")
			errMsg := protocol.NewMessage(protocol.MsgTypeError, protocol.ErrorData{
				Code:    "TERMINAL_START_FAILED",
				Message: err.Error(),
			})
			c.SendMessage(errMsg)
		}

	case protocol.MsgTypeTerminalInput:
		// Parse input data
		inputBytes, _ := json.Marshal(msg.Data)
		var inputData protocol.TerminalInputData
		if err := json.Unmarshal(inputBytes, &inputData); err != nil {
			c.logger.WithError(err).Error("Failed to parse terminal input data")
			return
		}

		// Write to terminal
		if err := c.terminalManager.WriteToTerminal(inputData.SessionID, inputData.Data); err != nil {
			c.logger.WithError(err).Error("Failed to write to terminal")
		}

	case protocol.MsgTypeTerminalResize:
		// Parse resize data
		resizeBytes, _ := json.Marshal(msg.Data)
		var resizeData protocol.TerminalResizeData
		if err := json.Unmarshal(resizeBytes, &resizeData); err != nil {
			c.logger.WithError(err).Error("Failed to parse resize data")
			return
		}

		// Resize terminal
		if err := c.terminalManager.ResizeTerminal(resizeData.SessionID, resizeData.Rows, resizeData.Cols); err != nil {
			c.logger.WithError(err).Error("Failed to resize terminal")
		}

	case protocol.MsgTypeStopTerminal:
		// Parse stop data
		stopBytes, _ := json.Marshal(msg.Data)
		var stopData map[string]string
		if err := json.Unmarshal(stopBytes, &stopData); err != nil {
			c.logger.WithError(err).Error("Failed to parse stop data")
			return
		}

		// Stop terminal
		if sessionID, ok := stopData["sessionId"]; ok {
			if err := c.terminalManager.StopTerminal(sessionID); err != nil {
				c.logger.WithError(err).Error("Failed to stop terminal")
			}
		}

	case protocol.MsgTypePing:
		// Server ping, ignore (heartbeat handles this)

	default:
		c.logger.WithField("type", msg.Type).Warn("Unknown message type from server")
	}
}

// heartbeatLoop sends periodic heartbeats
func (c *Client) heartbeatLoop() {
	ticker := time.NewTicker(c.config.Heartbeat.Interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			c.mutex.RLock()
			clientID := c.ID
			connected := c.connected
			c.mutex.RUnlock()

			if !connected {
				return
			}

			heartbeatMsg := protocol.NewMessage(protocol.MsgTypeHeartbeat, protocol.HeartbeatData{
				ClientID:  clientID,
				Timestamp: time.Now(),
			})
			c.SendMessage(heartbeatMsg)

		case <-c.stopChan:
			return
		}
	}
}

// SendMessage sends a message to the server
func (c *Client) SendMessage(msg *protocol.Message) error {
	select {
	case c.sendChan <- msg:
		return nil
	case <-c.stopChan:
		return ErrNotConnected
	default:
		// Channel full
		return ErrNotConnected
	}
}

// Disconnect disconnects from the server
func (c *Client) Disconnect() {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if !c.connected {
		return
	}

	c.connected = false
	close(c.stopChan)

	if c.conn != nil {
		c.conn.Close()
	}

	// Close all terminal sessions
	c.terminalManager.CloseAll()

	c.logger.Info("Disconnected from server")
}

// Run runs the client with automatic reconnection
func (c *Client) Run() {
	delay := c.config.Reconnect.InitialDelay

	for {
		c.logger.Info("Attempting to connect to server...")

		if err := c.Connect(); err != nil {
			c.logger.WithError(err).Errorf("Failed to connect, retrying in %v", delay)
			time.Sleep(delay)

			// Exponential backoff
			delay = time.Duration(float64(delay) * c.config.Reconnect.Multiplier)
			if delay > c.config.Reconnect.MaxDelay {
				delay = c.config.Reconnect.MaxDelay
			}
			continue
		}

		// Reset delay on successful connection
		delay = c.config.Reconnect.InitialDelay

		// Wait for disconnect
		c.mutex.RLock()
		connected := c.connected
		c.mutex.RUnlock()

		for connected {
			time.Sleep(1 * time.Second)
			c.mutex.RLock()
			connected = c.connected
			c.mutex.RUnlock()
		}

		c.logger.Info("Connection lost, attempting to reconnect...")
		time.Sleep(delay)

		// Reset for next connection
		c.stopChan = make(chan struct{})
		c.sendChan = make(chan *protocol.Message, 256)
	}
}

// IsConnected returns whether the client is connected
func (c *Client) IsConnected() bool {
	c.mutex.RLock()
	defer c.mutex.RUnlock()
	return c.connected
}

// getLocalIP gets the local IP address
func getLocalIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "unknown"
	}

	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				return ipnet.IP.String()
			}
		}
	}

	return "unknown"
}

// getOSVersion gets the OS version
func getOSVersion() string {
	switch runtime.GOOS {
	case "linux":
		// Try to read /etc/os-release
		if data, err := os.ReadFile("/etc/os-release"); err == nil {
			return string(data[:min(50, len(data))])
		}
		return "Linux"
	case "darwin":
		return "macOS"
	case "windows":
		return "Windows"
	default:
		return runtime.GOOS
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
