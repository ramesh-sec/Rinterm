// Author: Ramesh Reddy <rameshreddybalireddy@gmail.com>

package protocol

import "time"

// MessageType represents the type of WebSocket message
type MessageType string

const (
	// Client -> Server messages
	MsgTypeRegister        MessageType = "REGISTER"
	MsgTypeHeartbeat       MessageType = "HEARTBEAT"
	MsgTypeTerminalOutput  MessageType = "TERMINAL_OUTPUT"
	MsgTypeTerminalResize  MessageType = "TERMINAL_RESIZE"
	MsgTypeError           MessageType = "ERROR"
	MsgTypeReady           MessageType = "READY"

	// Server -> Client messages
	MsgTypeRegisterAck    MessageType = "REGISTER_ACK"
	MsgTypeStartTerminal  MessageType = "START_TERMINAL"
	MsgTypeTerminalInput  MessageType = "TERMINAL_INPUT"
	MsgTypeStopTerminal   MessageType = "STOP_TERMINAL"
	MsgTypePing           MessageType = "PING"
)

// Message is the base structure for all WebSocket messages
type Message struct {
	Type      MessageType     `json:"type"`
	Data      interface{}     `json:"data"`
	Timestamp time.Time       `json:"timestamp"`
}

// RegisterData contains client registration information
type RegisterData struct {
	Hostname string            `json:"hostname"`
	IP       string            `json:"ip"`
	OS       string            `json:"os"`
	Arch     string            `json:"arch"`
	Token    string            `json:"token"`
	Metadata map[string]string `json:"metadata,omitempty"`
}

// RegisterAckData contains registration acknowledgment
type RegisterAckData struct {
	ClientID string `json:"clientId"`
	Status   string `json:"status"`
	Message  string `json:"message,omitempty"`
}

// HeartbeatData contains keep-alive information
type HeartbeatData struct {
	ClientID  string    `json:"clientId"`
	Timestamp time.Time `json:"timestamp"`
}

// StartTerminalData contains terminal startup parameters
type StartTerminalData struct {
	SessionID string `json:"sessionId"`
	Shell     string `json:"shell,omitempty"`
	Rows      uint16 `json:"rows"`
	Cols      uint16 `json:"cols"`
	Username  string `json:"username,omitempty"`  // User to login as
	Password  string `json:"password,omitempty"`  // Password for authentication
}

// TerminalInputData contains user input for terminal
type TerminalInputData struct {
	SessionID string `json:"sessionId"`
	Data      string `json:"data"`
}

// TerminalOutputData contains terminal output
type TerminalOutputData struct {
	SessionID string `json:"sessionId"`
	Data      string `json:"data"`
}

// TerminalResizeData contains terminal resize information
type TerminalResizeData struct {
	SessionID string `json:"sessionId"`
	Rows      uint16 `json:"rows"`
	Cols      uint16 `json:"cols"`
}

// ErrorData contains error information
type ErrorData struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

// ClientInfo contains information about a registered client
type ClientInfo struct {
	ID            string            `json:"id"`
	Hostname      string            `json:"hostname"`
	IP            string            `json:"ip"`
	OS            string            `json:"os"`
	Arch          string            `json:"arch"`
	LastHeartbeat time.Time         `json:"lastHeartbeat"`
	Active        bool              `json:"active"`
	Connected     bool              `json:"connected"`
	RegisteredAt  time.Time         `json:"registeredAt"`
	Metadata      map[string]string `json:"metadata,omitempty"`
}

// NewMessage creates a new message with the current timestamp
func NewMessage(msgType MessageType, data interface{}) *Message {
	return &Message{
		Type:      msgType,
		Data:      data,
		Timestamp: time.Now(),
	}
}

