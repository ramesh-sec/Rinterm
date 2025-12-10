#!/bin/bash

# Interactive Terminal Client Installation Script
# This script installs the terminal client as a systemd service

set -e

echo "════════════════════════════════════════════════════════"
echo "  Interactive Terminal Client - Installation Script"
echo "════════════════════════════════════════════════════════"
echo ""

# Check if running as root
if [ "$EUID" -ne 0 ]; then
    echo "❌ Please run as root (use sudo)"
    exit 1
fi

# Check if systemd is available
if ! command -v systemctl &> /dev/null; then
    echo "❌ systemd not found. This script requires systemd."
    exit 1
fi

# Get configuration from user
read -p "Enter server URL (e.g., ws://192.168.1.100:8443): " SERVER_URL
read -p "Enter registration token: " TOKEN
read -p "Enter shell path [/bin/bash]: " SHELL_PATH
SHELL_PATH=${SHELL_PATH:-/bin/bash}

# Verify client binary exists
CLIENT_BINARY="./bin/client"
if [ ! -f "$CLIENT_BINARY" ]; then
    echo "❌ Client binary not found at $CLIENT_BINARY"
    echo "   Please build it first with: make build-client"
    exit 1
fi

echo ""
echo "📦 Installing client..."

# Copy binary to /usr/local/bin
INSTALL_PATH="/usr/local/bin/terminal-client"
cp "$CLIENT_BINARY" "$INSTALL_PATH"
chmod +x "$INSTALL_PATH"
echo "✓ Copied binary to $INSTALL_PATH"

# Create systemd service file
SERVICE_FILE="/etc/systemd/system/terminal-client.service"
cat > "$SERVICE_FILE" <<EOF
[Unit]
Description=Interactive Terminal Client
After=network.target
Wants=network-online.target

[Service]
Type=simple
User=root
Group=root
Restart=always
RestartSec=5s

ExecStart=$INSTALL_PATH -server $SERVER_URL -token $TOKEN -shell $SHELL_PATH

StandardOutput=journal
StandardError=journal
SyslogIdentifier=terminal-client

PrivateTmp=true
NoNewPrivileges=false
ProtectSystem=full
ProtectHome=true

[Install]
WantedBy=multi-user.target
EOF

echo "✓ Created systemd service file"

# Reload systemd
systemctl daemon-reload
echo "✓ Reloaded systemd"

# Enable service
systemctl enable terminal-client.service
echo "✓ Enabled terminal-client service"

# Start service
systemctl start terminal-client.service
echo "✓ Started terminal-client service"

echo ""
echo "════════════════════════════════════════════════════════"
echo "  ✅ Installation Complete!"
echo "════════════════════════════════════════════════════════"
echo ""
echo "Service Status:"
systemctl status terminal-client.service --no-pager || true
echo ""
echo "Useful commands:"
echo "  • View status:   sudo systemctl status terminal-client"
echo "  • Stop service:  sudo systemctl stop terminal-client"
echo "  • Start service: sudo systemctl start terminal-client"
echo "  • View logs:     sudo journalctl -u terminal-client -f"
echo "  • Disable:       sudo systemctl disable terminal-client"
echo ""
echo "The client will automatically start on system boot."
echo "════════════════════════════════════════════════════════"

