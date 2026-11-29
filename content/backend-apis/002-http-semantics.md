---
id: backend-apis-002
slug: http-semantics
title: HTTP semantics every API needs
topic: backend-apis
format: quiz
level: junior
tags: [http, rest, status-codes, caching, pagination]
estimated_minutes: 3
questions:
  - prompt: Which HTTP method is NOT idempotent according to the HTTP spec?
    kind: mcq
    options: ["POST", "PUT", "DELETE", "GET"]
    answer: "POST"
    explanation: >-
      GET, PUT and DELETE are idempotent: repeating them leaves the server in the same state. POST
      generally creates or triggers something new each time, which is why payment APIs add
      idempotency keys.
  - prompt: A request is authenticated, but the user lacks permission for the resource. Which status code is correct?
    kind: mcq
    options: ["403 Forbidden", "401 Unauthorized", "400 Bad Request", "405 Method Not Allowed"]
    answer: "403 Forbidden"
    explanation: >-
      401 means "who are you?" (missing or invalid credentials, so the client should authenticate).
      403 means "I know who you are, and no". Some APIs return 404 instead to avoid revealing that the
      resource exists.
  - prompt: Which HTTP status code means "Too Many Requests"?
    kind: short
    answer: "429"
    accept: ["429 too many requests"]
    explanation: Pair 429 with a Retry-After header so well-behaved clients know when to back off.
  - prompt: A client sends `If-None-Match` with an ETag that still matches the current resource. How should the server respond?
    kind: mcq
    options: ["304 Not Modified", "200 OK with the full body", "412 Precondition Failed", "204 No Content"]
    answer: "304 Not Modified"
    explanation: >-
      A conditional GET with a matching ETag returns 304 with no body, so the client reuses its cached
      copy. 412 is for failed preconditions on writes, e.g. `If-Match` for optimistic concurrency.
  - prompt: What is the main advantage of cursor (keyset) pagination over OFFSET/LIMIT?
    kind: mcq
    options:
      - "Stable results and consistent performance even on deep pages and changing data"
      - "Clients can jump straight to any page number"
      - "It doesn't need an index"
      - "It returns the total count for free"
    answer: "Stable results and consistent performance even on deep pages and changing data"
    explanation: >-
      OFFSET 100000 makes the database read and discard 100k rows, and inserts shift items between
      pages, causing duplicates and skips. A cursor like `WHERE (created_at, id) < ($1, $2)` seeks
      straight to the right spot via an index. The trade-off is that you can't jump to page 37.
---

Status codes, methods and caching: the vocabulary of every API review.
