// API endpoints
const BRANCH_A_URL = 'http://localhost:8081';
const BRANCH_B_URL = 'http://localhost:8082';

// State
let totalHits = 0;
let totalMisses = 0;
let latencies = [];

// Initialize connection pool visualization
function initConnectionPool() {
    const pool = document.getElementById('connectionPool');
    for (let i = 0; i < 10; i++) {
        const conn = document.createElement('div');
        conn.className = 'connection idle';
        conn.textContent = i + 1;
        conn.id = `conn-${i}`;
        pool.appendChild(conn);
    }
}

// Update connection pool (simulate activity)
function animateConnection() {
    const randomConn = Math.floor(Math.random() * 10);
    const conn = document.getElementById(`conn-${randomConn}`);
    
    conn.classList.remove('idle');
    conn.classList.add('active');
    
    setTimeout(() => {
        conn.classList.remove('active');
        conn.classList.add('idle');
    }, 500);
}

// Add log entry
function addLog(branch, message, type) {
    const logId = `log${branch}`;
    const log = document.getElementById(logId);
    
    // Clear "waiting" message if present
    if (log.children.length === 1 && log.children[0].textContent.includes('Waiting')) {
        log.innerHTML = '';
    }
    
    const entry = document.createElement('div');
    entry.className = `log-entry ${type}`;
    entry.textContent = `${new Date().toLocaleTimeString()} - ${message}`;
    
    log.insertBefore(entry, log.firstChild);
    
    // Keep only last 10 entries
    while (log.children.length > 10) {
        log.removeChild(log.lastChild);
    }
}

// Update stats
function updateStats() {
    document.getElementById('totalHits').textContent = totalHits;
    document.getElementById('totalMisses').textContent = totalMisses;
    
    const total = totalHits + totalMisses;
    const hitRate = total > 0 ? ((totalHits / total) * 100).toFixed(1) : 0;
    document.getElementById('hitRate').textContent = `${hitRate}%`;
    
    const avgLat = latencies.length > 0 
        ? (latencies.reduce((a, b) => a + b, 0) / latencies.length).toFixed(1)
        : 0;
    document.getElementById('avgLatency').textContent = `${avgLat}ms`;
}

// Get branch URL
function getBranchURL(branch) {
    return branch === 'A' ? BRANCH_A_URL : BRANCH_B_URL;
}

// Lookup customer
async function lookupCustomer(branch, customerId) {
    const url = `${getBranchURL(branch)}/api/customer/get?id=${customerId}`;
    
    try {
        animateConnection();
        const response = await fetch(url);
        const data = await response.json();
        
        const fromCache = data.from_cache;
        const latency = data.latency_ms;
        
        if (fromCache) {
            totalHits++;
            addLog(branch, `✓ Cache HIT for ${customerId} (${latency}ms)`, 'hit');
        } else {
            totalMisses++;
            addLog(branch, `✗ Cache MISS for ${customerId} (${latency}ms) - Fetched from DB`, 'miss');
        }
        
        latencies.push(latency);
        updateStats();
        
        return data.customer;
    } catch (error) {
        addLog(branch, `❌ Error: ${error.message}`, 'miss');
        updateBranchStatus(branch, false);
    }
}

// Update customer points
async function updatePoints(branch, customerId, pointsToAdd) {
    const url = `${getBranchURL(branch)}/api/customer/set`;
    
    // First, get current customer data
    const customer = await lookupCustomer(branch, customerId);
    
    if (!customer) {
        addLog(branch, `❌ Customer ${customerId} not found`, 'miss');
        return;
    }
    
    // Update points
    const updatedCustomer = {
        id: customerId,
        name: customer.name || `Customer ${customerId}`,
        points: (customer.points || 0) + pointsToAdd
    };
    
    try {
        animateConnection();
        const response = await fetch(url, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(updatedCustomer)
        });
        
        const data = await response.json();
        
        if (data.success) {
            addLog(branch, `💾 Updated ${customerId}: +${pointsToAdd} points (Total: ${updatedCustomer.points})`, 'set');
        }
    } catch (error) {
        addLog(branch, `❌ Error updating: ${error.message}`, 'miss');
        updateBranchStatus(branch, false);
    }
}

// Update branch status
function updateBranchStatus(branch, isOnline) {
    const statusDot = document.getElementById(`status${branch}`);
    const statusText = document.getElementById(`statusText${branch}`);
    
    if (isOnline) {
        statusDot.classList.remove('offline');
        statusDot.classList.add('online');
        statusText.textContent = 'Online';
    } else {
        statusDot.classList.remove('online');
        statusDot.classList.add('offline');
        statusText.textContent = 'Offline';
    }
}

// Check health of branches
async function checkHealth() {
    for (const branch of ['A', 'B']) {
        try {
            const response = await fetch(`${getBranchURL(branch)}/health`);
            const data = await response.json();
            updateBranchStatus(branch, data.healthy);
        } catch (error) {
            updateBranchStatus(branch, false);
        }
    }
}

// Clear logs
function clearLogs() {
    document.getElementById('logA').innerHTML = '<div style="color: #6b7280; text-align: center;">Waiting for activity...</div>';
    document.getElementById('logB').innerHTML = '<div style="color: #6b7280; text-align: center;">Waiting for activity...</div>';
    
    totalHits = 0;
    totalMisses = 0;
    latencies = [];
    updateStats();
}

