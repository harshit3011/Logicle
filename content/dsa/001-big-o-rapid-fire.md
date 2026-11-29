---
id: dsa-001
slug: big-o-rapid-fire
title: Big-O rapid fire
topic: dsa
format: quiz
level: junior
tags: [complexity, sorting, heaps, linked-lists]
estimated_minutes: 3
questions:
  - prompt: What is the average-case time for a lookup in a hash table?
    kind: mcq
    options: ["O(1)", "O(log n)", "O(n)", "O(n log n)"]
    answer: "O(1)"
    explanation: >-
      A good hash function and a bounded load factor give expected O(1). The worst case is O(n) when
      everything collides, which is why some implementations (e.g. Java's HashMap) turn long
      buckets into trees.
  - prompt: What is the time complexity of binary search on a sorted array of n elements?
    kind: mcq
    options: ["O(log n)", "O(1)", "O(n)", "O(√n)"]
    answer: "O(log n)"
    explanation: Each comparison halves the remaining range, so it takes at most ⌈log₂(n+1)⌉ steps.
  - prompt: Building a binary heap from n unsorted elements using bottom-up heapify takes...
    kind: mcq
    options: ["O(n)", "O(n log n)", "O(log n)", "O(n²)"]
    answer: "O(n)"
    explanation: >-
      Most nodes sit near the bottom and sift down only a short distance. Summing the heights gives
      O(n), better than inserting n items one by one at O(n log n). It's a classic interview trap.
  - prompt: "What is quicksort's worst-case time complexity with a naive pivot (always the first element)? Answer in Big-O, e.g. O(n)."
    kind: short
    answer: "O(n^2)"
    accept: ["O(n²)", "O(n*n)", "n^2", "n²", "O(n2)", "quadratic"]
    explanation: >-
      An already-sorted input makes every partition maximally unbalanced (sizes 0 and n−1), giving
      n + (n−1) + ... = O(n²). Random or median-of-three pivots make that vanishingly unlikely, and
      introsort falls back to heapsort.
  - prompt: How do you detect a cycle in a singly linked list using O(1) extra space?
    kind: mcq
    options:
      - "Floyd's tortoise and hare (slow and fast pointers)"
      - "Store visited nodes in a hash set"
      - "Sort the nodes by address"
      - "Breadth-first search"
    answer: "Floyd's tortoise and hare (slow and fast pointers)"
    explanation: >-
      The fast pointer moves 2 steps per iteration and the slow pointer 1, so they meet if and only if
      there's a cycle. Resetting one pointer to the head and stepping both by 1 then finds the cycle's
      start. A hash set works but needs O(n) space.
---

Warm-up: five complexity questions, 30 seconds each.
