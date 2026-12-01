---
id: system-design-003
slug: distributed-rate-limiter
title: Design a distributed rate limiter
topic: system-design
format: design
level: mid
tags: [rate-limiting, redis, api-gateway, token-bucket]
estimated_minutes: 25
hints:
  - Compare fixed window, sliding window and token bucket. What does each one let a client do right at a window boundary?
  - With 20 gateway instances, where does a client's counter live, and what does checking it cost on every request?
  - If the limiter's datastore goes down, do you let requests through or block them? Who decides?
key_points:
  - Picks an algorithm (token bucket or sliding window) and explains its burst behaviour vs a fixed window
  - Keys limits by the right identity (API key, user, IP) with per-plan or per-endpoint rules
  - Keeps counters in a shared fast store (e.g. Redis) and updates them atomically (Lua script or INCR+EXPIRE)
  - Returns 429 with Retry-After and rate-limit headers so clients can back off
  - Decides the failure mode explicitly (usually fail open) and adds a local in-memory fallback
  - Keeps the hot path cheap, e.g. local token buckets synced in batches for very high-volume keys
---

Design the rate limiter that sits in front of a public REST API.

### Requirements
- Limits like "100 requests per minute per API key" and "10 login attempts per minute per IP".
- Different limits per plan (free / pro) and per endpoint.
- Clients must be able to tell they were limited and when to retry.
- Runs inside an API gateway with ~20 stateless instances behind a load balancer.

### Constraints
- ~50k requests/second at peak; the limiter may add at most ~1–2 ms p99.
- Limits should be roughly accurate across all gateway instances (not 20× the configured limit).

## Reference answer

**Algorithm.** A *fixed window* counter (`INCR key:minute`) is simple but allows 2× the limit across
a boundary (100 at 12:00:59 and 100 more at 12:01:00). A *sliding window log* is exact but stores
every timestamp. A *sliding window counter* (weighted mix of the current and previous window) or a
**token bucket** (capacity = burst, refill rate = sustained limit) fixes the boundary problem in O(1)
memory per key. A token bucket is a good default because it allows short, controlled bursts.

**Identity and rules.** Rules match on `(plan, endpoint, identity)`, where identity is the API key
for authenticated calls and the client IP for things like login. Rules live in config and are
cached in each gateway; the most specific rule wins.

**Shared state.** Each gateway checks a central Redis (cluster, sharded by key). Make each check
**one atomic round trip**: a Lua script that reads the bucket, refills it from elapsed time,
takes a token if one is there, writes it back with a TTL, and returns `allowed, remaining,
reset_at`. Without atomicity, concurrent gateways can over-admit.

**Responses.** When limited, return `429 Too Many Requests` with `Retry-After`. On every response,
send `RateLimit-Limit`, `RateLimit-Remaining` and `RateLimit-Reset` (or the `X-` variants) so
well-behaved clients slow down before they hit the limit.

**Failure and latency.** Redis is on the hot path, so:
- Use a short timeout (a few ms). If it fails, **fail open** for general traffic (an outage of the
  limiter must not become an outage of the API), but keep a per-instance in-memory limiter as a
  rough backstop. Sensitive limits (login, OTP) may choose to fail closed.
- For very hot keys, keep a local token bucket per instance and sync with Redis in batches
  (take 50 tokens at a time). This trades a little accuracy for far fewer round trips.

**Ops.** Emit metrics for allowed/limited per rule, and allow per-key overrides for big customers
without a redeploy.
