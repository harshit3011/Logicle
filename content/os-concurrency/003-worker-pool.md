---
id: os-concurrency-003
slug: worker-pool-backpressure
title: Design a worker pool with backpressure
topic: os-concurrency
format: design
level: mid
tags: [worker-pool, backpressure, queues, graceful-shutdown]
estimated_minutes: 25
hints:
  - Producers sometimes submit jobs 10× faster than workers finish them. With an unbounded queue, what eventually happens to the process?
  - When the queue is full, the producer has a few choices. List them and say who should get to decide.
  - On SIGTERM you want to stop taking work but not lose jobs already accepted. What signals and waits does shutdown need?
key_points:
  - Uses a fixed number of workers pulling from a bounded queue, sized from CPU vs I/O-bound work
  - Applies backpressure when full by blocking, rejecting with an error, or timing out, chosen by the caller
  - Isolates failures so a panicking or failing job doesn't kill its worker, and reports errors per job
  - Supports cancellation and per-job timeouts (e.g. a context/cancellation token)
  - Shuts down gracefully by closing intake, draining or cancelling queued jobs, and waiting for workers
  - Exposes metrics such as queue depth, active workers, rejections and job latency
---

Design a reusable in-process worker pool library (in any language you like).

### Requirements
- `submit(job)` hands a job to the pool; N workers run jobs concurrently.
- Producers can be much faster than workers; memory must stay bounded.
- A job that fails or panics must not take the pool down.
- Jobs can be cancelled, and each can have a timeout.
- `shutdown()` stops accepting new jobs and lets the service exit cleanly on deploy.

### Constraints
- Used both for CPU-bound work (image resizing) and I/O-bound work (calling other services).

## Reference answer

**Shape.** A **bounded** queue (a buffered channel in Go, an `ArrayBlockingQueue` in Java) with a
fixed set of worker threads or goroutines looping `for job in queue: run(job)`. The pool size
depends on the work: about the number of cores for CPU-bound jobs, and more for I/O-bound jobs
(they mostly wait), limited by what the downstream can take.

**Backpressure.** An unbounded queue just moves the problem: memory grows until the process is
killed, and latency becomes unbounded long before that. When the queue is full, `submit` can:
- **block** until there's room (natural backpressure, ideally with a timeout or cancellation),
- **reject** immediately with `ErrQueueFull` so the caller can shed load or return 503, or
- **run the job in the caller's thread** (Java's CallerRunsPolicy), which slows the producer.
Offer `submit(ctx, job)` (blocks, respects cancellation) and `trySubmit(job)` (rejects) and let
the caller choose.

**Isolation.** Each job runs inside a recover/try-catch, so a failure is reported to that job's
result (a future or callback) and the worker keeps going. Return results through a per-job future
rather than a shared channel that a slow reader could block.

**Cancellation and timeouts.** Pass a context (or cancellation token) with a deadline into each job.
Skip a job that was cancelled while still queued; cooperative cancellation inside the job is up to
the job (check the context in loops and pass it to I/O calls).

**Shutdown.**
1. Close intake so new `submit`s fail fast.
2. Either **drain** (let workers finish everything already queued) or cancel what's queued, with a
   deadline after which in-flight jobs get cancelled.
3. Wait for all workers to exit (a wait group / join), then return.
On SIGTERM the service calls `shutdown(deadline)` before exiting, inside the orchestrator's grace
period.

**Observability.** Queue depth, active workers, submitted/completed/failed/rejected counts and job
latency. Queue depth that keeps growing is the early warning that the pool is undersized or a
downstream is slow.