// Scenario 1: Cross-Branch Sync
async function runScenario1() {
    document.getElementById('scenarioDescription').innerHTML = `
        <strong>Scenario 1: Cross-Branch Data Sync</strong><br>
        Sarah visits Branch A and earns points. Then she visits Branch B. 
        Watch how Branch B instantly sees her updated points from Redis!
    `;
    
    clearLogs();
    
    // Step 1: Sarah visits Branch A
    await new Promise(resolve => setTimeout(resolve, 500));
    addLog('A', '👤 Sarah enters Branch A', 'set');
    await new Promise(resolve => setTimeout(resolve, 500));
    
    await updatePoints('A', 'sarah', 100);
    await new Promise(resolve => setTimeout(resolve, 1000));
    
    // Step 2: Sarah visits Branch B
    addLog('B', '👤 Sarah enters Branch B', 'set');
    await new Promise(resolve => setTimeout(resolve, 500));
    
    await lookupCustomer('B', 'sarah');
    await new Promise(resolve => setTimeout(resolve, 500));
    
    addLog('B', '✨ Data synced from Branch A via Redis!', 'hit');
}

// Scenario 2: Cache Performance
async function runScenario2() {
    document.getElementById('scenarioDescription').innerHTML = `
        <strong>Scenario 2: Cache Performance</strong><br>
        Multiple lookups for the same customer. First lookup is slow (database), 
        subsequent lookups are fast (Redis cache). Watch the latency difference!
    `;
    
    clearLogs();
    
    // First lookup (cache miss - slow)
    await new Promise(resolve => setTimeout(resolve, 500));
    addLog('A', '🔍 First lookup - checking cache...', 'set');
    await lookupCustomer('A', 'john');
    await new Promise(resolve => setTimeout(resolve, 1000));
    
    // Second lookup (cache hit - fast)
    addLog('A', '🔍 Second lookup - checking cache...', 'set');
    await lookupCustomer('A', 'john');
    await new Promise(resolve => setTimeout(resolve, 1000));
    
    // Third lookup (cache hit - fast)
    addLog('A', '🔍 Third lookup - checking cache...', 'set');
    await lookupCustomer('A', 'john');
    await new Promise(resolve => setTimeout(resolve, 500));
    
    addLog('A', '⚡ Cache makes subsequent lookups 20x faster!', 'hit');
}

// Initialize
document.addEventListener('DOMContentLoaded', () => {
    initConnectionPool();
    checkHealth();
    
    // Check health every 5 seconds
    setInterval(checkHealth, 5000);
});

// ── Redis Inspector ──────────────────────────────────────────────

let autoRefreshInterval = null;
let previousKeys = new Set();

async function refreshKeys() {
    const pattern = document.getElementById('keyPattern').value || '*';
    const url = `${BRANCH_A_URL}/api/redis/keys?pattern=${encodeURIComponent(pattern)}`;

    try {
        const response = await fetch(url);
        const data = await response.json();

        if (data.error) {
            renderKeyError(data.error);
            return;
        }

        renderKeys(data.keys || []);
    } catch (err) {
        renderKeyError('Branch A offline — start the server first');
    }
}

function renderKeys(keys) {
    const tbody = document.getElementById('keyTableBody');
    const badge = document.getElementById('keyCount');

    badge.textContent = `${keys.length} key${keys.length !== 1 ? 's' : ''}`;

    if (keys.length === 0) {
        tbody.innerHTML = '<tr><td colspan="3" class="empty-state">Redis is empty — run a scenario to populate it</td></tr>';
        previousKeys = new Set();
        return;
    }

    const currentKeys = new Set(keys.map(k => k.key));

    tbody.innerHTML = keys.map(k => {
        const isNew = !previousKeys.has(k.key);
        const ttlDisplay = formatTTL(k.ttl_seconds);
        const ttlClass = k.ttl_seconds > 0 && k.ttl_seconds < 30 ? 'key-ttl expiring' : 'key-ttl';
        const valueStr = typeof k.value === 'object'
            ? JSON.stringify(k.value, null, 2)
            : String(k.value);

        return `<tr class="${isNew ? 'new-key-row' : ''}">
            <td><span class="key-name">${escapeHtml(k.key)}</span></td>
            <td><span class="key-value">${escapeHtml(valueStr)}</span></td>
            <td><span class="${ttlClass}">${ttlDisplay}</span></td>
        </tr>`;
    }).join('');

    previousKeys = currentKeys;
}

function renderKeyError(msg) {
    document.getElementById('keyTableBody').innerHTML =
        `<tr><td colspan="3" class="empty-state" style="color:#dc2626">⚠️ ${escapeHtml(msg)}</td></tr>`;
    document.getElementById('keyCount').textContent = '—';
}

function formatTTL(seconds) {
    if (seconds === -1) return '∞ no expiry';
    if (seconds === -2) return '✗ expired';
    if (seconds < 60) return `${seconds}s`;
    const m = Math.floor(seconds / 60);
    const s = seconds % 60;
    return `${m}m ${s}s`;
}

function escapeHtml(str) {
    return String(str)
        .replace(/&/g, '&amp;')
        .replace(/</g, '&lt;')
        .replace(/>/g, '&gt;')
        .replace(/"/g, '&quot;');
}

function toggleAutoRefresh() {
    const btn = document.getElementById('autoRefreshBtn');
    if (autoRefreshInterval) {
        clearInterval(autoRefreshInterval);
        autoRefreshInterval = null;
        btn.textContent = 'Auto: OFF';
        btn.className = 'btn-secondary';
    } else {
        refreshKeys();
        autoRefreshInterval = setInterval(refreshKeys, 2000);
        btn.textContent = 'Auto: ON';
        btn.className = 'btn-primary';
    }
}

// Refresh keys after any write operation
const _origUpdatePoints = updatePoints;
updatePoints = async function(...args) {
    const result = await _origUpdatePoints(...args);
    setTimeout(refreshKeys, 300);
    return result;
};
