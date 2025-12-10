# Interactive Terminal Streaming System - Design Document

## 1. Overview

A distributed system that enables remote terminal access to Ubuntu machines through a central server with a web-based UI. Clients register with the server, maintain persistent connections, and stream terminal I/O on demand.

## 2. Technology Stack

### Server & Client: **Golang**
**Rationale:**
- ✅ Excellent concurrency model (goroutines) for handling multiple clients
- ✅ Strong websocket libraries (gorilla/websocket)
- ✅ Cross-platform PTY support (creack/pty)
- ✅ Built-in HTTP server with production-grade performance
- ✅ Static binary deployment (no runtime dependencies)
- ✅ Robust error handling and type safety
- ✅ Excellent standard library for networking

### Web UI: **HTML/JavaScript + xterm.js**
**Rationale:**
- ✅ xterm.js is the industry standard for web-based terminals
- ✅ Full terminal emulation (colors, cursor positioning, etc.)
- ✅ Excellent documentation and active maintenance
- ✅ Used by VS Code, Jupyter, etc.

### Key Libraries:
```
Server/Client:
- gorilla/websocket: WebSocket protocol
- creack/pty: PTY (pseudo-terminal) management
- gorilla/mux: HTTP routing
- google/uuid: Client identification

Frontend:
- xterm.js: Terminal emulation
- xterm-addon-fit: Auto-resize terminal
- xterm-addon-web-links: Clickable URLs
```

## 3. System Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                         Web Browser                          │
│  ┌────────────────────────────────────────────────────────┐ │
│  │              Web UI (HTML + xterm.js)                  │ │
│  │  - Client list view                                    │ │
│  │  - Interactive terminal view                           │ │
│  └─────────────────┬──────────────────────────────────────┘ │
└────────────────────┼────────────────────────────────────────┘
                     │ WebSocket (HTTPS)
                     │
┌────────────────────▼────────────────────────────────────────┐
│                      Central Server (Go)                     │
│  ┌────────────────────────────────────────────────────────┐ │
│  │           Client Registry & Manager                    │ │
│  │  - Active clients map                                  │ │
│  │  - Keep-alive monitoring                               │ │
│  │  - Session management                                  │ │
│  └────────────────────────────────────────────────────────┘ │
│  ┌────────────────────────────────────────────────────────┐ │
│  │              WebSocket Router                          │ │
│  │  - /ws/register (client registration)                  │ │
│  │  - /ws/client/:id (UI to client proxy)                │ │
│  └────────────────────────────────────────────────────────┘ │
│  ┌────────────────────────────────────────────────────────┐ │
│  │                HTTP API                                │ │
│  │  - GET /api/clients (list available clients)           │ │
│  │  - GET / (serve web UI)                                │ │
│  └────────────────────────────────────────────────────────┘ │
└────────────────────┬────────────────────────────────────────┘
                     │ WebSocket (TLS)
          ┌──────────┼──────────┬──────────────┐
          │          │          │              │
┌─────────▼───┐ ┌────▼─────┐ ┌─▼─────────┐ ┌──▼──────────┐
│  Client 1   │ │ Client 2 │ │ Client 3  │ │  Client N   │
│  (Ubuntu)   │ │ (Ubuntu) │ │ (Ubuntu)  │ │  (Ubuntu)   │
│             │ │          │ │           │ │             │
│  ┌────────┐ │ │┌────────┐│ │┌─────────┐│ │┌───────────┐│
│  │  PTY   │ │ ││  PTY   ││ ││   PTY   ││ ││    PTY    ││
│  │ /bin/sh│ │ ││/bin/sh ││ ││ /bin/sh ││ ││  /bin/sh  ││
│  └────────┘ │ │└────────┘│ │└─────────┘│ │└───────────┘│
└─────────────┘ └──────────┘ └───────────┘ └─────────────┘
```

## 4. Component Design

### 4.1 Client (Go Agent)

**Purpose:** Runs on each Ubuntu machine to provide terminal access

**Responsibilities:**
1. Register with central server
2. Maintain websocket connection
3. Send periodic keep-alive messages
4. Spawn PTY on server request
5. Stream terminal I/O bidirectionally
6. Handle reconnection on network failures

**Key Components:**

```go
type Client struct {
    ID            string        // Unique client identifier (UUID)
    Hostname      string        // Machine hostname
    IPAddress     string        // Client IP address
    ServerURL     string        // Central server URL
    Conn          *websocket.Conn
    PTY           *os.File      // Active PTY file descriptor
    Metadata      map[string]string // OS info, version, etc.
}
```

**State Machine:**
```
[Disconnected] → [Connecting] → [Registered] → [Ready]
                      ↓              ↓            ↓
                 [Failed]       [Failed]     [Streaming]
                      ↓              ↓            ↓
                 [Retry]        [Retry]      [Ready]
