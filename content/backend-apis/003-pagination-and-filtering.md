---
id: backend-apis-003
slug: list-endpoint-pagination
title: Design a list endpoint for millions of records
topic: backend-apis
format: design
level: mid
tags: [pagination, rest, filtering, api-design]
estimated_minutes: 20
hints:
  - Page 1 and page 5,000 of `?page=N&size=50` cost very different amounts. Why, and what happens to page 2 if a new order arrives while you're reading page 1?
  - Which values does the server need to continue exactly where the last page ended, and should the client be able to read or edit them?
  - Clients will ask for any combination of filters and sorts. Which ones can you afford to support, and how do you say no?
key_points:
  - Uses cursor (keyset) pagination on a stable, unique sort key instead of offset for deep, changing lists
  - Returns an opaque cursor (encoded last sort values) and a next link, not raw page numbers
  - Caps page size with a sensible default and validates every query parameter
  - Supports only filters and sorts that are backed by indexes, and rejects unknown ones with a clear 4xx
  - Defines the response shape, including items, next_cursor and has_more, and whether a total count is offered
  - Keeps tenant scoping and authorisation inside the query, never as a filter the client controls
---

Design `GET /v1/orders` for a multi-tenant commerce API.

### Requirements
- Merchants list their orders, newest first by default.
- Filters: `status`, `created_after`/`created_before`, `customer_id`.
- Sort by `created_at` or `total`, ascending or descending.
- Merchants with 5M+ orders must be able to page through everything (e.g. for an export) without
  missing or repeating orders, even while new orders arrive.
- Responses must be fast at any depth.

### Constraints
- Postgres, with an `orders` table indexed by `(merchant_id, created_at)`.
- Public API: once released, you can't break clients.

## Reference answer

**Why not offset.** `OFFSET 250000 LIMIT 50` makes the database read and discard 250,000 rows, so
deep pages get slower and slower. Offsets also shift when rows are inserted: a new order at the top
pushes everything down, so the next page repeats an item (or one is skipped after a delete).

**Cursor (keyset) pagination.** Sort by a **unique, stable** key: `(created_at DESC, id DESC)`, with
`id` breaking ties. The next page continues after the last row seen:
```sql
SELECT ... FROM orders
WHERE merchant_id = $merchant
  AND (created_at, id) < ($last_created_at, $last_id)
ORDER BY created_at DESC, id DESC
LIMIT 51;      -- one extra row tells us whether there's a next page
```
With an index on `(merchant_id, created_at, id)`, every page is an index seek, the same cost at
depth 1 or 100,000, and concurrent inserts don't cause duplicates or gaps.

**Response.**
```json
{ "data": [ ... ], "has_more": true,
  "next_cursor": "eyJjIjoiMjAyNi0xMi0wMVQxMDowMDowMFoiLCJpIjo5ODc2fQ" }
```
The cursor is **opaque** (base64 of the last sort values plus the sort and filter it belongs to,
optionally signed). Clients pass it back as `?cursor=...`. Because it's opaque, you can change its
contents later without breaking anyone. Reject a cursor used with different filters.

**Limits.** `limit` defaults to 50 and is capped at, say, 200. Validate every parameter (enums for
`status`, ISO dates, known sort fields) and return `400` (or `422`) with field errors for unknown
or bad values. Silently ignoring a typo like `?stauts=paid` returns wrong data.

**Filters and sorts.** Each supported sort needs a matching index, such as
`(merchant_id, total, id)` for sorting by total. Add filters as extra `WHERE` clauses. Avoid
promising arbitrary combinations you can't index; add them later based on real usage.

**Totals.** An exact `count(*)` over millions of rows is expensive. Leave it out, or offer an
estimate or a separate endpoint.

**Scoping.** `merchant_id` comes from the authenticated API key and is always in the `WHERE`
clause. It is never a query parameter a client could change to see another merchant's orders.
