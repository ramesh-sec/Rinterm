// Client Manager JavaScript

let allClients = [];

// Refresh clients from API
async function refreshClients() {
    try {
        const response = await fetch('/api/clients');
        const data = await response.json();
        
        allClients = data.clients || [];
        
        // Update stats
        document.getElementById('active-count').textContent = allClients.filter(c => c.active).length;
        
        // Render clients
        renderClients(allClients);
        
        // Update status indicator
        updateStatusIndicator(true);
    } catch (error) {
        console.error('Failed to fetch clients:', error);
        updateStatusIndicator(false);
        showError('Failed to fetch clients. Please check your connection.');
    }
}

// Render clients list
function renderClients(clients) {
    const container = document.getElementById('clients-container');
    
    if (clients.length === 0) {
        container.innerHTML = `
            <div class="empty-state">
                <h3>No clients connected</h3>
                <p>Waiting for clients to register...</p>
                <p style="margin-top: 20px; font-size: 0.9em;">
                    To connect a client, run:<br>
                    <code style="background: #f3f4f6; padding: 8px 12px; border-radius: 4px; display: inline-block; margin-top: 10px;">
                        ./client -server ws://&lt;server-ip&gt;:8443 -token &lt;your-token&gt;
                    </code>
                </p>
            </div>
        `;
        return;
    }
    
    const clientsHTML = clients.map(client => {
        const activeClass = client.active ? 'active' : 'inactive';
        const badgeClass = client.active ? 'active' : 'inactive';
        const lastSeen = formatLastSeen(client.lastHeartbeat);
        
        return `
            <div class="client-card ${activeClass}">
                <div class="client-header">
                    <div class="client-title">
                        <h3>${escapeHtml(client.hostname)}</h3>
                        <span class="client-badge ${badgeClass}">
                            ${client.active ? '● Active' : '○ Inactive'}
                        </span>
                    </div>
                </div>
                <div class="client-info">
                    <div class="client-info-item">
                        <strong>IP:</strong> ${escapeHtml(client.ip)}
                    </div>
                    <div class="client-info-item">
                        <strong>OS:</strong> ${escapeHtml(client.os || 'Unknown')}
                    </div>
                    <div class="client-info-item">
                        <strong>Arch:</strong> ${escapeHtml(client.arch || 'Unknown')}
                    </div>
                    <div class="client-info-item">
                        <strong>Last Seen:</strong> ${lastSeen}
                    </div>
                    <div class="client-info-item">
                        <strong>Connected:</strong> ${formatDateTime(client.registeredAt)}
                    </div>
                </div>
                <div class="client-actions">
                    <button 
                        class="btn btn-primary" 
                        onclick="connectToClient('${client.id}', '${escapeHtml(client.hostname)}')"
                        ${!client.active ? 'disabled style="opacity: 0.5; cursor: not-allowed;"' : ''}
                    >
                        🖥️ Connect to Terminal
                    </button>
                    <button class="btn btn-secondary" onclick="showClientDetails('${client.id}')">
                        ℹ️ Details
                    </button>
                </div>
            </div>
        `;
    }).join('');
    
    container.innerHTML = clientsHTML;
}

// Filter clients based on search input
function filterClients() {
    const searchTerm = document.getElementById('search-input').value.toLowerCase();
    
    if (searchTerm === '') {
        renderClients(allClients);
        return;
    }
    
    const filtered = allClients.filter(client => 
        client.hostname.toLowerCase().includes(searchTerm) ||
        client.ip.toLowerCase().includes(searchTerm) ||
        (client.os && client.os.toLowerCase().includes(searchTerm))
    );
    
    renderClients(filtered);
}

// Connect to client terminal
function connectToClient(clientId, hostname) {
    // Show login prompt
    showLoginPrompt(clientId, hostname);
}

