---
id: system-design-005
slug: scaling-building-blocks
title: Scaling building blocks rapid fire
topic: system-design
format: quiz
level: mid
tags: [caching, consistent-hashing, cap, queues]
estimated_minutes: 3
questions:
  - prompt: You add one node to a cluster that places keys with consistent hashing. Roughly what share of keys moves?
    kind: mcq
    options: ["About 1/N of them", "About half", "Almost all", "None"]
    answer: "About 1/N of them"
    explanation: >-
      With consistent hashing, only the keys in the arc the new node takes over move, roughly 1/N
      of the total. With plain `hash(key) % N`, changing N remaps almost every key, which is why
      caches and sharded stores use consistent hashing (with virtual nodes to even out the load).
  - prompt: In a cache-aside setup, a popular key expires and thousands of requests hit the database at once. What is this called?
    kind: mcq
    options: ["Cache stampede", "Cache poisoning", "Write amplification", "Hot partition"]
    answer: "Cache stampede"
    explanation: >-
      Also called the thundering herd or dogpile. Fixes include request coalescing (one request
      recomputes while the rest wait), a short lock on recompute, refreshing early before expiry,
      and adding random jitter to TTLs so keys don't all expire together.
  - prompt: During a network partition, a system keeps answering every request, even if some answers might be stale. Under CAP, what did it give up?
    kind: mcq
    options: ["Consistency", "Availability", "Partition tolerance", "Durability"]
    answer: "Consistency"
    explanation: >-
      CAP says that during a partition you must choose between consistency (every read sees the
      latest write, or errors) and availability (every request gets a non-error answer). Staying
      available means some reads may be stale, as in an AP system like Cassandra at low consistency
      levels.
  - prompt: Most message queues (SQS, Kafka consumers) promise at-least-once delivery. What must consumers be?
    kind: short
    answer: "idempotent"
    accept: ["idempotency", "idempotent consumers"]
    explanation: >-
      At-least-once means a message can be delivered more than once, for example after a consumer
      crashes before acknowledging. Consumers should make processing safe to repeat: dedup by
      message id, use upserts, or record processed ids in the same transaction as the effect.
  - prompt: Which load balancing choice keeps each user's requests on the same server?
    kind: mcq
    options: ["Sticky sessions (session affinity)", "Round robin", "Least connections", "DNS failover"]
    answer: "Sticky sessions (session affinity)"
    explanation: >-
      Sticky sessions route a client to the same backend, usually via a cookie or a hash of the
      client IP. They help when servers hold in-memory session state, but they make scaling and
      failover uneven, so keeping servers stateless (sessions in Redis or a token) is usually
      better.
---

Five questions on the parts every large system is built from.
