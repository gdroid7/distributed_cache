// LRU Cache Visualizer
// Simulates the internal structure of the LRU cache

// Cache state (simulated locally for visualization)
const CACHE_CAPACITY = 5;
let cacheMap = new Map(); // HashMap: key -> node data
let cacheList = []; // Doubly linked list (array for simplicity)
let stats = { hits: 0, misses: 0 };

// Initialize
function init() {
    updateVisualization();
    logAction('info', 'LRU Cache Visualizer ready! Capacity: ' + CACHE_CAPACITY);
}

// Access Customer (main action)
async function accessCustomer() {
    const customerId = document.getElementById('customerId').value.trim();
    
    if (!customerId) {
        alert('Please enter a customer ID');
        return;
    }
    
    const key = 'customer:' + customerId;
    
    // Check if in cache
    if (cacheMap.has(key)) {
        // Cache HIT
        stats.hits++;
        logAction('hit', `✅ CACHE HIT: Customer ${customerId} found in cache!`);
        
        // Move to front (MRU)
        moveToFront(key);
        highlightNode(key);
        
    } else {
        // Cache MISS
        stats.misses++;
        logAction('miss', `❌ CACHE MISS: Customer ${customerId} not in cache. Fetching from database...`);
        
        // Simulate database fetch
        await sleep(500);
        
        const customerData = {
            id: customerId,
            name: `Customer ${customerId}`,
            points: Math.floor(Math.random() * 500) + 100
        };
        
        // Add to cache
        addToCache(key, customerData);
        logAction('info', `📝 Added Customer ${customerId} to cache (${customerData.points} points)`);
    }
    
    updateVisualization();
    updateStats();
}

// Add to cache
function addToCache(key, data) {
    // Check if cache is full
    if (cacheList.length >= CACHE_CAPACITY && !cacheMap.has(key)) {
        // Evict LRU (last item)
        const evictedKey = cacheList[cacheList.length - 1];
        cacheList.pop();
        cacheMap.delete(evictedKey);
        logAction('eviction', `🗑️ EVICTED: ${evictedKey} (LRU - Least Recently Used)`);
    }
    
    // Remove if already exists (for move to front)
    if (cacheMap.has(key)) {
        cacheList = cacheList.filter(k => k !== key);
    }
    
    // Add to front (MRU)
    cacheList.unshift(key);
    cacheMap.set(key, data);
}

// Move to front (on access)
function moveToFront(key) {
    cacheList = cacheList.filter(k => k !== key);
    cacheList.unshift(key);
    logAction('info', `⬆️ Moved ${key} to MRU position (Most Recently Used)`);
}

// Highlight node animation
function highlightNode(key) {
    // Highlight in both HashMap and List
    setTimeout(() => {
        const hashmapEntry = document.querySelector(`[data-key="${key}"]`);
        if (hashmapEntry) {
            hashmapEntry.classList.add('highlight');
            setTimeout(() => hashmapEntry.classList.remove('highlight'), 1000);
        }
        
        const listNode = document.querySelector(`[data-list-key="${key}"]`);
        if (listNode) {
            listNode.classList.add('highlight');
            setTimeout(() => listNode.classList.remove('highlight'), 1000);
        }
    }, 100);
}

// Update visualization
function updateVisualization() {
    updateHashMap();
    updateLinkedList();
}

// Update HashMap visualization
function updateHashMap() {
    const hashmapDiv = document.getElementById('hashmap');
    
    if (cacheMap.size === 0) {
        hashmapDiv.innerHTML = '<div class="hashmap-empty">HashMap is empty</div>';
        return;
    }
    
    hashmapDiv.innerHTML = '';
    
    cacheMap.forEach((data, key) => {
        const entry = document.createElement('div');
        entry.className = 'hashmap-entry';
        entry.setAttribute('data-key', key);
        
        entry.innerHTML = `
            <div class="hashmap-key">${key}</div>
            <div class="hashmap-value">Name: ${data.name}</div>
            <div class="hashmap-value">Points: ${data.points}</div>
            <div class="hashmap-pointer">→ Points to node in list</div>
        `;
        
        hashmapDiv.appendChild(entry);
    });
}