```

**Message Types (Client → Server):**
- `REGISTER`: Initial registration with metadata
- `HEARTBEAT`: Keep-alive ping
- `TERMINAL_OUTPUT`: Terminal output data
- `TERMINAL_RESIZE`: Terminal size change
- `ERROR`: Error notification

**Message Types (Server → Client):**
- `REGISTER_ACK`: Registration confirmation
- `START_TERMINAL`: Request to spawn PTY
- `TERMINAL_INPUT`: Terminal input data
- `TERMINAL_RESIZE`: Resize request
- `STOP_TERMINAL`: Close PTY
- `PING`: Keep-alive check

### 4.2 Central Server (Go)

**Purpose:** Coordinate clients and serve web UI

**Responsibilities:**
1. Accept client registrations
2. Monitor client health (keep-alive)
3. Maintain active client registry
4. Proxy terminal sessions between UI and clients
5. Serve web UI and static assets
6. Provide REST API for client listing

**Key Components:**

```go
type Server struct {
    clients       map[string]*ClientConnection  // clientID → connection
    clientsMutex  sync.RWMutex                  // Thread-safe access
    sessions      map[string]*TerminalSession   // sessionID → session
    sessionsMutex sync.RWMutex
}

type ClientConnection struct {
    ID              string
    Conn            *websocket.Conn
    LastHeartbeat   time.Time
    Metadata        ClientMetadata
    Active          bool
}

type TerminalSession struct {
    ID              string
    ClientID        string
    WebSocketConn   *websocket.Conn  // To web UI
    ClientConn      *websocket.Conn  // To client
    StartTime       time.Time
    Active          bool
}
```

**HTTP Endpoints:**
- `GET /` - Serve web UI
- `GET /api/clients` - List active clients (JSON)
- `GET /ws/register` - WebSocket endpoint for client registration
- `GET /ws/terminal/:clientId` - WebSocket endpoint for terminal session

**Keep-Alive Monitoring:**
- Clients send heartbeat every 5 seconds
- Server checks for heartbeats every 10 seconds
- Client marked inactive if no heartbeat for 15 seconds
- Inactive clients removed after 30 seconds

### 4.3 Web UI

**Purpose:** User interface for client management and terminal access

**Pages:**

**1. Dashboard (index.html)**
```
┌─────────────────────────────────────────────┐
│  Interactive Terminal Control Panel         │
├─────────────────────────────────────────────┤
│  Active Clients: 12                         │
│                                             │
│  ┌─────────────────────────────────────┐   │
│  │ Search: [_________________]  [🔍]   │   │
│  └─────────────────────────────────────┘   │
│                                             │
│  ┌─────────────────────────────────────┐   │
│  │ ● Client-1  (192.168.1.10)          │   │
│  │   Ubuntu 22.04  |  Last seen: 2s    │   │
│  │   [Connect] [Details]               │   │
│  ├─────────────────────────────────────┤   │
│  │ ● Client-2  (192.168.1.11)          │   │
│  │   Ubuntu 20.04  |  Last seen: 1s    │   │
│  │   [Connect] [Details]               │   │
│  └─────────────────────────────────────┘   │
└─────────────────────────────────────────────┘
```

**2. Terminal View (terminal.html)**
```
┌─────────────────────────────────────────────┐
│  Terminal - Client-1 (192.168.1.10)        │
│  [Disconnect] [Clear] [Resize]              │
├─────────────────────────────────────────────┤
│  user@client-1:~$ ls -la                   │
│  total 48                                   │
│  drwxr-xr-x 5 user user 4096 Oct 30 10:00  │
│  -rw-r--r-- 1 user user  220 Oct 30 09:00  │
│  user@client-1:~$ █                         │
│                                             │
│                                             │
└─────────────────────────────────────────────┘
```

**Key JavaScript Components:**
- `clientManager.js`: Fetch and display client list
- `terminal.js`: xterm.js integration and WebSocket handling
- `websocket.js`: WebSocket connection management

## 5. Communication Protocol

### 5.1 Message Format (JSON)

All WebSocket messages use JSON format:

```json
{
  "type": "MESSAGE_TYPE",
  "data": {
    "key": "value"
  },
  "timestamp": "2025-10-30T10:00:00Z"
}
```

### 5.2 Registration Flow

```
Client                          Server
  │                               │
  │─────── REGISTER ─────────────>│
  │  {                            │
  │    type: "REGISTER",          │
  │    data: {                    │
  │      hostname: "client-1",    │
  │      ip: "192.168.1.10",      │
  │      os: "Ubuntu 22.04"       │
  │    }                          │
  │  }                            │
  │                               │
  │<────── REGISTER_ACK ──────────│
  │  {                            │
  │    type: "REGISTER_ACK",      │
  │    data: {                    │
  │      clientId: "uuid-123",    │
  │      status: "success"        │
  │    }                          │
  │  }                            │
  │                               │
  │─────── HEARTBEAT ────────────>│ (every 5s)
  │<────── PING ──────────────────│ (every 10s)
  │─────── HEARTBEAT ────────────>│
