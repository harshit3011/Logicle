---
id: system-design-001
slug: url-shortener
title: Design a URL shortener
topic: system-design
format: design
level: mid
tags: [hashing, caching, key-value, estimation]
estimated_minutes: 25
hints:
  - Start with back-of-envelope numbers — writes/sec, reads/sec and total storage over 5 years. They decide whether one database is enough.
  - How will you mint unique short codes without coordinating on every write? Compare hashing the URL, a single global counter, and pre-allocated ID ranges.
  - A redirect is a read-heavy, highly cacheable key → value lookup. Where can you serve it from, and does click analytics really need to be on that path?
key_points:
  - Estimated roughly 40 writes/s, ~4k reads/s average and ~6B links (a few TB) over 5 years
  - Generates codes from unique IDs (ID ranges / Snowflake-style) encoded in base62 and scrambled so they aren't sequential
  - Handles custom aliases and collisions via a unique constraint on the short code
  - Stores code → URL in a key-value store or a DB sharded by short code
  - Serves redirects from cache/CDN and weighs 301 (cacheable) vs 302 (countable)
  - Records clicks asynchronously (log/stream + batch aggregation), off the redirect path
---

Design a URL shortening service for links shared on social media. A user submits a long URL and
gets back a short link like `lgc.ly/a8Xk2Q`; anyone who opens the short link is redirected.

### Functional requirements
- Create a short link for a long URL, optionally with a custom alias and an expiry date.
- Redirect short → long URL.
- Per-link click counts, per day.

### Scale & constraints
- 100M new links per month; reads outnumber writes ~100:1, with spiky viral traffic.
- p99 redirect latency under 50 ms for users worldwide.
- Codes are at most 8 characters and must not be guessable in sequence.
- Links are kept for 5 years by default.

## Reference answer

**Estimates.** 100M/month ≈ 40 writes/s (plan for 10× peaks). At 100:1 that's ~4k redirects/s on
average and tens of thousands at peak. 5 years ≈ 6B links; at ~500 bytes per row that's ~3 TB.
Too much for one comfortable Postgres box long-term, trivial for a sharded KV store.

**API.**
`POST /links {url, alias?, expires_at?} → {code}` and `GET /{code} → 302 Location: <url>`.

**Code generation.** Base62 with 7 characters gives 62⁷ ≈ 3.5 trillion codes, plenty. Hashing the URL
(e.g. first bits of SHA-256) needs collision handling and dedupes identical URLs, which you may not
want across users. Prefer **unique integer IDs**: each app server leases a block of IDs (e.g. 10k at a
time) from a counter service or DB sequence, then mints locally with no per-write coordination.
To stop people walking the keyspace, pass the ID through a reversible permutation (e.g. a
Feistel cipher or multiply-by-inverse mod 62⁷) before base62-encoding. Custom aliases go through the
same table and rely on a **unique constraint** on `code`; a conflict returns 409.

**Storage.** `code (PK) → long_url, owner, created_at, expires_at`. Access is always by key, so a
KV/wide-column store (DynamoDB, Cassandra) or Postgres sharded by `code` works. Replicate across
regions for reads.

**Read path.** Redirects hit an edge cache/CDN first, then a regional cache (Redis), then the store.
Popular links are a tiny fraction of total, so hit rates are very high. **301** is cached by browsers
(cheap, but you lose click counts and can't change the target); **302/307** keeps every click visible.
Most shorteners use 302 for analytics. Negative-cache unknown codes briefly to absorb scanners.

**Analytics.** Never write a counter synchronously on redirect. Emit a click event to a log/stream
(Kafka, Kinesis, or even CDN logs), aggregate per link per day in batches, and write the rollups.
Counts are eventually consistent, which is fine.

**Expiry & abuse.** Store `expires_at`, check it on read, and lazily purge with a background job.
Rate-limit creation per user/IP and check URLs against a malware/phishing list.
