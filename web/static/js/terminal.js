// Terminal WebSocket Manager

let term = null;
let socket = null;
let fitAddon = null;
let webLinksAddon = null;
let terminalUsername = '';
let terminalPassword = '';

// Initialize terminal
function initTerminal(clientId, username, password) {
    // Store credentials
    terminalUsername = username || '';
    terminalPassword = password || '';
    // Create terminal instance
    term = new Terminal({
        cursorBlink: true,
        fontSize: 14,
        fontFamily: 'Menlo, Monaco, "Courier New", monospace',
        theme: {
            background: '#1e1e1e',
            foreground: '#d4d4d4',
            cursor: '#d4d4d4',
            black: '#000000',
            red: '#cd3131',
            green: '#0dbc79',
            yellow: '#e5e510',
            blue: '#2472c8',
            magenta: '#bc3fbc',
            cyan: '#11a8cd',
            white: '#e5e5e5',
            brightBlack: '#666666',
            brightRed: '#f14c4c',
            brightGreen: '#23d18b',
            brightYellow: '#f5f543',
            brightBlue: '#3b8eea',
            brightMagenta: '#d670d6',
            brightCyan: '#29b8db',
            brightWhite: '#e5e5e5'
        },
        allowTransparency: false,
        scrollback: 10000,
        tabStopWidth: 4
    });

    // Load addons
    fitAddon = new FitAddon.FitAddon();
    webLinksAddon = new WebLinksAddon.WebLinksAddon();
    
    term.loadAddon(fitAddon);
    term.loadAddon(webLinksAddon);

    // Open terminal in the DOM
    term.open(document.getElementById('terminal'));

    // Fit terminal to container
    fitAddon.fit();

    // Handle terminal input
    term.onData(data => {
        if (socket && socket.readyState === WebSocket.OPEN) {
            sendMessage('TERMINAL_INPUT', {
                sessionId: '', // Will be set by server
                data: data
            });
        }
    });

    // Handle window resize
    window.addEventListener('resize', () => {
        if (fitAddon) {
            fitAddon.fit();
            // Send resize event to server
            if (socket && socket.readyState === WebSocket.OPEN) {
                sendMessage('TERMINAL_RESIZE', {
                    sessionId: '',
                    rows: term.rows,
                    cols: term.cols
                });
            }
        }
    });

    // Connect to server
    connectWebSocket(clientId);

    // Focus terminal
    term.focus();
}

// Connect to WebSocket
function connectWebSocket(clientId) {
    updateConnectionStatus('Connecting...', 'connecting');

    // Determine WebSocket protocol
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    
    // Add credentials as query parameters if provided
    let wsUrl = `${protocol}//${window.location.host}/ws/terminal/${clientId}`;
    if (terminalUsername || terminalPassword) {
        const params = new URLSearchParams();
        if (terminalUsername) params.append('username', terminalUsername);
        if (terminalPassword) params.append('password', terminalPassword);
        wsUrl += '?' + params.toString();
    }

    try {
        socket = new WebSocket(wsUrl);

        socket.onopen = () => {
            updateConnectionStatus('Connected', 'connected');
            
            if (terminalUsername) {
                term.writeln('\x1b[32m✓ Connected to remote terminal\x1b[0m\r\n');
                term.writeln('\x1b[33mAuthenticating as ' + terminalUsername + '...\x1b[0m\r\n');
            } else {
                term.writeln('\x1b[32m✓ Connected to remote terminal\x1b[0m\r\n');
            }
        };

        socket.onmessage = (event) => {
            try {
                const message = JSON.parse(event.data);
                handleMessage(message);
            } catch (error) {
                console.error('Failed to parse message:', error);
            }
        };

        socket.onerror = (error) => {
            console.error('WebSocket error:', error);
            updateConnectionStatus('Error', 'error');
            term.writeln('\r\n\x1b[31m✗ Connection error\x1b[0m\r\n');
        };

        socket.onclose = () => {
            updateConnectionStatus('Disconnected', 'disconnected');
            term.writeln('\r\n\x1b[33m✗ Connection closed\x1b[0m\r\n');
            
            // Attempt to reconnect after 3 seconds
            setTimeout(() => {
                if (socket.readyState === WebSocket.CLOSED) {
                    term.writeln('\x1b[33mAttempting to reconnect...\x1b[0m\r\n');
                    connectWebSocket(clientId);
                }
            }, 3000);
        };

    } catch (error) {
        console.error('Failed to create WebSocket:', error);
        updateConnectionStatus('Failed', 'error');
    }
}

// Handle incoming messages
function handleMessage(message) {
    switch (message.type) {
        case 'TERMINAL_OUTPUT':
            if (message.data && message.data.data) {
                term.write(message.data.data);
            }
            break;

        case 'ERROR':
            console.error('Server error:', message.data);
            term.writeln(`\r\n\x1b[31mError: ${message.data.message}\x1b[0m\r\n`);
            break;

        case 'REGISTER_ACK':
            // Session started
            break;

        default:
            console.log('Unknown message type:', message.type);
    }
}

// Send message to server
function sendMessage(type, data) {
    if (socket && socket.readyState === WebSocket.OPEN) {
        const message = {
            type: type,
            data: data,
            timestamp: new Date().toISOString()
        };
        socket.send(JSON.stringify(message));
    }
}

// Update connection status indicator
function updateConnectionStatus(text, status) {
    const statusElement = document.getElementById('connection-status');
    const dot = statusElement.querySelector('.status-dot');
    
    statusElement.innerHTML = `<span class="status-dot"></span> ${text}`;
    
    const colors = {
        connected: '#10b981',
        connecting: '#f59e0b',
        disconnected: '#ef4444',
        error: '#dc2626'
    };
    
    statusElement.querySelector('.status-dot').style.background = colors[status] || colors.disconnected;
}

// Clear terminal
function clearTerminal() {
    if (term) {
        term.clear();
    }
}

// Disconnect from terminal
function disconnect() {
    if (confirm('Are you sure you want to disconnect?')) {
        cleanupAndNavigate();
    }
}

// Back to dashboard
function backToDashboard() {
    // Clean up without confirmation since we're just going back
    cleanupAndNavigate();
}

// Cleanup resources and navigate to dashboard
function cleanupAndNavigate() {
    if (socket) {
        socket.close();
    }
    if (term) {
        term.dispose();
    }
    window.location.href = '/';
}

// Handle page unload (browser close, refresh, etc.)
window.addEventListener('beforeunload', () => {
    if (socket) {
        socket.close();
    }
});

