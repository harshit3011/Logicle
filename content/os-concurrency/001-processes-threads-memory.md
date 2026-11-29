---
id: os-concurrency-001
slug: processes-threads-memory
title: Processes, threads & memory
topic: os-concurrency
format: quiz
level: junior
tags: [processes, threads, virtual-memory, unix]
estimated_minutes: 3
questions:
  - prompt: What do threads of the same process share?
    kind: mcq
    options: ["The heap and address space", "Their stacks", "Their program counters", "Their CPU registers"]
    answer: "The heap and address space"
    explanation: >-
      Threads share the process's address space (code, heap, globals, open files). Each thread has its
      own stack, registers and program counter, which is why shared heap data needs synchronization.
  - prompt: A page fault occurs when...
    kind: mcq
    options:
      - "A process accesses a virtual page that isn't currently mapped to physical memory"
      - "The CPU misses in its L1 cache"
      - "A process divides by zero"
      - "Two threads write the same variable"
    answer: "A process accesses a virtual page that isn't currently mapped to physical memory"
    explanation: >-
      The MMU traps to the kernel, which may load the page from disk or swap (major fault), map an
      already-resident page such as a copy-on-write or zero page (minor fault), or kill the process
      for an invalid access (segfault).
  - prompt: Which Unix system call creates a new process by duplicating the calling process?
    kind: short
    answer: "fork"
    accept: ["fork()"]
    explanation: >-
      fork() clones the caller (cheaply, using copy-on-write pages). The child usually calls exec()
      to replace itself with a new program. posix_spawn/vfork are lighter-weight alternatives.
  - prompt: Why is a context switch between threads of the same process usually cheaper than one between processes?
    kind: mcq
    options:
      - "The address space doesn't change, so page tables and TLB entries stay valid"
      - "Threads have no registers to save"
      - "The kernel isn't involved in thread switches"
      - "Threads share a single stack"
    answer: "The address space doesn't change, so page tables and TLB entries stay valid"
    explanation: >-
      Switching processes means switching page tables, which can flush or invalidate TLB entries and
      loses cache warmth. Kernel threads still need a kernel context switch and register saves; they
      just avoid the address-space change.
  - prompt: What is a zombie process?
    kind: mcq
    options:
      - "A process that has exited but hasn't yet been reaped by its parent with wait()"
      - "A process stuck in an infinite loop"
      - "A process whose parent has exited"
      - "A process swapped out to disk"
    answer: "A process that has exited but hasn't yet been reaped by its parent with wait()"
    explanation: >-
      The kernel keeps the process table entry so the parent can read its exit status. A process
      whose parent died is an *orphan* instead; it gets adopted by init or a subreaper, which reaps it.
---

The fundamentals behind every "how does this actually run?" question.
