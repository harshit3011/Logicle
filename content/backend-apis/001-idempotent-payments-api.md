---
id: backend-apis-001
slug: idempotent-payments-api
title: Design an idempotent "create payment" API
topic: backend-apis
format: design
level: senior
tags: [idempotency, api-design, webhooks, state-machine]
estimated_minutes: 25
hints:
  - What should the client send so the server can tell that a request is a retry of the same logical operation? What if the retry arrives with a different body?
  - Two copies of the same retry hit two different API servers in the same millisecond. What guarantees only one proceeds?
  - The bank call can take 30 seconds. Should the HTTP request wait for it? How does the client learn the final outcome, and what if your server crashes mid-call?
key_points:
  - Requires an Idempotency-Key per merchant and stores key → request fingerprint + final response
  - Replays the stored response for identical retries and rejects the same key with a different payload
  - Uses a unique constraint or atomic insert so concurrent duplicates can't both proceed (409 while in flight)
  - Returns 202 with a pending payment resource; final status via GET and signed webhooks
  - Persists the payment state machine before calling the bank and reconciles unknown outcomes
  - Delivers webhooks at least once with retries/backoff and event IDs consumers can dedupe on
---

You're designing the public `create payment` endpoint for a payments platform. Your clients are
merchant backends calling over the internet, and they **retry on timeouts**.

### Requirements
- A payment must never be charged twice, no matter how many times the client retries.
- Retrying a request returns the same result as the original.
- Charging calls a downstream bank API that can take up to 30 seconds and is **not** idempotent.
- Merchants are notified of the final status (succeeded / failed).
- The API must be versionable without breaking existing merchants.

### Constraints
- ~2k requests/second across many stateless API instances.
- Network failures can occur between any two hops (client ↔ you, you ↔ bank).

## Reference answer

**Idempotency keys.** Require an `Idempotency-Key` header (client-generated UUID), scoped per
merchant. Store a row `(merchant_id, key) → request_fingerprint (hash of method + path + body),
status, response_code, response_body, payment_id, expires_at` with a **unique constraint** on
`(merchant_id, key)`. Keep keys for at least 24 hours or a few days.

**Request flow.**
1. `INSERT ... ON CONFLICT DO NOTHING` the key row with status `in_progress`. Exactly one concurrent
   request wins.
2. If the row already existed: a different fingerprint returns **422** ("key reused with different
   parameters"). `in_progress` returns **409** (or holds briefly and retries). `completed` replays
   the stored status and body byte-for-byte.
3. The winner creates the `payment` row in state `pending` **in the same transaction** as the key
   row, stores the response, and returns **202 Accepted** with `{id, status: "pending"}`.

**Async processing.** Don't hold an HTTP request open for 30 seconds. A worker (outbox/queue)
picks up pending payments and calls the bank, passing *your* payment ID as the bank's reference if
it supports one. The payment is a persisted state machine: `pending → processing → succeeded |
failed`, plus `unknown` when the bank call timed out. Because the bank isn't idempotent, never
blindly retry a call whose outcome is unknown. Instead **reconcile**: query the bank's status endpoint
or settlement files by reference before deciding to retry.

**Learning the outcome.** `GET /payments/{id}` returns the current state. On every state change,
emit an event to a webhook outbox. A dispatcher delivers webhooks **at least once** with exponential
backoff, each signed (HMAC with a per-merchant secret plus a timestamp to prevent replay) and carrying
an `event_id` so merchants can dedupe.

**Versioning.** Date-based versions pinned per merchant (`Api-Version: 2026-11-01`), with
transformations at the edge so old merchants keep getting old response shapes.

**Why this is safe.** The unique constraint serializes duplicates across instances, the fingerprint
catches client bugs, persisting state before side effects makes crashes recoverable, and
reconciliation handles the non-idempotent downstream.