```

### 5.3 Terminal Session Flow

```
Web UI              Server                Client
  │                   │                     │
  │── Connect ───────>│                     │
  │                   │── START_TERMINAL ──>│
  │                   │                     │ (spawn PTY)
  │                   │<─── READY ──────────│
  │<── Connected ─────│                     │
  │                   │                     │
  │── Input ─────────>│── TERMINAL_INPUT ──>│
  │                   │                     │ (write to PTY)
  │                   │<─ TERMINAL_OUTPUT ──│
  │<── Output ────────│                     │ (read from PTY)
  │                   │                     │
  │── Disconnect ────>│── STOP_TERMINAL ───>│
  │                   │                     │ (close PTY)
```

## 6. Security Considerations

### 6.1 Authentication & Authorization

**Phase 1 (MVP):**
- Token-based authentication for clients
- Each client has a pre-shared registration token
- Server validates token during registration

**Phase 2 (Production):**
- TLS/HTTPS for all connections
- Client certificates (mTLS)
- JWT tokens for web UI sessions
- Role-based access control (RBAC)
- Audit logging

### 6.2 Network Security

```yaml
Connections:
  Client → Server:
    - WSS (WebSocket Secure)
    - Client certificate validation
    - Token authentication
  
  Browser → Server:
    - HTTPS only
    - Session-based authentication
    - CSRF protection

Firewall Rules:
  - Server listens on specific port (e.g., 8443)
  - Clients can only connect to server
  - Web UI requires authentication
```

### 6.3 Command Restrictions (Optional)

For highly secure environments:
- Whitelist allowed commands
- Log all executed commands
- Require approval for dangerous commands (rm, dd, etc.)
- Read-only mode option

## 7. Scalability & Performance

### 7.1 Performance Targets

```yaml
Metrics:
  - Max concurrent clients: 1000+
  - Max concurrent terminal sessions: 100
  - Latency: < 100ms for terminal I/O
  - Heartbeat interval: 5s
  - Reconnection time: < 2s
```

### 7.2 Scaling Strategies

**Vertical Scaling:**
- Golang's goroutines are lightweight (2KB stack)
- Can handle 10K+ concurrent connections on single server

**Horizontal Scaling (Future):**
- Multiple server instances behind load balancer
- Redis for shared session state
- Sticky sessions for WebSocket connections

### 7.3 Resource Management

```go
// Rate limiting
- Max 10 terminal sessions per client
- Max 1MB/s terminal output per session
- Automatic cleanup of idle sessions (> 1 hour)

// Connection pooling
- Reuse WebSocket connections
- Graceful shutdown with connection draining
```

## 8. Error Handling & Resilience

### 8.1 Client Reconnection

```
┌─────────────────────────────────────┐
│ Connection Lost                     │
│   ↓                                 │
│ Wait: 1s → Retry                    │
│   ↓ (fail)                          │
│ Wait: 2s → Retry                    │
│   ↓ (fail)                          │
│ Wait: 4s → Retry                    │
│   ↓ (fail)                          │
│ Wait: 8s → Retry                    │
│   ↓ (max: 16s)                      │
│ Exponential backoff up to 5 minutes│
└─────────────────────────────────────┘
```

### 8.2 Session Recovery

- Terminal sessions persist on server for 5 minutes after disconnect
- Client can reconnect to existing session
- Buffer last 1000 lines of output for recovery

### 8.3 Graceful Degradation

- If PTY spawn fails, show error in UI
- If client disconnects mid-session, notify user
- Automatic cleanup of zombie sessions

## 9. Testing Strategy

### 9.1 Unit Tests

```yaml
Client:
  - Message serialization/deserialization
  - PTY creation and cleanup
  - Reconnection logic
  - Keep-alive mechanism

