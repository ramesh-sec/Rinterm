// Author: Ramesh Reddy <rameshreddybalireddy@gmail.com>

package server

import (
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/ramesh-sec/Rinterm/internal/protocol"
	"github.com/sirupsen/logrus"
)

// TerminalSession represents an active terminal session
type TerminalSession struct {
	ID            string
	ClientID      string
	WebConn       *websocket.Conn // Connection to web UI
	ClientConn    *ClientConnection // Connection to client machine
	StartTime     time.Time
	Active        bool
	mutex         sync.RWMutex
	webSendChan   chan *protocol.Message
	closeChan     chan struct{}
}

// SessionManager manages terminal sessions
type SessionManager struct {
	sessions      map[string]*TerminalSession
	sessionsMutex sync.RWMutex
	clientManager *ClientManager
	logger        *logrus.Logger
	config        *ServerConfig
}

// NewSessionManager creates a new session manager
func NewSessionManager(clientManager *ClientManager, config *ServerConfig, logger *logrus.Logger) *SessionManager {
	return &SessionManager{
		sessions:      make(map[string]*TerminalSession),
		clientManager: clientManager,
		logger:        logger,
		config:        config,
	}
}

// CreateSession creates a new terminal session
func (sm *SessionManager) CreateSession(clientID string, webConn *websocket.Conn, rows, cols uint16, username, password string) (*TerminalSession, error) {
	client, ok := sm.clientManager.GetClient(clientID)
	if !ok {
		return nil, ErrClientNotFound
	}

	sessionID := uuid.New().String()

	session := &TerminalSession{
		ID:          sessionID,
		ClientID:    clientID,
		WebConn:     webConn,
		ClientConn:  client,
		StartTime:   time.Now(),
		Active:      true,
		webSendChan: make(chan *protocol.Message, 256),
		closeChan:   make(chan struct{}),
	}

	sm.sessionsMutex.Lock()
	sm.sessions[sessionID] = session
	sm.sessionsMutex.Unlock()

	// Start web writer goroutine
	go session.webWritePump()

	// Send START_TERMINAL message to client with credentials
	startMsg := protocol.NewMessage(protocol.MsgTypeStartTerminal, protocol.StartTerminalData{
		SessionID: sessionID,
		Shell:     "/bin/bash",
		Rows:      rows,
		Cols:      cols,
		Username:  username,
		Password:  password,
	})

	if err := client.SendMessage(startMsg); err != nil {
		sm.CloseSession(sessionID)
		return nil, err
	}

	logFields := logrus.Fields{
		"sessionId": sessionID,
		"clientId":  clientID,
	}
	if username != "" {
		logFields["username"] = username
	}
	sm.logger.WithFields(logFields).Info("Terminal session created")

	return session, nil
}

// GetSession retrieves a session by ID
func (sm *SessionManager) GetSession(sessionID string) (*TerminalSession, bool) {
	sm.sessionsMutex.RLock()
	defer sm.sessionsMutex.RUnlock()
	session, ok := sm.sessions[sessionID]
	return session, ok
}

// CloseSession closes a terminal session
func (sm *SessionManager) CloseSession(sessionID string) {
	sm.sessionsMutex.Lock()
	session, ok := sm.sessions[sessionID]
	if !ok {
		sm.sessionsMutex.Unlock()
		return
	}
	delete(sm.sessions, sessionID)
	sm.sessionsMutex.Unlock()

	session.Close()

	// Send STOP_TERMINAL message to client
	stopMsg := protocol.NewMessage(protocol.MsgTypeStopTerminal, map[string]string{
		"sessionId": sessionID,
	})
	session.ClientConn.SendMessage(stopMsg)

	sm.logger.WithField("sessionId", sessionID).Info("Terminal session closed")
}

// ForwardToClient forwards input from web UI to client
func (sm *SessionManager) ForwardToClient(sessionID string, data string) error {
	session, ok := sm.GetSession(sessionID)
	if !ok {
		return ErrSessionNotFound
	}

	msg := protocol.NewMessage(protocol.MsgTypeTerminalInput, protocol.TerminalInputData{
		SessionID: sessionID,
		Data:      data,
	})

	return session.ClientConn.SendMessage(msg)
}

// ForwardToWeb forwards output from client to web UI
func (sm *SessionManager) ForwardToWeb(sessionID string, data string) error {
	session, ok := sm.GetSession(sessionID)
	if !ok {
		return ErrSessionNotFound
	}

	msg := protocol.NewMessage(protocol.MsgTypeTerminalOutput, protocol.TerminalOutputData{
		SessionID: sessionID,
		Data:      data,
	})

	return session.SendToWeb(msg)
}

// ResizeTerminal resizes a terminal session
func (sm *SessionManager) ResizeTerminal(sessionID string, rows, cols uint16) error {
	session, ok := sm.GetSession(sessionID)
	if !ok {
		return ErrSessionNotFound
	}

	msg := protocol.NewMessage(protocol.MsgTypeTerminalResize, protocol.TerminalResizeData{
		SessionID: sessionID,
		Rows:      rows,
		Cols:      cols,
	})

	return session.ClientConn.SendMessage(msg)
}

// CleanupIdleSessions removes idle sessions
func (sm *SessionManager) CleanupIdleSessions() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		sm.sessionsMutex.RLock()
		toRemove := []string{}
		now := time.Now()

		for sessionID, session := range sm.sessions {
			session.mutex.RLock()
			if now.Sub(session.StartTime) > sm.config.Sessions.IdleTimeout {
				toRemove = append(toRemove, sessionID)
			}
			session.mutex.RUnlock()
		}
		sm.sessionsMutex.RUnlock()

		for _, sessionID := range toRemove {
			sm.logger.WithField("sessionId", sessionID).Warn("Closing idle session")
			sm.CloseSession(sessionID)
		}
	}
}

// SendToWeb sends a message to the web UI
func (ts *TerminalSession) SendToWeb(msg *protocol.Message) error {
	select {
	case ts.webSendChan <- msg:
		return nil
	case <-ts.closeChan:
		return websocket.ErrCloseSent
	default:
		return websocket.ErrCloseSent
	}
}

// webWritePump pumps messages to the web UI
func (ts *TerminalSession) webWritePump() {
	defer ts.WebConn.Close()

	for {
		select {
		case message, ok := <-ts.webSendChan:
			ts.WebConn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				ts.WebConn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			if err := ts.WebConn.WriteJSON(message); err != nil {
				return
			}

		case <-ts.closeChan:
			return
		}
	}
}

// Close closes the session
func (ts *TerminalSession) Close() {
	ts.mutex.Lock()
	defer ts.mutex.Unlock()

	select {
	case <-ts.closeChan:
		return
	default:
		close(ts.closeChan)
		close(ts.webSendChan)
		ts.WebConn.Close()
		ts.Active = false
	}
}

