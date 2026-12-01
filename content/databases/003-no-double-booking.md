---
id: databases-003
slug: booking-without-double-booking
title: Design a booking schema that never double-books
topic: databases
format: design
level: mid
tags: [postgres, constraints, isolation, locking]
estimated_minutes: 25
hints:
  - Two users click "book" for the same room and night within a millisecond of each other. Walk through what a "check if free, then insert" flow does under READ COMMITTED.
  - Can the database itself reject the second booking, so correctness doesn't depend on every code path remembering a check?
  - A user holds a room while they enter card details. How do you hold it without locking a row for minutes?
key_points:
  - Explains why a check-then-insert in application code races under default isolation
  - Enforces no overlaps in the database, e.g. an exclusion constraint on room and date range, or a unique row per room-night
  - Alternatively serialises with SELECT ... FOR UPDATE on the room, or SERIALIZABLE with retries
  - Models a short-lived hold with an expiry instead of a long transaction or lock
  - Makes booking creation idempotent (client request id) so retries don't create duplicates
  - Indexes for the availability query (room, date range) and mentions the cancellation flow
---

Design the database side of a hotel booking feature in Postgres.

### Requirements
- Rooms belong to hotels; a booking reserves one room for a check-in to check-out date range.
- No room may ever have two overlapping confirmed bookings.
- Search: "which rooms in hotel X are free from June 3 to June 6?"
- Checkout flow: a room is **held** for 10 minutes while the guest pays, then confirmed or released.
- Guests can cancel.

### Constraints
- Popular hotels get bursts of simultaneous attempts for the same rooms.
- The API servers are stateless and may retry requests after timeouts.

## Reference answer

**The race.** `SELECT ... WHERE overlaps` then `INSERT` in two statements under READ COMMITTED lets
two transactions both see "free" and both insert. Application checks alone can't prevent this.

**Let the database enforce it.** With Postgres range types and an exclusion constraint:
```sql
CREATE EXTENSION btree_gist;
CREATE TABLE bookings (
  id          bigserial PRIMARY KEY,
  room_id     bigint NOT NULL REFERENCES rooms(id),
  stay        daterange NOT NULL,            -- [check_in, check_out)
  status      text NOT NULL CHECK (status IN ('held','confirmed','cancelled')),
  hold_until  timestamptz,
  request_id  uuid NOT NULL UNIQUE,          -- idempotency key from the client
  EXCLUDE USING gist (room_id WITH =, stay WITH &&) WHERE (status <> 'cancelled')
);
```
The second overlapping insert fails with a constraint violation, which the API turns into "room no
longer available". Using a half-open range `[in, out)` means back-to-back stays don't conflict.

**Alternatives.** One row per `(room_id, night)` with a `UNIQUE` constraint works in any database
(and makes per-night pricing easy). Or lock the room row with `SELECT ... FOR UPDATE` before
checking and inserting, or run at `SERIALIZABLE` and retry on serialization failures. The
constraint approach is the simplest to get right.

**Holds.** Insert the booking as `status = 'held', hold_until = now() + 10 min`. Payment confirms it
by flipping `status` to `confirmed`. Expired holds must stop blocking rooms: a job cancels holds past
`hold_until` every minute, and the availability query also ignores them. Never keep a database
transaction open while the user types.

**Idempotency.** The client sends a `request_id`; a retry hits the unique constraint and returns the
existing booking instead of creating a second one.

**Search.** "Free rooms" = rooms in the hotel with no active booking whose `stay && '[2027-06-03,
2027-06-06)'`. The GiST index behind the exclusion constraint serves the overlap check. Cancelling
sets `status = 'cancelled'`, which takes the row out of the constraint and frees the dates.
