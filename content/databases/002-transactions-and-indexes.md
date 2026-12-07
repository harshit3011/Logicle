---
id: databases-002
slug: transactions-and-indexes
title: Transactions & indexes rapid fire
topic: databases
format: quiz
level: mid
tags: [isolation, mvcc, indexes, postgres]
estimated_minutes: 3
questions:
  - prompt: Which anomaly can still happen under READ COMMITTED isolation?
    kind: mcq
    options: ["Non-repeatable reads", "Dirty reads", "Dirty writes", "None, it's fully isolated"]
    answer: "Non-repeatable reads"
    explanation: >-
      READ COMMITTED only guarantees you never see uncommitted data. Reading the same row twice in one
      transaction can return different values if another transaction committed in between.
      REPEATABLE READ (snapshot isolation in Postgres) prevents that.
  - prompt: "You have a B-tree index on `(country, city)`. Under the classic leftmost-prefix rule, which predicate can NOT use it for an index range seek?"
    kind: mcq
    options:
      - "WHERE city = 'Pune'"
      - "WHERE country = 'IN'"
      - "WHERE country = 'IN' AND city = 'Pune'"
      - "WHERE country = 'IN' ORDER BY city"
    answer: "WHERE city = 'Pune'"
    explanation: >-
      A composite B-tree is sorted by country first, then city, so you can only seek on a leftmost
      prefix. Filtering on city alone means scanning. (Some engines, such as MySQL 8 and Postgres 18, can
      "skip scan" when the leading column has few distinct values, but don't rely on it.)
  - prompt: In Postgres, what process reclaims space from dead row versions left behind by MVCC?
    kind: short
    answer: "VACUUM"
    accept: ["autovacuum", "vacuum full"]
    explanation: >-
      Updates and deletes leave dead tuples behind. VACUUM (usually run by autovacuum) marks that
      space reusable and also freezes old transaction IDs to prevent wraparound.
  - prompt: >-
      Two doctors are on call. Two transactions each check "are at least 2 doctors on call?", see yes,
      and each takes a *different* doctor off call. Both commit under snapshot isolation, leaving zero
      on call. What is this anomaly?
    kind: mcq
    options: ["Write skew", "Lost update", "Dirty read", "Phantom read"]
    answer: "Write skew"
    explanation: >-
      Each transaction read overlapping data but wrote different rows, so neither saw a write-write
      conflict. Fix with SERIALIZABLE (Postgres SSI), explicit locks (SELECT ... FOR UPDATE on the
      rows the check depends on), or a constraint that encodes the invariant.
  - prompt: Why do random UUIDv4 primary keys hurt insert performance in a clustered B-tree index (e.g. InnoDB) compared to sequential keys?
    kind: mcq
    options:
      - "Inserts land on random pages, causing page splits and poor cache locality"
      - "UUIDs cannot be indexed by B-trees"
      - "UUID comparison requires string collation"
      - "Every UUID insert takes a table-level lock"
    answer: "Inserts land on random pages, causing page splits and poor cache locality"
    explanation: >-
      Sequential keys always append to the rightmost leaf, which stays hot in memory. Random keys
      touch pages all over the index, so the working set no longer fits in cache and pages split
      half-full. Time-ordered IDs like UUIDv7 or ULID keep uniqueness without the penalty.
---

Five quick ones on isolation, MVCC and indexing.
