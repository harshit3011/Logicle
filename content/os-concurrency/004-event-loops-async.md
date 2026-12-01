---
id: os-concurrency-004
slug: event-loops-and-async-io
title: Event loops & async I/O
topic: os-concurrency
format: quiz
level: mid
tags: [event-loop, async, epoll, nodejs]
estimated_minutes: 3
questions:
  - prompt: In Node.js, a request handler runs a 2-second synchronous JSON parse. What happens to other requests meanwhile?
    kind: mcq
    options:
      - "They all wait, because the single event loop thread is blocked"
      - "They run on other threads automatically"
      - "They are dropped with an error"
      - "Node pauses the parse to serve them"
    answer: "They all wait, because the single event loop thread is blocked"
    explanation: >-
      JavaScript callbacks run on one thread. Any long synchronous work blocks every other request
      until it finishes. Move CPU-heavy work to worker threads or another service, or split it into
      chunks.
  - prompt: Which Linux API lets one thread wait efficiently for readiness on thousands of sockets?
    kind: short
    answer: "epoll"
    accept: ["epoll_wait"]
    explanation: >-
      epoll registers interest in many file descriptors and returns only the ready ones, in O(ready)
      rather than O(all) like select/poll. kqueue (BSD/macOS) and IOCP (Windows) play the same role,
      and event loops in Node, nginx and Go's runtime are built on them.
  - prompt: In JavaScript, which runs first after the current synchronous code finishes?
    kind: mcq
    options:
      - "A resolved promise's .then callback (microtask)"
      - "A setTimeout(fn, 0) callback"
      - "An I/O callback"
      - "A requestAnimationFrame callback"
    answer: "A resolved promise's .then callback (microtask)"
    explanation: >-
      The microtask queue (promise reactions, queueMicrotask) is drained completely before the event
      loop moves on to the next macrotask such as a timer or I/O callback. That's why a long chain of
      promise callbacks can delay timers.
  - prompt: Why can async I/O serve 10,000 idle connections with far less memory than thread-per-connection?
    kind: mcq
    options:
      - "Each waiting connection needs only a small state object, not a whole thread stack"
      - "Async code makes the network faster"
      - "It compresses the data on each connection"
      - "The kernel handles the requests itself"
    answer: "Each waiting connection needs only a small state object, not a whole thread stack"
    explanation: >-
      Each OS thread reserves a stack (often megabytes of virtual memory) and adds context-switch
      cost. An event loop keeps a small callback or state machine per connection instead. Goroutines
      and virtual threads get similar benefits with cheap, growable stacks while keeping blocking-style
      code.
  - prompt: An async Python service calls `requests.get()` (a blocking library) inside an `async def` handler. What is the effect?
    kind: mcq
    options:
      - "It blocks the whole event loop while the request is in flight"
      - "It runs concurrently because the handler is async"
      - "Python raises an error"
      - "Only that coroutine waits; others keep running"
    answer: "It blocks the whole event loop while the request is in flight"
    explanation: >-
      Marking a function async doesn't make the calls inside it non-blocking. A blocking call stops
      the event loop thread, freezing every other coroutine. Use an async client (httpx, aiohttp) or
      move the call to a thread with `asyncio.to_thread`.
---

What "non-blocking" really means, and how it goes wrong.
