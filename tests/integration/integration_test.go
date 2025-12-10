package integration

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/ramesh-sec/Rinterm/internal/protocol"
	"github.com/ramesh-sec/Rinterm/internal/server"
)

func TestServerStartup(t *testing.T) {
	config := server.DefaultServerConfig()
	srv := server.NewServer(config)

	if srv == nil {
		t.Fatal("Failed to create server")
	}
}

func TestHealthEndpoint(t *testing.T) {
	config := server.DefaultServerConfig()
	srv := server.NewServer(config)

	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()

	srv.GetRouter().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if response["status"] != "ok" {
		t.Errorf("Expected status 'ok', got '%v'", response["status"])
	}
}

func TestClientsEndpoint(t *testing.T) {
	config := server.DefaultServerConfig()
	srv := server.NewServer(config)

	req := httptest.NewRequest("GET", "/api/clients", nil)
	w := httptest.NewRecorder()

	srv.GetRouter().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if _, ok := response["clients"]; !ok {
		t.Error("Response should contain 'clients' field")
	}

	if _, ok := response["count"]; !ok {
		t.Error("Response should contain 'count' field")
	}
}

func TestClientRegistrationFlow(t *testing.T) {
	config := server.DefaultServerConfig()
	config.Token = "test-token"
	srv := server.NewServer(config)

	// Create test server
	ts := httptest.NewServer(srv.GetRouter())
	defer ts.Close()

	// Convert http:// to ws://
	wsURL := "ws" + strings.TrimPrefix(ts.URL, "http") + "/ws/register"

	// Connect via WebSocket
	dialer := websocket.Dialer{
		HandshakeTimeout: 5 * time.Second,
	}

	conn, _, err := dialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	// Send registration message
	regMsg := protocol.NewMessage(protocol.MsgTypeRegister, protocol.RegisterData{
		Hostname: "test-client",
		IP:       "127.0.0.1",
		OS:       "Test OS",
		Arch:     "amd64",
		Token:    "test-token",
	})

	if err := conn.WriteJSON(regMsg); err != nil {
		t.Fatalf("Failed to send registration: %v", err)
	}

	// Read acknowledgment
	var ackMsg protocol.Message
	if err := conn.ReadJSON(&ackMsg); err != nil {
		t.Fatalf("Failed to read ack: %v", err)
	}

	if ackMsg.Type != protocol.MsgTypeRegisterAck {
		t.Errorf("Expected REGISTER_ACK, got %s", ackMsg.Type)
	}

	// Parse ack data
	ackBytes, _ := json.Marshal(ackMsg.Data)
	var ackData protocol.RegisterAckData
	if err := json.Unmarshal(ackBytes, &ackData); err != nil {
		t.Fatalf("Failed to parse ack data: %v", err)
	}

	if ackData.Status != "success" {
		t.Errorf("Expected success status, got %s", ackData.Status)
	}

	if ackData.ClientID == "" {
		t.Error("Client ID should not be empty")
	}
}

func TestInvalidTokenRegistration(t *testing.T) {
	config := server.DefaultServerConfig()
	config.Token = "correct-token"
	srv := server.NewServer(config)

	ts := httptest.NewServer(srv.GetRouter())
	defer ts.Close()

	wsURL := "ws" + strings.TrimPrefix(ts.URL, "http") + "/ws/register"

	dialer := websocket.Dialer{
		HandshakeTimeout: 5 * time.Second,
	}

	conn, _, err := dialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	// Send registration with wrong token
	regMsg := protocol.NewMessage(protocol.MsgTypeRegister, protocol.RegisterData{
		Hostname: "test-client",
		IP:       "127.0.0.1",
		OS:       "Test OS",
		Arch:     "amd64",
		Token:    "wrong-token",
	})

	if err := conn.WriteJSON(regMsg); err != nil {
		t.Fatalf("Failed to send registration: %v", err)
	}

	// Read acknowledgment
	var ackMsg protocol.Message
	if err := conn.ReadJSON(&ackMsg); err != nil {
		t.Fatalf("Failed to read ack: %v", err)
	}

	// Parse ack data
	ackBytes, _ := json.Marshal(ackMsg.Data)
	var ackData protocol.RegisterAckData
	if err := json.Unmarshal(ackBytes, &ackData); err != nil {
		t.Fatalf("Failed to parse ack data: %v", err)
	}

	if ackData.Status == "success" {
		t.Error("Registration should fail with wrong token")
	}
}

func TestMessageSerialization(t *testing.T) {
	msg := protocol.NewMessage(protocol.MsgTypeHeartbeat, protocol.HeartbeatData{
		ClientID:  "test-123",
		Timestamp: time.Now(),
	})

	// Serialize
	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("Failed to marshal message: %v", err)
	}

	// Deserialize
	var decoded protocol.Message
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Failed to unmarshal message: %v", err)
	}

	if decoded.Type != protocol.MsgTypeHeartbeat {
		t.Errorf("Expected type %s, got %s", protocol.MsgTypeHeartbeat, decoded.Type)
	}
}

