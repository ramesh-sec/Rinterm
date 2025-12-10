// Author: Ramesh Reddy <rameshreddybalireddy@gmail.com>

package server

import (
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/ramesh-sec/Rinterm/internal/protocol"
	"github.com/sirupsen/logrus"
)

// ClientConnection represents a connected client
type ClientConnection struct {
	ID            string
	Conn          *websocket.Conn
	LastHeartbeat time.Time
	Metadata      protocol.ClientInfo
	Active        bool
	mutex         sync.RWMutex
	sendChan      chan *protocol.Message
	closeChan     chan struct{}
}

// ClientManager manages all connected clients
type ClientManager struct {
	clients      map[string]*ClientConnection
	clientsMutex sync.RWMutex
	logger       *logrus.Logger
	config       *ServerConfig
}

// NewClientManager creates a new client manager
func NewClientManager(config *ServerConfig, logger *logrus.Logger) *ClientManager {
	return &ClientManager{
		clients: make(map[string]*ClientConnection),
		logger:  logger,
		config:  config,
	}
}

// RegisterClient registers a new client connection
func (cm *ClientManager) RegisterClient(clientID string, conn *websocket.Conn, metadata protocol.ClientInfo) *ClientConnection {
	cm.clientsMutex.Lock()
	defer cm.clientsMutex.Unlock()

	// Close existing connection if any
	if existing, ok := cm.clients[clientID]; ok {
		cm.logger.WithField("clientId", clientID).Warn("Client already registered, closing old connection")
		existing.Close()
	}

	client := &ClientConnection{
		ID:            clientID,
		Conn:          conn,
		LastHeartbeat: time.Now(),
		Metadata:      metadata,
		Active:        true,
		sendChan:      make(chan *protocol.Message, 256),
		closeChan:     make(chan struct{}),
	}

	cm.clients[clientID] = client

	// Start writer goroutine
	go client.writePump()

	cm.logger.WithFields(logrus.Fields{
		"clientId": clientID,
		"hostname": metadata.Hostname,
		"ip":       metadata.IP,
	}).Info("Client registered successfully")

	return client
}

// UnregisterClient removes a client
func (cm *ClientManager) UnregisterClient(clientID string) {
	cm.clientsMutex.Lock()
	defer cm.clientsMutex.Unlock()

	if client, ok := cm.clients[clientID]; ok {
		client.Close()
		delete(cm.clients, clientID)
		cm.logger.WithField("clientId", clientID).Info("Client unregistered")
	}
}

// GetClient retrieves a client by ID
func (cm *ClientManager) GetClient(clientID string) (*ClientConnection, bool) {
	cm.clientsMutex.RLock()
	defer cm.clientsMutex.RUnlock()
	client, ok := cm.clients[clientID]
	return client, ok
}

// GetAllClients returns information about all clients
func (cm *ClientManager) GetAllClients() []protocol.ClientInfo {
	cm.clientsMutex.RLock()
	defer cm.clientsMutex.RUnlock()

	clients := make([]protocol.ClientInfo, 0, len(cm.clients))
	for _, client := range cm.clients {
		client.mutex.RLock()
		info := client.Metadata
		info.LastHeartbeat = client.LastHeartbeat
		info.Active = client.Active
		info.Connected = true
		client.mutex.RUnlock()
		clients = append(clients, info)
	}

	return clients
}

// UpdateHeartbeat updates the last heartbeat time for a client
func (cm *ClientManager) UpdateHeartbeat(clientID string) {
	cm.clientsMutex.RLock()
	client, ok := cm.clients[clientID]
	cm.clientsMutex.RUnlock()

	if ok {
		client.mutex.Lock()
		client.LastHeartbeat = time.Now()
		client.Active = true
		client.mutex.Unlock()
	}
}

// MonitorHeartbeats checks for inactive clients and removes them
func (cm *ClientManager) MonitorHeartbeats() {
	ticker := time.NewTicker(cm.config.KeepAlive.Interval)
	defer ticker.Stop()

	for range ticker.C {
		cm.checkHeartbeats()
	}
}

func (cm *ClientManager) checkHeartbeats() {
	cm.clientsMutex.RLock()
	toRemove := []string{}
	now := time.Now()

	for clientID, client := range cm.clients {
		client.mutex.RLock()
		lastHeartbeat := client.LastHeartbeat
		client.mutex.RUnlock()

		// Mark as inactive if no heartbeat within timeout
		if now.Sub(lastHeartbeat) > cm.config.KeepAlive.Timeout {
			client.mutex.Lock()
			client.Active = false
			client.mutex.Unlock()

			// Remove if no heartbeat within cleanup timeout
			if now.Sub(lastHeartbeat) > cm.config.KeepAlive.Cleanup {
				toRemove = append(toRemove, clientID)
			}
		}
	}
	cm.clientsMutex.RUnlock()

	// Remove inactive clients
	for _, clientID := range toRemove {
		cm.logger.WithField("clientId", clientID).Warn("Removing inactive client")
		cm.UnregisterClient(clientID)
	}
}

// SendMessage sends a message to a client
func (cc *ClientConnection) SendMessage(msg *protocol.Message) error {
	select {
	case cc.sendChan <- msg:
		return nil
	case <-cc.closeChan:
		return websocket.ErrCloseSent
	default:
		// Channel full, drop message
		return websocket.ErrCloseSent
	}
}

// writePump pumps messages from the send channel to the websocket
func (cc *ClientConnection) writePump() {
	ticker := time.NewTicker(54 * time.Second)
	defer func() {
		ticker.Stop()
		cc.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-cc.sendChan:
			cc.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				cc.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			if err := cc.Conn.WriteJSON(message); err != nil {
				return
			}

		case <-ticker.C:
			cc.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := cc.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}

		case <-cc.closeChan:
			return
		}
	}
}

// Close closes the client connection
func (cc *ClientConnection) Close() {
	cc.mutex.Lock()
	defer cc.mutex.Unlock()

	select {
	case <-cc.closeChan:
		// Already closed
		return
	default:
		close(cc.closeChan)
		close(cc.sendChan)
		cc.Conn.Close()
	}
}

