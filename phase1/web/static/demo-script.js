// Demo State
let scenario = 'without'; // 'without' or 'with'
let isRunning = false;
let customers = [];
let servedCount = 0;
let totalTime = 0;
let currentCustomerIndex = 0;

// Customer names for variety
const customerNames = [
    'Alice', 'Bob', 'Charlie', 'Diana', 'Eve',
    'Frank', 'Grace', 'Henry', 'Iris', 'Jack'
];

const customerEmojis = ['👨', '👩', '🧑', '👴', '👵', '🧔', '👱', '🧑‍🦱', '👨‍🦰', '👩‍🦳'];

// Initialize
function init() {
    resetDemo();
}

// Select Scenario
function selectScenario(type) {
    scenario = type;
    
    // Update button states
    document.querySelectorAll('.scenario-btn').forEach(btn => {
        btn.classList.remove('active');
    });
    event.target.classList.add('active');
    
    updateNarration(`Scenario changed to: ${type === 'without' ? 'WITHOUT Cache (Slow 🐌)' : 'WITH Cache (Fast ⚡)'}`);
    
    if (!isRunning) {
        resetDemo();
    }
}

// Start Demo
async function startDemo() {
    if (isRunning) return;
    
    isRunning = true;
    servedCount = 0;
    totalTime = 0;
    currentCustomerIndex = 0;
    
    // Generate customers
    customers = [];
    for (let i = 0; i < 5; i++) {
        customers.push({
            id: i + 1,
            name: customerNames[i],
            emoji: customerEmojis[i],
            points: Math.floor(Math.random() * 500) + 100
        });
    }
    
    // Show customers in queue
    showQueue();
    
    updateNarration(`${scenario === 'without' ? '🐌' : '⚡'} Demo starting! Watch Sarah serve ${customers.length} customers...`);
    
    // Serve customers one by one
    for (let i = 0; i < customers.length; i++) {
        await serveCustomer(customers[i]);
        await sleep(500); // Pause between customers
    }
    
    // Demo complete
    isRunning = false;
    showFinalResults();
}

// Show Queue
function showQueue() {
    const queue = document.getElementById('queue');
    queue.innerHTML = '';
    
    customers.forEach((customer, index) => {
        if (index >= currentCustomerIndex) {
            const customerDiv = document.createElement('div');
            customerDiv.className = 'queue-customer';
            customerDiv.textContent = customer.emoji;
            customerDiv.title = customer.name;
            queue.appendChild(customerDiv);
        }
    });
}

// Serve Customer
async function serveCustomer(customer) {
    // Remove from queue
    currentCustomerIndex++;
    showQueue();
    
    // Show current customer
    const currentCustomerDiv = document.getElementById('currentCustomer');
    document.getElementById('customerName').textContent = customer.name;
    document.getElementById('customerPoints').textContent = `Points: ???`;
    currentCustomerDiv.style.display = 'block';
    
    // Barista greeting
    updateBaristaStatus(`Serving ${customer.name}...`);
    updateNarration(`${customer.emoji} ${customer.name} orders a coffee!`);
    
    await sleep(500);
    
    // Looking up loyalty points
    const lookupTime = scenario === 'without' ? 45 : (Math.random() < 0.9 ? 1 : 45);
    const isCacheHit = scenario === 'with' && lookupTime === 1;
    
    updateScreenStatus('Loading...');
    document.getElementById('screen').classList.add('loading');
    
    if (scenario === 'without') {
        // Slow lookup - barista gets frustrated
        updateBaristaFace('😰');
        updateBaristaStatus('Waiting for system...');
        updateNarration(`⏳ Looking up ${customer.name}'s points... (Database query - SLOW!)`);
        
        await sleep(lookupTime * 20); // Simulate slow lookup
        
        updateBaristaFace('😤');
        updateNarration(`😤 Sarah is frustrated! This is taking too long...`);
        
    } else {
        // Fast lookup - barista is happy
        if (isCacheHit) {
            updateBaristaFace('😊');
            updateBaristaStatus('Quick lookup!');
            updateNarration(`⚡ Cache HIT! ${customer.name}'s points loaded instantly!`);
            await sleep(lookupTime * 20);
        } else {
            updateBaristaFace('😊');
            updateBaristaStatus('First time customer');
            updateNarration(`📝 Cache MISS - Loading from database (first time)`);
            await sleep(lookupTime * 20);
        }
    }
    
    // Show points
    document.getElementById('screen').classList.remove('loading');
    updateScreenStatus(`${customer.points} pts`);
    document.getElementById('customerPoints').textContent = `Points: ${customer.points}`;
    
    await sleep(500);
    
    // Customer happy
    if (scenario === 'without') {
        updateNarration(`${customer.emoji} ${customer.name}: "Why is this so slow?" 😕`);
        updateBaristaFace('😓');
    } else {
        updateNarration(`${customer.emoji} ${customer.name}: "Wow, that was fast!" 😊`);
        updateBaristaFace('😄');
    }
    
    await sleep(1000);
    
    // Complete
    servedCount++;
    totalTime += lookupTime;
    updateMetrics();
    
    // Hide customer
    currentCustomerDiv.style.display = 'none';
    updateScreenStatus('Ready');
    updateBaristaFace('😊');
    updateBaristaStatus('Next customer!');
}

