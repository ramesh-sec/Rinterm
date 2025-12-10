// Author: Ramesh Reddy <rameshreddybalireddy@gmail.com>

package server

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
	"github.com/ramesh-sec/Rinterm/internal/protocol"
	"github.com/sirupsen/logrus"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins in development
	},
}

// Server represents the main server
type Server struct {
	clientManager  *ClientManager
	sessionManager *SessionManager
	config         *ServerConfig
	logger         *logrus.Logger
	router         *mux.Router
}

// NewServer creates a new server instance
func NewServer(config *ServerConfig) *Server {
	logger := logrus.New()
	logger.SetFormatter(&logrus.JSONFormatter{})
	logger.SetLevel(logrus.InfoLevel)

	clientManager := NewClientManager(config, logger)
	sessionManager := NewSessionManager(clientManager, config, logger)

	server := &Server{
		clientManager:  clientManager,
		sessionManager: sessionManager,
		config:         config,
		logger:         logger,
		router:         mux.NewRouter(),
	}

	server.setupRoutes()

	return server
}

// setupRoutes configures HTTP routes
func (s *Server) setupRoutes() {
	// API routes
	s.router.HandleFunc("/api/clients", s.handleGetClients).Methods("GET")
	s.router.HandleFunc("/health", s.handleHealth).Methods("GET")

	// WebSocket routes
	s.router.HandleFunc("/ws/register", s.handleClientRegister)
	s.router.HandleFunc("/ws/terminal/{clientId}", s.handleTerminalSession)

	// Static files and UI
	s.router.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))
	s.router.HandleFunc("/terminal", s.handleTerminalPage).Methods("GET")
	s.router.HandleFunc("/", s.handleIndex).Methods("GET")
}

// handleGetClients returns list of active clients
func (s *Server) handleGetClients(w http.ResponseWriter, r *http.Request) {
	clients := s.clientManager.GetAllClients()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"clients": clients,
		"count":   len(clients),
	})
}

// handleHealth returns server health status
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "ok",
		"version": "1.0.0",
	})
}

// handleClientRegister handles client registration WebSocket
func (s *Server) handleClientRegister(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		s.logger.WithError(err).Error("Failed to upgrade connection")
		return
	}

	// Read registration message
	var msg protocol.Message
	if err := conn.ReadJSON(&msg); err != nil {
		s.logger.WithError(err).Error("Failed to read registration message")
		conn.Close()
		return
	}

	if msg.Type != protocol.MsgTypeRegister {
		s.logger.Error("Expected REGISTER message")
		conn.Close()
		return
	}

	// Parse registration data
	regDataBytes, _ := json.Marshal(msg.Data)
	var regData protocol.RegisterData
	if err := json.Unmarshal(regDataBytes, &regData); err != nil {
		s.logger.WithError(err).Error("Failed to parse registration data")
		conn.Close()
		return
	}

	// Validate token
	if regData.Token != s.config.Token {
		s.logger.Error("Invalid registration token")
		ackMsg := protocol.NewMessage(protocol.MsgTypeRegisterAck, protocol.RegisterAckData{
			Status:  "error",
			Message: "Invalid token",
		})
		conn.WriteJSON(ackMsg)
		conn.Close()
		return
	}

	// Generate client ID
	clientID := uuid.New().String()

	// Create client metadata
	metadata := protocol.ClientInfo{
		ID:           clientID,
		Hostname:     regData.Hostname,
		IP:           regData.IP,
		OS:           regData.OS,
		Arch:         regData.Arch,
		RegisteredAt: msg.Timestamp,
		Metadata:     regData.Metadata,
	}

	// Register client
	client := s.clientManager.RegisterClient(clientID, conn, metadata)

	// Send acknowledgment
	ackMsg := protocol.NewMessage(protocol.MsgTypeRegisterAck, protocol.RegisterAckData{
		ClientID: clientID,
		Status:   "success",
		Message:  "Registration successful",
	})
	client.SendMessage(ackMsg)

	// Start handling client messages
	s.handleClientMessages(client)
}

// handleClientMessages processes messages from a client
func (s *Server) handleClientMessages(client *ClientConnection) {
	defer func() {
		s.clientManager.UnregisterClient(client.ID)
	}()

	for {
		var msg protocol.Message
		if err := client.Conn.ReadJSON(&msg); err != nil {
			s.logger.WithFields(logrus.Fields{
				"clientId": client.ID,
				"error":    err.Error(),
			}).Warn("Error reading message from client")
			break
		}

		switch msg.Type {
		case protocol.MsgTypeHeartbeat:
			s.clientManager.UpdateHeartbeat(client.ID)
			// Send ping response
			pongMsg := protocol.NewMessage(protocol.MsgTypePing, nil)
			client.SendMessage(pongMsg)

		case protocol.MsgTypeTerminalOutput:
			// Parse output data
			outputBytes, _ := json.Marshal(msg.Data)
			var outputData protocol.TerminalOutputData
			if err := json.Unmarshal(outputBytes, &outputData); err != nil {
				s.logger.WithError(err).Error("Failed to parse terminal output")
				continue
			}
			s.sessionManager.ForwardToWeb(outputData.SessionID, outputData.Data)

		case protocol.MsgTypeReady:
			// Terminal is ready on client side
			s.logger.WithField("clientId", client.ID).Info("Client terminal ready")

		case protocol.MsgTypeError:
			s.logger.WithFields(logrus.Fields{
				"clientId": client.ID,
				"error":    msg.Data,
			}).Error("Client reported error")

		default:
			s.logger.WithFields(logrus.Fields{
				"clientId": client.ID,
				"type":     msg.Type,
			}).Warn("Unknown message type from client")
		}
	}
}

