# LRU Cache Visualizer Guide

## 🔍 Real-Time Internal Structure Visualization

**URL**: http://localhost:8080/visualizer

This visualizer shows exactly how the LRU cache works internally - the HashMap and Doubly Linked List in action!

---

## 📊 What You'll See

### 1. HashMap Section
Shows the HashMap that provides O(1) lookups:
- **Key**: customer:123
- **Value**: Customer data (name, points)
- **Pointer**: Visual indicator that it points to a node in the list

### 2. Doubly Linked List Section
Shows the actual LRU order:
- **HEAD** (dummy node) → Most Recently Used side
- **Actual nodes** in LRU order
- **TAIL** (dummy node) → Least Recently Used side

**Color Coding**:
- 🟢 **Green border**: MRU (Most Recently Used) - First node
- 🔴 **Red border**: LRU (Least Recently Used) - Last node
- ⚪ **White**: Middle nodes
- ⚫ **Gray**: Dummy HEAD/TAIL nodes

### 3. Live Metrics
- Cache Size: Current / Maximum (5)
- Hits: Successful cache lookups
- Misses: Failed lookups (had to fetch from DB)
- Hit Rate: Percentage of hits

### 4. Action Log
Real-time log of every operation:
- 🟢 Cache HIT
- 🟠 Cache MISS
- 🔴 Eviction
- 🔵 Info messages

---

## 🎮 How to Use

### Manual Mode

1. **Enter Customer ID**: Type any number (e.g., 123)
2. **Click "Lookup Customer"** or press Enter
3. **Watch the magic**:
   - First time: Cache MISS → Added to cache at MRU position
   - Second time: Cache HIT → Moved to MRU position
   - When full: LRU node gets evicted

### Auto Demo Mode

Click **"Auto Demo"** to watch an automated sequence:
- Looks up 10 customers
- Shows cache hits and misses
- Demonstrates eviction when cache is full
- Shows how frequently accessed items stay in cache

---

## 🎓 Learning Scenarios

### Scenario 1: First Access (Cache Miss)

```
1. Enter customer ID: 123
2. Click "Lookup Customer"

What happens:
- HashMap: Empty → Adds entry for customer:123
- List: HEAD → [customer:123 (MRU)] → TAIL
- Log: "CACHE MISS: Fetching from database..."
- Log: "Added Customer 123 to cache"
```

### Scenario 2: Second Access (Cache Hit)

```
1. Enter same customer ID: 123
2. Click "Lookup Customer"

What happens:
- HashMap: Finds customer:123 instantly (O(1))
- List: Node already at MRU, stays there
- Log: "CACHE HIT: Customer 123 found in cache!"
- Stats: Hits +1
```

### Scenario 3: Multiple Customers

```
1. Lookup: 101, 102, 103, 104, 105

Result:
- Cache is now FULL (5/5)
- List: HEAD → [105] → [104] → [103] → [102] → [101 (LRU)] → TAIL
- All are cache misses (first time)
```

### Scenario 4: Eviction

```
1. Cache is full: 101, 102, 103, 104, 105
2. Lookup: 106 (new customer)

What happens:
- Cache is full → Must evict
- Evicts: 101 (at LRU position)
- Adds: 106 (at MRU position)
- List: HEAD → [106 (MRU)] → [105] → [104] → [103] → [102 (LRU)] → TAIL
- Log: "EVICTED: customer:101 (LRU - Least Recently Used)"
```

### Scenario 5: LRU Order Update

```
1. Cache: 106, 105, 104, 103, 102
2. Access: 102 (currently at LRU)

What happens:
- Cache HIT!
- 102 moves from LRU to MRU
- List: HEAD → [102 (MRU)] → [106] → [105] → [104] → [103 (LRU)] → TAIL
- Log: "Moved customer:102 to MRU position"
```

---

## 💡 Key Concepts Demonstrated

### 1. O(1) Lookup (HashMap)
- Instant lookup regardless of cache size
- HashMap provides direct access to node

