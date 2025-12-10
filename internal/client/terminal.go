// Author: Ramesh Reddy <rameshreddybalireddy@gmail.com>

package client

import (
	"io"
	"os"
	"os/exec"
	"sync"
	"time"

	"github.com/creack/pty"
	"github.com/ramesh-sec/Rinterm/internal/protocol"
	"github.com/sirupsen/logrus"
)

// TerminalSession represents a PTY session
type TerminalSession struct {
	SessionID string
	PTY       *os.File
	CMD       *exec.Cmd
	closeChan chan struct{}
	closed    bool
	mutex     sync.Mutex
}

// TerminalManager manages PTY sessions
type TerminalManager struct {
	sessions map[string]*TerminalSession
	mutex    sync.RWMutex
	client   *Client
	logger   *logrus.Logger
}

// NewTerminalManager creates a new terminal manager
func NewTerminalManager(client *Client, logger *logrus.Logger) *TerminalManager {
	return &TerminalManager{
		sessions: make(map[string]*TerminalSession),
		client:   client,
		logger:   logger,
	}
}

// StartTerminal starts a new PTY session
func (tm *TerminalManager) StartTerminal(sessionID, shell string, rows, cols uint16, username, password string) error {
	tm.mutex.Lock()
	defer tm.mutex.Unlock()

	// Check if session already exists
	if _, exists := tm.sessions[sessionID]; exists {
		tm.logger.WithField("sessionId", sessionID).Warn("Session already exists")
		return nil
	}

	// Default shell
	if shell == "" {
		shell = "/bin/bash"
	}

	var cmd *exec.Cmd

	// If username provided, login as that user
	if username != "" {
		// Use 'su' to switch user with password
		// Format: echo "password" | su - username -c "shell"
		cmd = exec.Command("su", "-", username, "-c", shell)

		// We'll write password via stdin after PTY starts
		tm.logger.WithFields(logrus.Fields{
			"sessionId": sessionID,
			"username":  username,
		}).Info("Starting terminal with user authentication")
	} else {
		// No username - run as current user
		cmd = exec.Command(shell)
		tm.logger.WithField("sessionId", sessionID).Info("Starting terminal as current user")
	}

	cmd.Env = os.Environ()

	// Start PTY
	ptmx, err := pty.Start(cmd)
	if err != nil {
		tm.logger.WithError(err).Error("Failed to start PTY")
		return err
	}

	// Set terminal size
	if err := pty.Setsize(ptmx, &pty.Winsize{
		Rows: rows,
		Cols: cols,
	}); err != nil {
		tm.logger.WithError(err).Warn("Failed to set terminal size")
	}

	// If username provided, write password to stdin for 'su' command
	if username != "" && password != "" {
		// Give su a moment to prompt for password
		time.Sleep(100 * time.Millisecond)

		// Write password followed by newline
		_, err := ptmx.Write([]byte(password + "\n"))
		if err != nil {
			tm.logger.WithError(err).Error("Failed to write password")
			ptmx.Close()
			cmd.Process.Kill()
			return err
		}
	}

	session := &TerminalSession{
		SessionID: sessionID,
		PTY:       ptmx,
		CMD:       cmd,
		closeChan: make(chan struct{}),
	}

	tm.sessions[sessionID] = session

	// Start reading from PTY
	go tm.readFromPTY(session)

	// Send READY message
	readyMsg := protocol.NewMessage(protocol.MsgTypeReady, map[string]string{
		"sessionId": sessionID,
	})
	tm.client.SendMessage(readyMsg)

	tm.logger.WithField("sessionId", sessionID).Info("Terminal session started")

	return nil
}

// StopTerminal stops a PTY session
func (tm *TerminalManager) StopTerminal(sessionID string) error {
	tm.mutex.Lock()
	session, exists := tm.sessions[sessionID]
	if !exists {
		tm.mutex.Unlock()
		return nil
	}
	delete(tm.sessions, sessionID)
	tm.mutex.Unlock()

	session.Close()
	tm.logger.WithField("sessionId", sessionID).Info("Terminal session stopped")

	return nil
}

// WriteToTerminal writes data to a PTY
func (tm *TerminalManager) WriteToTerminal(sessionID, data string) error {
	tm.mutex.RLock()
	session, exists := tm.sessions[sessionID]
	tm.mutex.RUnlock()

	if !exists {
		return ErrSessionNotFound
	}

	_, err := session.PTY.Write([]byte(data))
	return err
}

// ResizeTerminal resizes a PTY
func (tm *TerminalManager) ResizeTerminal(sessionID string, rows, cols uint16) error {
	tm.mutex.RLock()
	session, exists := tm.sessions[sessionID]
	tm.mutex.RUnlock()

	if !exists {
		return ErrSessionNotFound
	}

	return pty.Setsize(session.PTY, &pty.Winsize{
		Rows: rows,
		Cols: cols,
	})
}

// readFromPTY reads output from PTY and sends to server
func (tm *TerminalManager) readFromPTY(session *TerminalSession) {
	defer session.Close()

	buf := make([]byte, 8192)
	for {
		select {
		case <-session.closeChan:
			return
		default:
			n, err := session.PTY.Read(buf)
			if err != nil {
				if err != io.EOF {
					tm.logger.WithError(err).Error("Error reading from PTY")
				}
				return
			}

			if n > 0 {
				// Send output to server
				outputMsg := protocol.NewMessage(protocol.MsgTypeTerminalOutput, protocol.TerminalOutputData{
					SessionID: session.SessionID,
					Data:      string(buf[:n]),
				})
				tm.client.SendMessage(outputMsg)
			}
		}
	}
}

// Close closes a terminal session
func (ts *TerminalSession) Close() {
	ts.mutex.Lock()
	defer ts.mutex.Unlock()

	if ts.closed {
		return
	}

	ts.closed = true
	close(ts.closeChan)

	if ts.PTY != nil {
		ts.PTY.Close()
	}

	if ts.CMD != nil && ts.CMD.Process != nil {
		ts.CMD.Process.Kill()
	}
}

// CloseAll closes all terminal sessions
func (tm *TerminalManager) CloseAll() {
	tm.mutex.Lock()
	defer tm.mutex.Unlock()

	for sessionID, session := range tm.sessions {
		session.Close()
		tm.logger.WithField("sessionId", sessionID).Info("Closed terminal session")
	}

	tm.sessions = make(map[string]*TerminalSession)
}
