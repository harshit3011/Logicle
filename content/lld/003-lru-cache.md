---
id: lld-003
slug: lru-cache
title: Design a thread-safe LRU cache
topic: lld
format: design
level: mid
tags: [lru, hash-map, linked-list, concurrency]
estimated_minutes: 25
hints:
  - Get and put must both be O(1). Which two structures together give you O(1) lookup and O(1) "move to most recent"?
  - Why does a doubly linked list beat a singly linked one here? Think about removing a node you found through the map.
  - One big lock is correct but serialises every read. Note that a get also writes (it moves the node). What could you do if lock contention showed up in profiles?
key_points:
  - Combines a hash map (key to node) with a doubly linked list ordered by recency
  - Get moves the node to the front, and put inserts at the front and evicts from the tail when full
  - Uses sentinel head/tail nodes (or careful null handling) so unlinking is O(1) and bug-free
  - Recognises that get mutates recency, so even reads need a lock (or a concurrent design)
  - Mentions sharding into N independent LRUs, or an approximate policy, to reduce lock contention
  - Covers extensions such as TTL per entry, size-based capacity, and eviction callbacks
---

Design an in-memory LRU (least recently used) cache class for a single service.

### Requirements
- `get(key)` returns the value or "missing", and marks the key as most recently used.
- `put(key, value)` inserts or updates. When the cache is at capacity, evict the least recently
  used entry first.
- Both operations in O(1) average time.
- Safe to call from many threads at once.

### Follow-ups to consider
- Entries that expire after a TTL.
- Capacity measured in bytes rather than entry count.
- A callback when an entry is evicted (e.g. to close a resource).

## Reference answer

**Structures.** A `HashMap<K, Node>` for O(1) lookup, plus a **doubly linked list** of nodes in
recency order (head = most recent, tail = least recent). Each node holds `key, value, prev, next`.
The key is stored in the node so eviction from the tail can also delete it from the map.

```
class LRUCache<K, V> {
  int capacity; Map<K, Node> map; Node head, tail;   // sentinels
  V get(K k) { n = map.get(k); if n == null return MISSING; moveToFront(n); return n.value; }
  void put(K k, V v) {
    n = map.get(k);
    if n != null { n.value = v; moveToFront(n); return; }
    if map.size() == capacity { lru = tail.prev; unlink(lru); map.remove(lru.key); onEvict(lru); }
    n = new Node(k, v); insertAfter(head, n); map.put(k, n);
  }
}
```

**Why doubly linked.** You reach a node through the map, then need to unlink it. With `prev` and
`next` pointers that is O(1); a singly linked list would need an O(n) walk to find the
predecessor. Sentinel `head` and `tail` nodes remove every "is this the first/last node?" special
case.

**Thread safety.** `get` changes the list, so a read-write lock doesn't help much: every operation
is a write. The simple, correct version wraps both methods in one mutex. If contention matters:
- **Shard** the cache: hash the key to one of N independent LRUs, each with its own lock. Recency is
  then per shard, which is nearly always fine.
- Use an approximate policy (sampled LRU like Redis, or CLOCK) or a buffered design (record
  accesses in a lock-free buffer and apply them in batches, as Caffeine does).

**Extensions.**
- *TTL:* store `expiresAt` per node and treat an expired node as missing on `get` (lazy expiry),
  optionally with a periodic sweep.
- *Byte capacity:* track `currentBytes` and evict from the tail until the new entry fits.
- *Eviction callback:* call it outside the lock if it might be slow or re-enter the cache.