### 2. O(1) Reordering (Doubly Linked List)
- Moving node to front is instant
- No need to traverse the list
- Prev/Next pointers make it possible

### 3. O(1) Eviction
- Always remove from tail (LRU)
- No searching needed
- Constant time operation

### 4. LRU Policy
- Most recently used items stay in cache
- Least recently used items get evicted
- Automatic and efficient

---

## 🎯 Teaching Points

### For Non-Technical Audiences

**The Problem**:
> "We can only remember 5 customers at a time. Who do we forget?"

**The Solution**:
> "Forget the customer we haven't seen in the longest time (LRU)"

**Why It Works**:
> "Customers who come often stay in memory. One-time visitors get forgotten."

### For Technical Audiences

**Data Structure**:
- HashMap: O(1) lookup by key
- Doubly Linked List: O(1) reordering and eviction
- Combined: All operations are O(1)

**Algorithm**:
1. On GET: Check HashMap → Move node to front
2. On PUT: Add to HashMap → Add node to front → Evict tail if full
3. On Eviction: Remove tail node → Remove from HashMap

---

## 🔬 Experiments to Try

### Experiment 1: Hit Rate
```
1. Clear cache
2. Lookup: 101, 102, 103, 101, 102, 103, 101, 102, 103
3. Observe: High hit rate (66.7%)
4. Conclusion: Repeated access = high hit rate
```

### Experiment 2: Eviction Pattern
```
1. Fill cache: 101, 102, 103, 104, 105
2. Access: 101 (moves to MRU)
3. Add new: 106
4. Observe: 102 gets evicted (not 101!)
5. Conclusion: Recent access protects from eviction
```

### Experiment 3: Capacity Impact
```
1. Note: Capacity is 5
2. Add 10 different customers
3. Observe: Only last 5 remain
4. Conclusion: Cache size limits what we can remember
```

---

## 🎨 Visual Indicators

### HashMap Highlights
- **Blue background**: Normal entry
- **Green background + pulse**: Just accessed (cache hit)

### List Node Highlights
- **Green border + glow**: MRU (Most Recently Used)
- **Red border + glow**: LRU (Least Recently Used)
- **Bounce animation**: Just accessed or added

### Log Colors
- 🟢 **Green**: Cache HIT (success!)
- 🟠 **Orange**: Cache MISS (need to fetch)
- 🔴 **Red**: Eviction (removed from cache)
- 🔵 **Blue**: Info (general operations)

---

## 📱 Responsive Design

Works on:
- Desktop (best experience)
- Tablet (horizontal scroll for list)
- Mobile (vertical layout)

---

## 🐛 Troubleshooting

### Visualizer not updating?
- Check browser console for errors
- Refresh the page
- Try a different browser

### Want to see more nodes?
- Edit `CACHE_CAPACITY` in `lru-visualizer.js`
- Default is 5 for clarity
- Can increase to 10 or more

### Animations too fast/slow?
- Edit `sleep()` durations in JavaScript
- Adjust animation speeds in CSS

---

## 🎓 Learning Outcomes

After using the visualizer, you'll understand:

1. **How HashMap provides O(1) lookup**
   - Direct access by key
   - No searching needed

2. **How Doubly Linked List maintains LRU order**
   - MRU at head, LRU at tail
   - Easy to move nodes
   - Easy to evict tail

3. **Why this combination is powerful**
   - All operations are O(1)
   - Efficient memory usage
   - Industry-standard approach

4. **How LRU policy works in practice**
   - Frequently accessed items stay
   - Rarely accessed items leave
   - Automatic optimization

---

## 🚀 Next Steps

After mastering the visualizer:
1. Try the [Interactive Story Demo](/demo) for real-world context
2. Review the [Theory Notes](THEORY_NOTES.md) for deeper understanding
3. Explore the [actual code](pkg/cache/lru.go) implementation
4. Move to Phase 2 for distributed caching with Redis

---

**Created**: March 12, 2026  
**URL**: http://localhost:8080/visualizer  
**Capacity**: 5 customers (configurable)
