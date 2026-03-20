# Phase 1: Caching Fundamentals - Theory Notes

## What is Caching?

> "There are only two hard things in Computer Science: cache invalidation and naming things." - Phil Karlton

**Simple Definition**: A cache is a fast temporary storage that keeps frequently accessed data close to where it's needed, so you don't have to fetch it from a slower source (like a database) every time.

**Real-World Analogy**: 
Think of your desk vs your filing cabinet. You keep frequently used papers on your desk (cache) for quick access, while less-used documents stay in the filing cabinet (database). It's faster to grab from your desk than walk to the cabinet!

---

## Key Concepts

### 1. Locality of Reference
**Principle**: "Recently requested data is likely to be requested again"

**Coffee Shop Example**:
- Customer John orders a latte every morning at 8 AM
- Instead of looking up John's loyalty points in the database each time, we cache it
- Next time John orders (likely within minutes), we get his data instantly from cache

### 2. Cache Hit vs Cache Miss

**Cache Hit** ✅
- Data found in cache
- Fast response (1-5ms)
- Like finding the paper on your desk

**Cache Miss** ❌
- Data NOT in cache
- Must fetch from database (20-50ms)
- Like walking to the filing cabinet
- After fetching, we store it in cache for next time

**Types of Cache Hits**:
- **Hot Cache**: Data in fastest memory (L1) - super fast!
- **Warm Cache**: Data in medium-speed memory (L2/L3) - pretty fast
- **Cold Cache**: Data in slower cache levels - still faster than database

---

## Cache Invalidation Strategies

### 1. Write-Through Cache
```
User → Cache → Database (simultaneously)
```
**When to use**: When you need strong consistency
**Trade-off**: Slower writes, but cache always matches database

**Coffee Shop Example**: When updating loyalty points, write to both cache and database at the same time.

### 2. Write-Around Cache
```
User → Database (bypass cache)
```
**When to use**: When data is written once and rarely read
**Trade-off**: First read after write will be slow (cache miss)

**Coffee Shop Example**: Recording a one-time transaction that won't be queried again.

### 3. Write-Back Cache
```
User → Cache (fast response)
Cache → Database (later, asynchronously)
```
**When to use**: When you need fast writes
**Trade-off**: Risk of data loss if cache crashes before syncing

**Coffee Shop Example**: Quick loyalty point updates during rush hour, sync to database later.

---

## Eviction Policies (What to Remove When Cache is Full)

### LRU (Least Recently Used) ⭐ Most Common
**Rule**: Remove the item that hasn't been used for the longest time

**Example**:
```
Cache (max 3 items):
1. Access: John → [John]
2. Access: Sarah → [John, Sarah]
3. Access: Mike → [John, Sarah, Mike]
4. Access: John → [Sarah, Mike, John] (John moved to front)
5. Access: Alice → [Mike, John, Alice] (Sarah evicted - least recently used)
```

### Other Policies:
- **FIFO**: Remove oldest item (regardless of usage)
- **LFU**: Remove least frequently used item
- **Random**: Remove random item (simple but less efficient)

**We'll implement LRU in Phase 1** because it's industry standard and performs well for most use cases.

---

## When to Use Caching

### ✅ Good Use Cases:
- **Read-heavy workloads**: More reads than writes (90% reads, 10% writes)
- **Expensive queries**: Complex database queries that take time
- **Frequently accessed data**: Same data requested repeatedly
- **Relatively static data**: Data that doesn't change often

### ❌ Bad Use Cases:
- **Write-heavy workloads**: More writes than reads
- **Highly random access**: Every request is for different data
- **Frequently changing data**: Cache becomes stale immediately
- **Cache as slow as database**: No performance benefit

---

## Performance Benefits

### Without Cache:
```
Request → Database (50ms) → Response
Every request: 50ms
```

### With Cache (85% hit rate):
```
Request → Cache Hit (2ms) → Response     [85% of requests]
Request → Cache Miss → Database (50ms)   [15% of requests]

Average: (0.85 × 2ms) + (0.15 × 50ms) = 9.2ms
Performance improvement: 5.4x faster!
```

---

## LRU Cache Implementation: HashMap + Doubly Linked List

### Why This Data Structure?

To implement LRU efficiently, we need:
1. **Fast lookups** - O(1) time to check if key exists
2. **Fast updates** - O(1) time to mark item as "recently used"
3. **Fast eviction** - O(1) time to remove least recently used item

**Solution**: Combine HashMap + Doubly Linked List!

### The Data Structure

```
HashMap (for O(1) lookups)
┌─────────────────────────────────────┐
│ Key    →  Pointer to Node           │
├─────────────────────────────────────┤
│ "john"  →  [Node: John's data]      │
│ "sarah" →  [Node: Sarah's data]     │
│ "mike"  →  [Node: Mike's data]      │
└─────────────────────────────────────┘
         ↓
         Points to nodes in the list

Doubly Linked List (for O(1) reordering)
┌──────────────────────────────────────────────────────────┐
│  HEAD                                              TAIL   │
│   ↓                                                  ↓    │
│  [John] ←→ [Sarah] ←→ [Mike]                             │
│  (MRU)                         (LRU)                      │
│  Most Recently Used            Least Recently Used        │
└──────────────────────────────────────────────────────────┘
```

### How It Works: Step-by-Step Example

**Initial State** (Cache capacity: 3)
```
HashMap: {}
List: HEAD ←→ TAIL (empty)
```

---

**Step 1: Access "John" (Cache Miss)**
```
HashMap: {"john" → Node1}
List: HEAD ←→ [John] ←→ TAIL
              (MRU)
```
- Not in cache → fetch from database
- Add to HashMap
- Add to front of list (most recently used)

---