// Update Linked List visualization
function updateLinkedList() {
    const listDiv = document.getElementById('linkedList');
    listDiv.innerHTML = '';
    
    // HEAD (dummy)
    const head = document.createElement('div');
    head.className = 'list-node dummy';
    head.innerHTML = `
        <div class="node-label">HEAD</div>
        <div class="node-content">Dummy</div>
    `;
    listDiv.appendChild(head);
    
    // Arrow
    const arrow1 = document.createElement('div');
    arrow1.className = 'arrow';
    arrow1.textContent = '→';
    listDiv.appendChild(arrow1);
    
    // Actual nodes
    cacheList.forEach((key, index) => {
        const data = cacheMap.get(key);
        const node = document.createElement('div');
        node.className = 'list-node';
        node.setAttribute('data-list-key', key);
        
        // Mark MRU and LRU
        if (index === 0) {
            node.classList.add('mru');
        }
        if (index === cacheList.length - 1) {
            node.classList.add('lru');
        }
        
        let label = '';
        if (index === 0) label = 'MRU';
        else if (index === cacheList.length - 1) label = 'LRU';
        else label = `Position ${index + 1}`;
        
        node.innerHTML = `
            <div class="node-label">${label}</div>
            <div class="node-content">${key}</div>
            <div class="node-data">${data.points} pts</div>
        `;
        
        listDiv.appendChild(node);
        
        // Forward arrow
        const arrow = document.createElement('div');
        arrow.className = 'arrow';
        arrow.textContent = '→';
        listDiv.appendChild(arrow);
        
        // Back arrow (visual only)
        if (index < cacheList.length - 1) {
            const backArrow = document.createElement('div');
            backArrow.className = 'arrow back';
            backArrow.textContent = '←';
            backArrow.style.position = 'absolute';
            backArrow.style.marginTop = '60px';
            backArrow.style.marginLeft = '-30px';
            listDiv.appendChild(backArrow);
        }
    });
    
    // TAIL (dummy)
    const tail = document.createElement('div');
    tail.className = 'list-node dummy';
    tail.innerHTML = `
        <div class="node-label">TAIL</div>
        <div class="node-content">Dummy</div>
    `;
    listDiv.appendChild(tail);
}

// Update stats
function updateStats() {
    document.getElementById('cacheSize').textContent = `${cacheList.length} / ${CACHE_CAPACITY}`;
    document.getElementById('hits').textContent = stats.hits;
    document.getElementById('misses').textContent = stats.misses;
    
    const total = stats.hits + stats.misses;
    const hitRate = total > 0 ? ((stats.hits / total) * 100).toFixed(1) : 0;
    document.getElementById('hitRate').textContent = hitRate + '%';
}

// Log action
function logAction(type, message) {
    const logDiv = document.getElementById('actionLog');
    const entry = document.createElement('div');
    entry.className = `log-entry ${type}`;
    
    const timestamp = new Date().toLocaleTimeString();
    entry.innerHTML = `
        <span class="log-timestamp">[${timestamp}]</span>
        ${message}
    `;
    
    logDiv.insertBefore(entry, logDiv.firstChild);
    
    // Keep only last 20 entries
    while (logDiv.children.length > 20) {
        logDiv.removeChild(logDiv.lastChild);
    }
}

// Clear cache
function clearCache() {
    cacheMap.clear();
    cacheList = [];
    stats = { hits: 0, misses: 0 };
    
    updateVisualization();
    updateStats();
    logAction('info', '🗑️ Cache cleared! Starting fresh...');
}

// Auto demo
async function runAutoDemo() {
    logAction('info', '▶️ Starting auto demo...');
    
    const customerIds = ['101', '102', '103', '104', '105', '106', '102', '101', '107', '103'];
    
    for (const id of customerIds) {
        document.getElementById('customerId').value = id;
        await accessCustomer();
        await sleep(1500);
    }
    
    logAction('info', '✅ Auto demo complete! Notice how customers 101, 102, 103 stayed in cache (frequently accessed)');
}

// Utility
function sleep(ms) {
    return new Promise(resolve => setTimeout(resolve, ms));
}

// Handle Enter key
document.addEventListener('DOMContentLoaded', () => {
    document.getElementById('customerId').addEventListener('keypress', (e) => {
        if (e.key === 'Enter') {
            accessCustomer();
        }
    });
});

// Initialize on load
window.onload = init;
