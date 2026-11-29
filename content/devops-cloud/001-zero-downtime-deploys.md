---
id: devops-cloud-001
slug: zero-downtime-deploys
title: Zero-downtime deploys with schema changes
topic: devops-cloud
format: design
level: mid
tags: [kubernetes, deployments, migrations, postgres]
estimated_minutes: 20
hints:
  - Where do the 502s come from? Think about in-flight requests, and about how long it takes the load balancer to notice that a pod is going away.
  - During a rolling deploy, old and new versions run against the same database at the same time. What does that imply for every schema change?
  - Some DDL takes heavy locks or rewrites the whole table. How do you add, backfill and index a 50M-row table safely?
key_points:
  - Readiness probes plus graceful shutdown — fail readiness on SIGTERM, wait out LB propagation, drain in-flight requests
  - Rolling updates with maxUnavailable 0 and a surge so serving capacity never drops
  - Expand/contract migrations — add new column, dual-write, backfill, switch reads, drop old column in a later release
  - Keeps each release compatible with the previous schema, so rollback is just redeploying the old image
  - Backfills in small batches and uses non-blocking DDL (CREATE INDEX CONCURRENTLY, lock_timeout)
  - Runs migrations as a separate step and gates rollout on health metrics with automatic rollback
---

Your team runs a Go API (10 replicas on Kubernetes, behind a load balancer) backed by Postgres.
Every deploy causes a burst of 502s, and twice last month a deploy broke production because the new
code expected a column that didn't exist yet (or the old code choked on a column that had been
renamed).

Design a deploy process that achieves zero downtime, including schema changes. Use this as your
worked example: **rename `users.fullname` to `users.display_name`**.

### Constraints
- Several deploys per day.
- A rollback must take less than 5 minutes.
- `users` has 50M rows and is written constantly.

## Reference answer

**Fix the 502s.** They happen because pods are killed while still receiving traffic. When Kubernetes
terminates a pod, removing it from endpoints and sending SIGTERM happen *concurrently*, so the load
balancer keeps routing to it for a few seconds. Fixes:
- A `preStop` hook that sleeps ~5–10 s (or the app fails readiness on SIGTERM), so the pod is removed
  from rotation before shutdown starts.
- The app handles SIGTERM with graceful shutdown (`http.Server.Shutdown`) and drains in-flight
  requests. Set `terminationGracePeriodSeconds` above drain time plus the preStop delay.
- A **readiness probe** so new pods only get traffic once they're actually warm (DB pool up, caches
  loaded).
- `maxUnavailable: 0`, `maxSurge: 1–25%`, so capacity never dips during the rollout.

**Schema changes: expand → migrate → contract.** Old and new code always overlap, so every schema
must work with *both* the current and the next release. Renaming in one step is impossible. Split it
into releases:
1. **Expand:** `ALTER TABLE users ADD COLUMN display_name text` (nullable with no default is
   metadata-only and instant). Deploy code that writes both columns and still reads `fullname`.
2. **Backfill:** a job copies `fullname → display_name` in batches of a few thousand rows, sleeping
   between batches, with `lock_timeout` set so it never queues behind long locks.
3. **Switch reads:** deploy code that reads `display_name` (with a fallback to `fullname` if null)
   while still dual-writing.
4. **Contract:** once every running version uses `display_name`, stop writing `fullname`, and in a
   later release drop the column.
Indexes are built with `CREATE INDEX CONCURRENTLY`. NOT NULL constraints are added as
`CHECK ... NOT VALID` and then `VALIDATE CONSTRAINT`, to avoid long exclusive locks.

**Rollback.** Because each release is compatible with the schema before it, rollback is simply
redeploying the previous image. Migrations are additive and never need reverting under pressure.

**Pipeline.** Migrations run as a separate pipeline step (a Kubernetes Job) *before* the app rollout,
never inside app startup across 10 replicas. The rollout is gated on error rate and latency (a
canary or progressive delivery with Argo Rollouts/Flagger), with automatic rollback if SLOs regress.