Server:
  - Client registration and deregistration
  - Session management
  - WebSocket routing
  - API endpoints
```

### 9.2 Integration Tests

```yaml
End-to-End:
  - Client registration flow
  - Terminal session creation
  - Bidirectional I/O streaming
  - Keep-alive and timeout handling
  - Reconnection scenarios
```

### 9.3 Load Tests

```yaml
Tools: vegeta, k6, or custom Go load tester

Scenarios:
  - 1000 clients registering simultaneously
  - 100 concurrent terminal sessions
  - Network disruption and recovery
  - Memory leak detection (long-running)
```

## 10. Deployment Architecture

### 10.1 Directory Structure

```
Rinterm/
├── cmd/
│   ├── server/
│   │   └── main.go           # Server entry point
│   └── client/
│       └── main.go           # Client entry point
├── internal/
│   ├── server/
│   │   ├── client_manager.go
│   │   ├── session_manager.go
│   │   ├── handlers.go
│   │   └── websocket.go
│   ├── client/
│   │   ├── registration.go
│   │   ├── terminal.go
│   │   └── heartbeat.go
│   └── protocol/
│       └── messages.go       # Shared message types
├── web/
│   ├── static/
│   │   ├── css/
│   │   ├── js/
│   │   │   ├── clientManager.js
│   │   │   ├── terminal.js
│   │   │   └── websocket.js
│   │   └── lib/              # xterm.js, etc.
│   ├── index.html
│   └── terminal.html
├── config/
│   ├── server.yaml           # Server configuration
│   └── client.yaml           # Client configuration
├── scripts/
│   ├── install-client.sh     # Client installation script
│   └── systemd/
│       └── terminal-client.service
├── tests/
│   ├── unit/
│   ├── integration/
│   └── load/
├── go.mod
├── go.sum
├── Makefile
├── README.md
├── design.md                 # This file
└── LICENSE
```

### 10.2 Build & Deployment

```bash
# Build
make build-server   # Builds server binary
make build-client   # Builds client binary

# Run locally
make run-server     # Start server on localhost:8080
make run-client     # Start client (connects to localhost)

# Deploy
make docker-build   # Build Docker images
make deploy-k8s     # Deploy to Kubernetes (optional)

# Test
make test           # Run all tests
make test-integration
make test-load
```

### 10.3 Configuration

**Server Config (server.yaml):**
```yaml
server:
  host: "0.0.0.0"
  port: 8443
  tls:
    enabled: true
    cert: "/path/to/cert.pem"
    key: "/path/to/key.pem"
  
  keepalive:
    interval: 10s
    timeout: 15s
    cleanup: 30s

  sessions:
    max_per_client: 10
    idle_timeout: 1h
    buffer_size: 1000

  limits:
    max_clients: 1000
    max_sessions: 100
    max_output_rate: 1MB/s
```

**Client Config (client.yaml):**
```yaml
client:
  server_url: "wss://server.example.com:8443"
  registration_token: "your-secret-token"
  
  heartbeat:
    interval: 5s
    timeout: 10s
  
  reconnection:
    initial_delay: 1s
    max_delay: 5m
    multiplier: 2.0
  
  terminal:
    shell: "/bin/bash"
    default_size:
      rows: 24
      cols: 80
```

## 11. Monitoring & Observability

### 11.1 Metrics (Prometheus format)

```yaml
Server Metrics:
  - active_clients_total
  - active_sessions_total
  - registration_requests_total
  - terminal_bytes_received_total
  - terminal_bytes_sent_total
  - session_duration_seconds
  - websocket_errors_total

Client Metrics:
  - connection_status (up/down)
  - heartbeat_failures_total
  - reconnection_attempts_total
  - pty_spawn_failures_total
```

### 11.2 Logging

```yaml
Structured Logging (JSON):
  Fields:
    - timestamp
    - level (debug, info, warn, error)
    - component (server, client)
    - client_id
    - session_id
    - message
    - error (if applicable)