// Show login prompt modal
function showLoginPrompt(clientId, hostname) {
    const modal = document.createElement('div');
    modal.id = 'login-modal';
    modal.style.cssText = `
        position: fixed;
        top: 0;
        left: 0;
        width: 100%;
        height: 100%;
        background: rgba(0, 0, 0, 0.7);
        display: flex;
        align-items: center;
        justify-content: center;
        z-index: 1000;
    `;
    
    modal.innerHTML = `
        <div style="
            background: white;
            padding: 30px;
            border-radius: 12px;
            box-shadow: 0 8px 16px rgba(0, 0, 0, 0.3);
            max-width: 400px;
            width: 90%;
        ">
            <h2 style="margin-top: 0; color: #667eea;">🔐 Terminal Login</h2>
            <p style="color: #666; margin-bottom: 20px;">
                Connecting to: <strong>${escapeHtml(hostname)}</strong>
            </p>
            
            <form id="login-form" onsubmit="return handleLogin(event, '${clientId}', '${escapeHtml(hostname)}')">
                <div style="margin-bottom: 15px;">
                    <label style="display: block; margin-bottom: 5px; color: #333; font-weight: 500;">
                        Username:
                    </label>
                    <input 
                        type="text" 
                        id="login-username" 
                        placeholder="root, admin, user..." 
                        style="
                            width: 100%;
                            padding: 10px;
                            border: 1px solid #ddd;
                            border-radius: 6px;
                            font-size: 14px;
                        "
                        autofocus
                    >
                    <small style="color: #666; font-size: 12px;">Leave empty to use current user</small>
                </div>
                
                <div style="margin-bottom: 20px;">
                    <label style="display: block; margin-bottom: 5px; color: #333; font-weight: 500;">
                        Password:
                    </label>
                    <input 
                        type="password" 
                        id="login-password" 
                        placeholder="Enter password" 
                        style="
                            width: 100%;
                            padding: 10px;
                            border: 1px solid #ddd;
                            border-radius: 6px;
                            font-size: 14px;
                        "
                    >
                </div>
                
                <div style="display: flex; gap: 10px;">
                    <button 
                        type="submit" 
                        class="btn btn-primary" 
                        style="flex: 1;"
                    >
                        Connect
                    </button>
                    <button 
                        type="button" 
                        class="btn btn-secondary" 
                        style="flex: 1;"
                        onclick="closeLoginModal()"
                    >
                        Cancel
                    </button>
                </div>
            </form>
        </div>
    `;
    
    document.body.appendChild(modal);
    document.getElementById('login-username').focus();
}

// Handle login form submission
function handleLogin(event, clientId, hostname) {
    event.preventDefault();
    
    const username = document.getElementById('login-username').value.trim();
    const password = document.getElementById('login-password').value;
    
    // Close modal
    closeLoginModal();
    
    // Navigate to terminal with credentials
    const params = new URLSearchParams({
        clientId: clientId,
        name: hostname,
        username: username || '',
        password: password || ''
    });
    
    window.location.href = `/terminal?${params.toString()}`;
    
    return false;
}

// Close login modal
function closeLoginModal() {
    const modal = document.getElementById('login-modal');
    if (modal) {
        modal.remove();
    }
}

// Show client details
function showClientDetails(clientId) {
    const client = allClients.find(c => c.id === clientId);
    if (!client) return;
    
    alert(`
Client Details:
═══════════════════════════════════════
ID: ${client.id}
Hostname: ${client.hostname}
IP Address: ${client.ip}
Operating System: ${client.os || 'Unknown'}
Architecture: ${client.arch || 'Unknown'}
Status: ${client.active ? 'Active' : 'Inactive'}
Registered: ${formatDateTime(client.registeredAt)}
Last Heartbeat: ${formatDateTime(client.lastHeartbeat)}
    `.trim());
}

// Update status indicator
function updateStatusIndicator(connected) {
    const statusElement = document.getElementById('status');
    const dot = statusElement.querySelector('.status-dot');
    
    if (connected) {
        statusElement.innerHTML = '<span class="status-dot"></span> Connected';
        dot.style.background = '#10b981';
    } else {
        statusElement.innerHTML = '<span class="status-dot"></span> Disconnected';
        dot.style.background = '#ef4444';
    }
}

// Show error message
function showError(message) {
    const container = document.getElementById('clients-container');
    container.innerHTML = `
        <div class="empty-state">
            <h3 style="color: #ef4444;">⚠️ Error</h3>
            <p>${message}</p>
            <button class="btn btn-primary" onclick="refreshClients()" style="margin-top: 20px;">
                Retry
            </button>
        </div>
    `;
}

// Utility: Format last seen time
function formatLastSeen(timestamp) {
    if (!timestamp) return 'Never';
    
    const now = new Date();
    const then = new Date(timestamp);
    const diffMs = now - then;
    const diffSec = Math.floor(diffMs / 1000);
    
    if (diffSec < 60) return `${diffSec}s ago`;
    if (diffSec < 3600) return `${Math.floor(diffSec / 60)}m ago`;
    if (diffSec < 86400) return `${Math.floor(diffSec / 3600)}h ago`;
    return `${Math.floor(diffSec / 86400)}d ago`;
}

// Utility: Format date time
function formatDateTime(timestamp) {
    if (!timestamp) return 'Unknown';
    
    const date = new Date(timestamp);
    return date.toLocaleString();
}

// Utility: Escape HTML
function escapeHtml(text) {
    const map = {
        '&': '&amp;',
        '<': '&lt;',
        '>': '&gt;',
        '"': '&quot;',
        "'": '&#039;'
    };
    return text.replace(/[&<>"']/g, m => map[m]);
}

