---
id: os-concurrency-005
slug: memory-paging-caches
title: Memory, paging & CPU caches
topic: os-concurrency
format: quiz
level: senior
tags: [virtual-memory, cpu-cache, false-sharing, oom]
estimated_minutes: 3
questions:
  - prompt: Two threads update two different counters that sit next to each other in memory, and scaling is terrible. What is the likely cause?
    kind: mcq
    options: ["False sharing on the same cache line", "A deadlock", "Page faults", "Priority inversion"]
    answer: "False sharing on the same cache line"
    explanation: >-
      CPU caches work in lines, typically 64 bytes. If both counters live on one line, every write
      by one core invalidates the other core's copy, and the line bounces between cores. Padding or
      aligning each counter to its own line fixes it.
  - prompt: Iterating a large 2D array row by row is much faster than column by column in C. Why?
    kind: mcq
    options:
      - "Row-major layout makes row-wise access sequential and cache friendly"
      - "The compiler can't optimise column loops"
      - "Columns are stored on disk"
      - "Row access avoids bounds checks"
    answer: "Row-major layout makes row-wise access sequential and cache friendly"
    explanation: >-
      C stores rows contiguously, so walking a row uses every byte of each fetched cache line and the
      hardware prefetcher keeps up. Walking a column jumps a whole row each step, so almost every
      access is a cache miss.
  - prompt: Which hardware cache stores recent virtual-to-physical address translations?
    kind: short
    answer: "TLB"
    accept: ["translation lookaside buffer"]
    explanation: >-
      The translation lookaside buffer avoids walking the page tables on every memory access. TLB
      misses hurt workloads that touch memory randomly across large heaps; huge pages (2 MB or 1 GB)
      cover more memory per entry and reduce them.
  - prompt: A container is killed with exit code 137 and no stack trace. What most likely happened?
    kind: mcq
    options:
      - "It hit its memory limit and the kernel OOM killer sent SIGKILL"
      - "It segfaulted"
      - "Its health check failed once"
      - "It ran out of disk"
    answer: "It hit its memory limit and the kernel OOM killer sent SIGKILL"
    explanation: >-
      137 = 128 + 9, meaning it was killed by SIGKILL, which can't be caught, so there are no logs
      from the process. In containers this is usually the cgroup memory limit. Check `OOMKilled` in
      the container status, then look at heap size, leaks or a runtime unaware of the limit.
  - prompt: After fork(), why doesn't the child immediately double the memory used?
    kind: mcq
    options:
      - "Pages are shared copy-on-write until one process writes to them"
      - "The child starts with an empty address space"
      - "The kernel compresses the child's memory"
      - "fork() only copies the stack"
    answer: "Pages are shared copy-on-write until one process writes to them"
    explanation: >-
      Both processes map the same physical pages, marked read-only. The first write to a page faults
      and copies just that page. Redis uses this for background snapshots, which is also why its
      memory can spike when there are many writes during a save.
---

Where performance goes when the code looks fine.
