---
id: os-concurrency-002
slug: locks-races-deadlocks
title: Locks, races & deadlocks
topic: os-concurrency
format: quiz
level: senior
tags: [deadlock, locking, lock-free, cpu-cache]
estimated_minutes: 3
questions:
  - prompt: Which of these is NOT one of the four Coffman conditions required for deadlock?
    kind: mcq
    options: ["Starvation", "Mutual exclusion", "Hold and wait", "No preemption"]
    answer: "Starvation"
    explanation: >-
      The four conditions are mutual exclusion, hold and wait, no preemption, and circular wait.
      Break any one of them and deadlock is impossible. Starvation is a different liveness problem.
  - prompt: What is the simplest common technique to prevent deadlock when code must take several locks?
    kind: mcq
    options:
      - "Always acquire locks in one global, consistent order"
      - "Use more threads"
      - "Make every lock reentrant"
      - "Increase the lock timeout"
    answer: "Always acquire locks in one global, consistent order"
    explanation: >-
      A global lock order (e.g. by account ID when transferring money) makes circular wait
      impossible. Reentrancy doesn't help across different locks, and timeouts only turn deadlocks
      into retries.
  - prompt: Two threads update different counters that happen to sit in the same 64-byte cache line, and throughput collapses. What is this?
    kind: mcq
    options: ["False sharing", "Priority inversion", "Livelock", "The ABA problem"]
    answer: "False sharing"
    explanation: >-
      The cache-coherence protocol works per line, so each write invalidates the other core's copy
      and the line ping-pongs between cores. Pad or align hot per-thread data to separate cache lines.
  - prompt: >-
      A high-priority task waits on a lock held by a low-priority task, which keeps getting preempted
      by a medium-priority task. Name this problem.
    kind: short
    answer: "priority inversion"
    accept: ["inversion of priority"]
    explanation: >-
      This famously reset the Mars Pathfinder lander. The fix is priority inheritance: the lock holder
      temporarily runs at the waiter's priority. Priority ceiling protocols also work.
  - prompt: >-
      In a lock-free stack, thread 1 reads top = A (next = B) and is preempted. Thread 2 pops A, pops B
      and pushes A back. Thread 1's compare-and-swap(top, A, B) succeeds and corrupts the stack.
      What is this called?
    kind: mcq
    options: ["The ABA problem", "False sharing", "A torn read", "Deadlock"]
    answer: "The ABA problem"
    explanation: >-
      CAS only checks that the value is the same, not that nothing happened in between. Fixes include
      tagged/versioned pointers (double-width CAS), hazard pointers, or epoch-based reclamation.
      Garbage-collected languages avoid the memory-reuse variant.
---

Concurrency bugs that every senior engineer has debugged at 2 a.m.
