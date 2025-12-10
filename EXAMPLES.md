# Usage Examples

Practical examples for deploying and using the Interactive Terminal System.

---

## Example 1: Local Development Testing

Perfect for testing and development on your local machine.

### Quick Start

```bash
# Terminal 1: Start server
cd Rinterm
make build
./bin/server

# Terminal 2: Start client
./bin/client

# Terminal 3: Open browser
open http://localhost:8443
```

### What You'll See

1. Server starts on `http://localhost:8443`
2. Client registers automatically
3. Open browser → See client in dashboard
4. Click "Connect to Terminal" → Interactive terminal opens

### Custom Configuration

```bash
# Server with custom port
./bin/server -port 9000

# Client with custom shell
./bin/client -shell /bin/zsh
```

---

## Example 2: Production Deployment

Complete production setup with TLS, systemd services, and security best practices.

### Prerequisites

- Ubuntu/Debian server
- Domain name (for TLS certificates)
- Root or sudo access

### Step 1: Generate Secure Token

```bash
# Generate a strong 256-bit token
TOKEN=$(openssl rand -hex 32)
echo "Token: $TOKEN"  # Save this securely!
```

### Step 2: Server Setup

#### Build and Install Server

```bash
# Clone repository
git clone https://github.com/ramesh-sec/Rinterm.git
cd Rinterm
make build

# Move to system location
sudo mv bin/server /usr/local/bin/terminal-server
sudo chmod +x /usr/local/bin/terminal-server
```

#### Get TLS Certificates (Let's Encrypt)

```bash
# Install certbot
sudo apt-get update
sudo apt-get install certbot

# Get certificate
sudo certbot certonly --standalone -d terminal.example.com

# Certificates will be at:
# /etc/letsencrypt/live/terminal.example.com/fullchain.pem
# /etc/letsencrypt/live/terminal.example.com/privkey.pem
```

#### Create Systemd Service for Server

```bash
sudo nano /etc/systemd/system/terminal-server.service
```

Add the following:

```ini
[Unit]
Description=Interactive Terminal Server
After=network.target

[Service]
Type=simple
User=root
Restart=always
RestartSec=5s

ExecStart=/usr/local/bin/terminal-server \
  -host 0.0.0.0 \
  -port 8443 \
  -token YOUR_SECURE_TOKEN_HERE \
  -tls \
  -tls-cert /etc/letsencrypt/live/terminal.example.com/fullchain.pem \
  -tls-key /etc/letsencrypt/live/terminal.example.com/privkey.pem

StandardOutput=journal
StandardError=journal

[Install]
WantedBy=multi-user.target
```

#### Enable and Start Server

```bash
sudo systemctl daemon-reload
sudo systemctl enable terminal-server
sudo systemctl start terminal-server
sudo systemctl status terminal-server
```

### Step 3: Client Setup (On Each Ubuntu Machine)

#### Build and Install Client

```bash
# Clone repository
git clone https://github.com/ramesh-sec/Rinterm.git
cd Rinterm
make build

# Move to system location
sudo mv bin/client /usr/local/bin/terminal-client
sudo chmod +x /usr/local/bin/terminal-client
```

#### Install as Systemd Service

```bash
# Use the provided installation script
sudo ./scripts/install-client.sh
```

Or manually create the service:

```bash
sudo nano /etc/systemd/system/terminal-client.service
```

```ini
[Unit]
Description=Interactive Terminal Client
After=network.target

[Service]
Type=simple
User=root
Restart=always
RestartSec=5s

ExecStart=/usr/local/bin/terminal-client \
  -server wss://terminal.example.com:8443 \
  -token YOUR_SECURE_TOKEN_HERE \
  -shell /bin/bash

StandardOutput=journal
StandardError=journal

[Install]
WantedBy=multi-user.target
```

#### Enable and Start Client

```bash
sudo systemctl daemon-reload
sudo systemctl enable terminal-client
sudo systemctl start terminal-client
sudo systemctl status terminal-client
```

### Step 4: Firewall Configuration

```bash
# Ubuntu/Debian (UFW)
sudo ufw allow 8443/tcp
sudo ufw enable

# CentOS/RHEL (firewalld)
sudo firewall-cmd --permanent --add-port=8443/tcp
sudo firewall-cmd --reload
```

### Step 5: Access Web UI

Open your browser and navigate to:
```
https://terminal.example.com:8443
```

### Monitoring and Health Checks

```bash
# Check server health
curl https://terminal.example.com:8443/health

# List all clients
curl https://terminal.example.com:8443/api/clients | jq

# View server logs
sudo journalctl -u terminal-server -f

# View client logs
sudo journalctl -u terminal-client -f
```

### Troubleshooting

