---
id: databases-004
slug: query-plans-and-indexes
title: Query plans & indexes deep cut
topic: databases
format: quiz
level: senior
tags: [postgres, explain, indexes, performance]
estimated_minutes: 3
questions:
  - prompt: In Postgres, what does an Index Only Scan need so it can skip reading the table (heap)?
    kind: mcq
    options:
      - "Every needed column in the index, and pages marked all-visible in the visibility map"
      - "A unique index"
      - "A primary key on the table"
      - "A clustered index"
    answer: "Every needed column in the index, and pages marked all-visible in the visibility map"
    explanation: >-
      The index must cover every column the query reads (INCLUDE columns help). Because visibility
      lives in the heap, Postgres can only skip the heap for pages that VACUUM has marked
      all-visible. On a busy table that hasn't been vacuumed, an index-only scan still does many
      heap fetches.
  - prompt: A query filters on `WHERE lower(email) = $1`, and a plain index on `email` isn't used. What is the fix?
    kind: mcq
    options:
      - "An expression index on lower(email)"
      - "A hash index on email"
      - "Running ANALYZE more often"
      - "A partial index WHERE email IS NOT NULL"
    answer: "An expression index on lower(email)"
    explanation: >-
      The index stores `email`, but the query compares `lower(email)`, so the planner can't use it.
      `CREATE INDEX ON users (lower(email))` indexes the expression itself. Another option is a
      case-insensitive type such as `citext`.
  - prompt: In EXPLAIN ANALYZE, the planner estimated 10 rows and the step returned 2,000,000. What is the most likely root cause?
    kind: mcq
    options:
      - "Stale or insufficient statistics"
      - "Too little shared_buffers"
      - "Missing primary key"
      - "Too many connections"
    answer: "Stale or insufficient statistics"
    explanation: >-
      Bad row estimates lead to bad plans, such as a nested loop over millions of rows. Run ANALYZE,
      raise the statistics target for skewed columns, or create extended statistics for correlated
      columns. Compare estimated and actual rows at every node to find where the plan went wrong.
  - prompt: For a composite index on `(tenant_id, created_at)`, which query can use it most effectively?
    kind: mcq
    options:
      - "WHERE tenant_id = 7 ORDER BY created_at DESC LIMIT 20"
      - "WHERE created_at > now() - interval '1 day'"
      - "WHERE tenant_id > 7 ORDER BY created_at"
      - "ORDER BY created_at LIMIT 20"
    answer: "WHERE tenant_id = 7 ORDER BY created_at DESC LIMIT 20"
    explanation: >-
      An equality on the leading column followed by an order on the next column lets Postgres walk
      the index in order and stop after 20 rows, with no sort. Without a condition on tenant_id, or
      with a range on it, the rows aren't in created_at order within the index.
  - prompt: Which pagination style stays fast on page 10,000 of a large table?
    kind: mcq
    options:
      - "Keyset: WHERE (created_at, id) < ($1, $2) ORDER BY created_at DESC, id DESC LIMIT 20"
      - "LIMIT 20 OFFSET 200000"
      - "SELECT everything and slice it in the application"
      - "ORDER BY random() LIMIT 20"
    answer: "Keyset: WHERE (created_at, id) < ($1, $2) ORDER BY created_at DESC, id DESC LIMIT 20"
    explanation: >-
      OFFSET still reads and throws away every skipped row, so it gets slower the deeper you go.
      Keyset (cursor) pagination seeks straight to the last row seen using an index on
      `(created_at, id)`, so every page costs about the same. The `id` tiebreaker keeps the order
      stable.
---

Reading plans and choosing indexes for queries that have to stay fast.