**Step 2: Access "Sarah" (Cache Miss)**
```
HashMap: {"john" → Node1, "sarah" → Node2}
List: HEAD ←→ [Sarah] ←→ [John] ←→ TAIL
              (MRU)              (LRU)
```
- Not in cache → fetch from database
- Add to HashMap
- Add to front of list

---

**Step 3: Access "Mike" (Cache Miss)**
```
HashMap: {"john" → Node1, "sarah" → Node2, "mike" → Node3}
List: HEAD ←→ [Mike] ←→ [Sarah] ←→ [John] ←→ TAIL
              (MRU)                        (LRU)
```
- Cache is now full (3/3 items)

---

**Step 4: Access "John" (Cache Hit!)**
```
HashMap: {"john" → Node1, "sarah" → Node2, "mike" → Node3}
List: HEAD ←→ [John] ←→ [Mike] ←→ [Sarah] ←→ TAIL
              (MRU)                        (LRU)
```
- Found in HashMap → O(1) lookup ✓
- Move John to front of list → O(1) reorder ✓
- Sarah is now least recently used

---

**Step 5: Access "Alice" (Cache Miss + Eviction)**
```
HashMap: {"john" → Node1, "alice" → Node4, "mike" → Node3}
         (Sarah removed)
List: HEAD ←→ [Alice] ←→ [John] ←→ [Mike] ←→ TAIL
              (MRU)                        (LRU)
```
- Cache is full → must evict
- Remove Sarah (at tail = LRU) → O(1) removal ✓
- Remove Sarah from HashMap → O(1) deletion ✓
- Add Alice to front → O(1) insertion ✓

---

### Visual Representation of Operations

**GET Operation (Cache Hit)**
```
1. Lookup in HashMap: O(1)
   ┌─────────────┐
   │ HashMap     │
   │ "john" → ●  │ ← Found!
   └─────────────┘

2. Move to front of list: O(1)
   Before: HEAD ←→ [Mike] ←→ [John] ←→ [Sarah] ←→ TAIL
   After:  HEAD ←→ [John] ←→ [Mike] ←→ [Sarah] ←→ TAIL
                   (MRU)
```

**PUT Operation (Cache Full)**
```
1. Check if key exists: O(1)
   HashMap lookup

2. If cache full, evict LRU: O(1)
   Remove tail node from list
   Remove from HashMap

3. Add new item: O(1)
   Add to HashMap
   Add to front of list
```

---

### Why Doubly Linked List?

**Doubly Linked** (we use this ✓)
```
[Node A] ←→ [Node B] ←→ [Node C]
   ↑           ↑           ↑
  prev       prev        prev
  next       next        next
```
- Can traverse both directions
- Can remove node in O(1) if we have pointer to it
- Can move node to front in O(1)

**Singly Linked** (not suitable ✗)
```
[Node A] → [Node B] → [Node C]
```
- Can only traverse forward
- Removing node requires traversing from head: O(n)
- Moving node to front requires finding previous node: O(n)

---

### Node Structure

Each node in the doubly linked list contains:
```go
type Node struct {
    Key   string      // "john"
    Value interface{} // Customer data
    Prev  *Node       // Pointer to previous node
    Next  *Node       // Pointer to next node
    
    // Optional: for TTL support
    ExpiresAt time.Time
}
```

### Cache Structure

```go
type LRUCache struct {
    capacity int                    // Max items (e.g., 1000)
    cache    map[string]*Node       // HashMap for O(1) lookup
    head     *Node                  // Dummy head (MRU side)
    tail     *Node                  // Dummy tail (LRU side)
    
    // Thread safety
    mutex    sync.RWMutex
    
    // Metrics
    hits     int64
    misses   int64
}
```

---

### Time Complexity Summary

| Operation | Time Complexity | Why |
|-----------|----------------|-----|
| GET (hit) | O(1) | HashMap lookup + move to front |
| GET (miss) | O(1) | HashMap lookup only |
| PUT | O(1) | HashMap insert + add to front |
| Evict | O(1) | Remove tail + HashMap delete |
| Move to front | O(1) | Pointer manipulation |

**All operations are O(1)** - this is why LRU cache is so efficient!

---

### Real-World Performance

For a cache with 10,000 items:
- **Array-based LRU**: O(n) = 10,000 operations to find and move
- **HashMap + Doubly Linked List**: O(1) = 1 operation

**Performance difference**: 10,000x faster! 🚀

---

## What We're Building in Phase 1

**Project**: Coffee Shop Loyalty Cache

**Features**:
1. In-memory cache (HashMap + Doubly Linked List)
2. LRU eviction policy
3. TTL (Time-To-Live) support
4. Thread-safe (multiple customers at once)
5. Metrics (hit rate, miss rate, latency)
6. HTTP API to interact with cache
7. Visual dashboard

**Tech Stack**:
- Language: Go (great for concurrency)
- Storage: In-memory (no external dependencies yet)
- API: HTTP REST endpoints
- Dashboard: Simple HTML/CSS/JS

---

## Success Criteria

After Phase 1, you'll understand:
- ✅ Why caching improves performance
- ✅ How LRU eviction works
- ✅ When to use caching (and when not to)
- ✅ How to measure cache effectiveness (hit rate)
- ✅ Trade-offs between different strategies

And you'll have built:
- ✅ Working cache implementation
- ✅ Visual demo showing 20x+ performance improvement
- ✅ Metrics dashboard
- ✅ Stakeholder-ready presentation

---

## Next Steps

1. ✅ Theory complete (you just read this!)
2. ⏭️ Set up Go project structure
3. ⏭️ Implement cache with TDD
4. ⏭️ Build HTTP API
5. ⏭️ Create visual dashboard
6. ⏭️ Run demo and measure results

Ready to start coding? 🚀