Log Levels:
  - DEBUG: Protocol messages, heartbeats
  - INFO: Registration, session start/end
  - WARN: Reconnection attempts, timeouts
  - ERROR: Connection failures, PTY errors
```

### 11.3 Health Checks

```yaml
Endpoints:
  GET /health:
    Response: { "status": "ok", "uptime": "24h" }
  
  GET /metrics:
    Response: Prometheus format metrics

Kubernetes Probes:
  liveness: /health
  readiness: /health?ready=true
```

## 12. Development Phases

### Phase 1: MVP (Week 1-2)
- [x] Design document
- [ ] Basic client registration
- [ ] Basic server with client registry
- [ ] Keep-alive mechanism
- [ ] Simple web UI (client list)
- [ ] Single terminal session support
- [ ] Unit tests

### Phase 2: Core Features (Week 3-4)
- [ ] Multiple concurrent sessions
- [ ] xterm.js integration
- [ ] Terminal resizing
- [ ] Session recovery on reconnect
- [ ] Integration tests
- [ ] Configuration files

### Phase 3: Production Readiness (Week 5-6)
- [ ] TLS/HTTPS support
- [ ] Authentication & authorization
- [ ] Comprehensive error handling
- [ ] Load testing
- [ ] Documentation
- [ ] Installation scripts
- [ ] systemd service files

### Phase 4: Advanced Features (Future)
- [ ] Command history
- [ ] File upload/download
- [ ] Multi-user support
- [ ] Audit logging
- [ ] Terminal recording
- [ ] Horizontal scaling

## 13. Success Criteria

```yaml
Functional:
  ✓ Clients can register and appear in UI
  ✓ Clicking client opens interactive terminal
  ✓ Terminal supports full shell features (colors, cursor, etc.)
  ✓ Sessions survive temporary network disruptions
  ✓ Inactive clients are automatically removed

Performance:
  ✓ Support 100+ concurrent clients
  ✓ Terminal latency < 100ms
  ✓ Reconnection time < 2s

Reliability:
  ✓ 99.9% uptime
  ✓ Graceful handling of all error cases
  ✓ No memory leaks in 24h stress test

Security:
  ✓ All connections encrypted (TLS)
  ✓ Authentication required
  ✓ No unauthorized access possible
```

## 14. Risks & Mitigations

| Risk | Impact | Mitigation |
|------|--------|------------|
| Network instability | Session drops | Implement robust reconnection with backoff |
| PTY resource exhaustion | Client crash | Limit concurrent sessions, cleanup timeouts |
| WebSocket connection leaks | Server memory leak | Proper cleanup, connection timeouts |
| Client impersonation | Security breach | Token auth, client certificates |
| Terminal output flooding | Bandwidth exhaustion | Rate limiting, output buffering |
| Zombie sessions | Resource waste | Idle timeout, automatic cleanup |

## 15. Future Enhancements

1. **Multi-user collaboration**: Multiple users viewing same terminal
2. **Terminal recording**: Record sessions for playback
3. **File transfer**: Built-in SCP/SFTP support
4. **Command palette**: Quick access to common commands
5. **Kubernetes integration**: Deploy as K8s DaemonSet
6. **Plugin system**: Extensible architecture
7. **Mobile app**: iOS/Android clients
8. **AI assistant**: Command suggestions, error explanations

---

## Appendix A: Dependencies

```go
// go.mod
module github.com/ramesh-sec/Rinterm

go 1.21

require (
    github.com/gorilla/websocket v1.5.1
    github.com/gorilla/mux v1.8.1
    github.com/creack/pty v1.1.21
    github.com/google/uuid v1.5.0
    gopkg.in/yaml.v3 v3.0.1
    github.com/prometheus/client_golang v1.18.0
    github.com/sirupsen/logrus v1.9.3
)
```

## Appendix B: Example Usage

```bash
# Start server
$ ./server -config config/server.yaml
INFO[2025-10-30 10:00:00] Server starting on :8443

# Start client on Ubuntu machine 1
$ ./client -config config/client.yaml
INFO[2025-10-30 10:00:05] Connecting to wss://server.example.com:8443
INFO[2025-10-30 10:00:05] Registered with ID: abc123

# Access web UI
$ open https://server.example.com:8443
# Click on client → Interactive terminal opens
```

---

**Document Version:** 1.0  
**Last Updated:** October 30, 2025  
**Status:** Draft - Pending Approval