// handleTerminalSession handles terminal session WebSocket from web UI
func (s *Server) handleTerminalSession(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	clientID := vars["clientId"]

	// Get username and password from query parameters
	username := r.URL.Query().Get("username")
	password := r.URL.Query().Get("password")

	// Check if client exists
	_, ok := s.clientManager.GetClient(clientID)
	if !ok {
		http.Error(w, "Client not found", http.StatusNotFound)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		s.logger.WithError(err).Error("Failed to upgrade connection")
		return
	}

	// Create terminal session with default size and credentials
	session, err := s.sessionManager.CreateSession(clientID, conn, 24, 80, username, password)
	if err != nil {
		s.logger.WithError(err).Error("Failed to create session")
		conn.Close()
		return
	}

	// Handle web UI messages
	s.handleWebMessages(session)
}

// handleWebMessages processes messages from web UI
func (s *Server) handleWebMessages(session *TerminalSession) {
	defer func() {
		s.sessionManager.CloseSession(session.ID)
	}()

	for {
		var msg protocol.Message
		if err := session.WebConn.ReadJSON(&msg); err != nil {
			s.logger.WithFields(logrus.Fields{
				"sessionId": session.ID,
				"error":     err.Error(),
			}).Warn("Error reading message from web UI")
			break
		}

		switch msg.Type {
		case protocol.MsgTypeTerminalInput:
			// Parse input data
			inputBytes, _ := json.Marshal(msg.Data)
			var inputData protocol.TerminalInputData
			if err := json.Unmarshal(inputBytes, &inputData); err != nil {
				s.logger.WithError(err).Error("Failed to parse terminal input")
				continue
			}
			s.sessionManager.ForwardToClient(session.ID, inputData.Data)

		case protocol.MsgTypeTerminalResize:
			// Parse resize data
			resizeBytes, _ := json.Marshal(msg.Data)
			var resizeData protocol.TerminalResizeData
			if err := json.Unmarshal(resizeBytes, &resizeData); err != nil {
				s.logger.WithError(err).Error("Failed to parse resize data")
				continue
			}
			s.sessionManager.ResizeTerminal(session.ID, resizeData.Rows, resizeData.Cols)

		default:
			s.logger.WithFields(logrus.Fields{
				"sessionId": session.ID,
				"type":      msg.Type,
			}).Warn("Unknown message type from web UI")
		}
	}
}

// handleIndex serves the main page
func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "web/index.html")
}

// handleTerminalPage serves the terminal page
func (s *Server) handleTerminalPage(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "web/terminal.html")
}

// Start starts the server
func (s *Server) Start() error {
	// Start background tasks
	go s.clientManager.MonitorHeartbeats()
	go s.sessionManager.CleanupIdleSessions()

	addr := s.config.Host + ":" + strconv.Itoa(s.config.Port)
	
	s.logger.WithFields(logrus.Fields{
		"host": s.config.Host,
		"port": s.config.Port,
		"os":   runtime.GOOS,
		"arch": runtime.GOARCH,
	}).Info("Server starting")

	if s.config.TLS.Enabled {
		return http.ListenAndServeTLS(addr, s.config.TLS.CertFile, s.config.TLS.KeyFile, s.router)
	}

	return http.ListenAndServe(addr, s.router)
}

// GetRouter returns the router (useful for testing)
func (s *Server) GetRouter() *mux.Router {
	return s.router
}

// Shutdown gracefully shuts down the server
func (s *Server) Shutdown() {
	s.logger.Info("Shutting down server")
	// Close all clients and sessions
	for _, client := range s.clientManager.clients {
		client.Close()
	}
	for _, session := range s.sessionManager.sessions {
		session.Close()
	}
}

// GetWebRoot returns the web root directory
func GetWebRoot() string {
	// Try to find web directory relative to executable
	if _, err := os.Stat("web"); err == nil {
		return "web"
	}

	// Try relative to current file
	_, filename, _, _ := runtime.Caller(0)
	webRoot := filepath.Join(filepath.Dir(filename), "../../web")
	if _, err := os.Stat(webRoot); err == nil {
		return webRoot
	}

	return "web"
}