// Update Functions
function updateBaristaFace(emoji) {
    const face = document.querySelector('.barista-face');
    face.textContent = emoji;
    
    if (emoji === '😤' || emoji === '😰' || emoji === '😓') {
        face.classList.add('frustrated');
        setTimeout(() => face.classList.remove('frustrated'), 500);
    } else if (emoji === '😄' || emoji === '😊') {
        face.classList.add('happy');
        setTimeout(() => face.classList.remove('happy'), 500);
    }
}

function updateBaristaStatus(status) {
    document.getElementById('baristaStatus').textContent = status;
}

function updateScreenStatus(status) {
    document.getElementById('screenStatus').textContent = status;
}

function updateNarration(text) {
    const narration = document.getElementById('narration');
    narration.textContent = text;
    narration.classList.add('highlight');
    setTimeout(() => narration.classList.remove('highlight'), 500);
}

function updateMetrics() {
    document.getElementById('served').textContent = servedCount;
    const avgTime = servedCount > 0 ? Math.round(totalTime / servedCount) : 0;
    document.getElementById('avgTime').textContent = avgTime + 'ms';
    
    // Update mood based on average time
    let mood = '😊';
    if (avgTime > 30) mood = '😤';
    else if (avgTime > 10) mood = '😐';
    else mood = '😄';
    
    document.getElementById('mood').textContent = mood;
}

function showFinalResults() {
    const avgTime = Math.round(totalTime / servedCount);
    
    if (scenario === 'without') {
        updateNarration(
            `😤 Demo Complete! Average wait: ${avgTime}ms per customer. ` +
            `Sarah is exhausted from the slow system! Try "WITH Cache" to see the difference! ⚡`
        );
        updateBaristaFace('😫');
        updateBaristaStatus('So tired...');
    } else {
        updateNarration(
            `🎉 Demo Complete! Average wait: ${avgTime}ms per customer. ` +
            `Sarah is happy! Customers are happy! Everyone wins with caching! 😄`
        );
        updateBaristaFace('🎉');
        updateBaristaStatus('Great day!');
    }
}

// Reset Demo
function resetDemo() {
    isRunning = false;
    servedCount = 0;
    totalTime = 0;
    currentCustomerIndex = 0;
    customers = [];
    
    document.getElementById('queue').innerHTML = '';
    document.getElementById('currentCustomer').style.display = 'none';
    document.getElementById('served').textContent = '0';
    document.getElementById('avgTime').textContent = '0ms';
    document.getElementById('mood').textContent = '😊';
    
    updateBaristaFace('😊');
    updateBaristaStatus('Ready to serve!');
    updateScreenStatus('Ready');
    updateNarration('Click "Start Demo" to see the magic! ✨');
}

// Utility
function sleep(ms) {
    return new Promise(resolve => setTimeout(resolve, ms));
}

// Initialize on load
window.onload = init;
