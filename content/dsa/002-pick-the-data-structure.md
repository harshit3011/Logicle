---
id: dsa-002
slug: pick-the-data-structure
title: Pick the data structure
topic: dsa
format: quiz
level: mid
tags: [heaps, tries, hashing, probabilistic, graphs]
estimated_minutes: 3
questions:
  - prompt: You need the k largest items from a stream of n items in O(n log k) time and O(k) memory. What do you use?
    kind: mcq
    options: ["A min-heap of size k", "A max-heap of all n items", "A sorted array", "A hash map"]
    answer: "A min-heap of size k"
    explanation: >-
      Keep the k best seen so far in a min-heap. Each new item is compared against the smallest of
      them (the root) and replaces it if bigger, at O(log k) per item. A max-heap of everything needs
      O(n) memory.
  - prompt: Autocomplete — you need to quickly find all dictionary words that start with a given prefix.
    kind: mcq
    options: ["A trie", "A hash set", "A min-heap", "A stack"]
    answer: "A trie"
    explanation: >-
      A trie walks the prefix in O(len(prefix)) and then enumerates the subtree. A hash set can only
      answer exact-match lookups. (A sorted array with binary search for the range also works.)
  - prompt: Which combination gives an LRU cache with O(1) get and put?
    kind: mcq
    options:
      - "Hash map + doubly linked list"
      - "Binary search tree"
      - "Min-heap keyed by last access time"
      - "Array + binary search"
    answer: "Hash map + doubly linked list"
    explanation: >-
      The map finds a node in O(1). The doubly linked list moves it to the front and evicts from the
      tail in O(1). A heap would make every access O(log n).
  - prompt: You need a probabilistic set membership test with no false negatives and a tunable false-positive rate. What is it?
    kind: mcq
    options: ["Bloom filter", "Skip list", "Count-min sketch", "HyperLogLog"]
    answer: "Bloom filter"
    explanation: >-
      A Bloom filter sets k bits per item, so "maybe present" can be wrong but "definitely absent"
      never is. It's used to skip disk reads in LSM trees (RocksDB, Cassandra). Count-min estimates
      frequencies; HyperLogLog estimates cardinality.
  - prompt: Name the data structure Kruskal's algorithm uses to check whether two vertices are already connected and to merge components in near-constant amortized time.
    kind: short
    answer: "union-find"
    accept: ["union find", "disjoint set", "disjoint-set", "disjoint sets", "disjoint set union", "dsu"]
    explanation: >-
      Union-find (disjoint-set union) with path compression and union by rank runs in O(α(n)) amortized
      per operation, where α is the inverse Ackermann function and effectively constant.
---

Right structure, right complexity.
