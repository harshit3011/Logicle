---
id: networking-005
slug: load-balancers-and-proxies
title: Load balancers & proxies
topic: networking
format: quiz
level: mid
tags: [load-balancing, proxies, l4, l7]
estimated_minutes: 3
questions:
  - prompt: Which load balancer can route `/api/*` and `/static/*` to different backend pools?
    kind: mcq
    options: ["A layer 7 (HTTP) load balancer", "A layer 4 (TCP) load balancer", "Round-robin DNS", "An L2 switch"]
    answer: "A layer 7 (HTTP) load balancer"
    explanation: >-
      An L7 balancer terminates HTTP, so it can see paths, headers and cookies and route on them. An
      L4 balancer only sees IPs and ports and forwards connections without understanding the
      protocol, which makes it faster and protocol-agnostic but less flexible.
  - prompt: Behind a reverse proxy, every request shows the proxy's IP. Which header usually carries the original client IP?
    kind: short
    answer: "X-Forwarded-For"
    accept: ["x forwarded for", "forwarded"]
    explanation: >-
      Proxies append the client address to `X-Forwarded-For` (or the standard `Forwarded` header).
      Clients can send fake values too, so only trust the entries added by proxies you control,
      typically counting from the right.
  - prompt: Requests take very different times, and one backend gets stuck with all the slow ones under round robin. Which algorithm adapts better?
    kind: mcq
    options: ["Least outstanding requests (least connections)", "Round robin with more servers", "Random", "IP hash"]
    answer: "Least outstanding requests (least connections)"
    explanation: >-
      Least-connections sends each new request to the backend with the fewest in flight, so a slow
      backend naturally gets fewer. "Power of two choices" (pick two at random, take the less busy)
      gets most of the benefit without global state.
  - prompt: What should a backend do before a load balancer removes it during a deploy, so no requests fail?
    kind: mcq
    options:
      - "Fail its readiness check, finish in-flight requests, then exit"
      - "Exit immediately so the LB notices faster"
      - "Restart its process while still in the pool"
      - "Close all keep-alive connections at once mid-request"
    answer: "Fail its readiness check, finish in-flight requests, then exit"
    explanation: >-
      This is connection draining: stop receiving new traffic (fail readiness or deregister), keep
      serving what's in flight within a timeout, then shut down. Exiting immediately drops in-flight
      requests and returns errors to users.
  - prompt: Your service's p99 latency rises because many requests open new TLS connections to a downstream API. What helps most?
    kind: mcq
    options:
      - "Connection pooling with keep-alive to the downstream"
      - "A bigger load balancer"
      - "Disabling TLS verification"
      - "Raising the request timeout"
    answer: "Connection pooling with keep-alive to the downstream"
    explanation: >-
      A new connection costs a TCP handshake and a TLS handshake, several round trips before the
      first byte. Reusing pooled keep-alive connections, or one multiplexed HTTP/2 connection, takes
      that cost off almost every request.
---

How traffic gets from the edge to the right backend.