```bash
# Check if services are running
sudo systemctl status terminal-server
sudo systemctl status terminal-client

# Test connectivity
nc -zv terminal.example.com 8443

# Check logs for errors
sudo journalctl -u terminal-server -n 100
sudo journalctl -u terminal-client -n 100
```

---

## Example 3: Docker Deployment

Deploy using Docker and Docker Compose for easy containerized deployment.

### Prerequisites

- Docker and Docker Compose installed
- Basic Docker knowledge

### Dockerfile for Server

Create `Dockerfile.server`:

```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN apk add --no-cache make git
RUN make build-server

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/bin/server .
COPY --from=builder /app/web ./web
EXPOSE 8443
CMD ["./server", "-host", "0.0.0.0", "-port", "8443"]
```

### Dockerfile for Client

Create `Dockerfile.client`:

```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN apk add --no-cache make git
RUN make build-client

FROM alpine:latest
RUN apk --no-cache add ca-certificates bash
WORKDIR /root/
COPY --from=builder /app/bin/client .
CMD ["./client"]
```

### Docker Compose Configuration

Create `docker-compose.yml`:

```yaml
version: '3.8'

services:
  server:
    build:
      context: .
      dockerfile: Dockerfile.server
    ports:
      - "8443:8443"
    environment:
      - TOKEN=${TERMINAL_TOKEN:-default-secret-token}
    volumes:
      - ./web:/root/web
      - ./certs:/root/certs  # Mount TLS certificates if using TLS
    restart: unless-stopped
    command: ["./server", "-host", "0.0.0.0", "-port", "8443", "-token", "${TERMINAL_TOKEN}"]
    # For TLS, add:
    # command: ["./server", "-host", "0.0.0.0", "-port", "8443", "-token", "${TERMINAL_TOKEN}", "-tls", "-tls-cert", "/root/certs/cert.pem", "-tls-key", "/root/certs/key.pem"]

  client:
    build:
      context: .
      dockerfile: Dockerfile.client
    environment:
      - SERVER_URL=ws://server:8443
      - TOKEN=${TERMINAL_TOKEN:-default-secret-token}
    depends_on:
      - server
    restart: unless-stopped
    command: ["./client", "-server", "ws://server:8443", "-token", "${TERMINAL_TOKEN}"]
    # For privileged mode (required for PTY):
    privileged: true
```

### Build and Run

```bash
# Set environment variable for token
export TERMINAL_TOKEN=$(openssl rand -hex 32)

# Build images
docker-compose build

# Start services
docker-compose up -d

# View logs
docker-compose logs -f

# Stop services
docker-compose down
```

### Access Web UI

Once running, access the web UI at:
```
http://localhost:8443
```

### Docker Compose with TLS

For production with TLS:

1. **Place certificates** in `./certs/` directory:
   ```bash
   mkdir -p certs
   cp /path/to/cert.pem certs/
   cp /path/to/key.pem certs/
   ```

2. **Update docker-compose.yml** to use TLS command (see commented section above)

3. **Update client** to use `wss://`:
   ```yaml
   environment:
     - SERVER_URL=wss://server:8443
   ```

### Docker Compose Override for Development

Create `docker-compose.override.yml` for local development:

```yaml
version: '3.8'

services:
  server:
    ports:
      - "8443:8443"
    environment:
      - TOKEN=dev-token-123
    command: ["./server", "-host", "0.0.0.0", "-port", "8443", "-token", "dev-token-123"]

  client:
    environment:
      - SERVER_URL=ws://server:8443
      - TOKEN=dev-token-123
```

Docker Compose will automatically use this file for local overrides.

---

## Quick Reference

### Build Commands

```bash
# Build both server and client
make build

# Build server only
make build-server

# Build client only
make build-client
```

### Run Commands

```bash
# Run server
./bin/server -host 0.0.0.0 -port 8443 -token YOUR_TOKEN

# Run client
./bin/client -server ws://SERVER:8443 -token YOUR_TOKEN

# Run with TLS
./bin/server -tls -tls-cert cert.pem -tls-key key.pem -token YOUR_TOKEN
```

### Service Management

```bash
# Server
sudo systemctl start terminal-server
sudo systemctl stop terminal-server
sudo systemctl status terminal-server
sudo journalctl -u terminal-server -f

# Client
sudo systemctl start terminal-client
sudo systemctl stop terminal-client
sudo systemctl status terminal-client
sudo journalctl -u terminal-client -f
```

### API Endpoints

```bash
# Health check
curl http://localhost:8443/health

# List clients
curl http://localhost:8443/api/clients | jq
```

---

## Additional Resources

- [README.md](README.md) - Complete documentation
- [QUICKSTART.md](QUICKSTART.md) - Quick start guide
- [design.md](design.md) - Architecture details
- [CONTRIBUTING.md](CONTRIBUTING.md) - Contribution guidelines
