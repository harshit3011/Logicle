---
id: lld-004
slug: parking-lot
title: Design a parking lot system
topic: lld
format: design
level: junior
tags: [oop, strategy-pattern, modelling]
estimated_minutes: 20
hints:
  - Start with the nouns, such as lot, level, spot, vehicle, ticket and payment. Which of them actually need to be classes?
  - A motorbike can use any spot but a bus needs a large one. Where does the "does this vehicle fit this spot?" rule live?
  - Pricing rules change often (hourly, weekend, EV charging). How do you change pricing without editing the parking logic?
key_points:
  - Models ParkingLot, Level, ParkingSpot (with a size or type), Vehicle and Ticket with clear responsibilities
  - Puts the fit check on the spot or a policy object instead of a big type switch in the lot
  - Finds free spots efficiently, e.g. free lists per spot type instead of scanning every spot
  - Issues a ticket on entry and computes the fee on exit from entry/exit times
  - Makes pricing pluggable (Strategy pattern) so new rules don't change core classes
  - Handles concurrency so two cars can't be given the same spot (lock or atomic claim)
---

Design the classes for a multi-level parking garage.

### Requirements
- Several levels, each with spots of different sizes: motorcycle, compact, large.
- Vehicles: motorcycle, car, van. A vehicle can park in any spot big enough for it.
- On entry the driver gets a ticket and a spot is assigned; on exit they pay and the spot frees up.
- Show how many free spots of each type remain (for the display at the entrance).
- Pricing is per hour and may differ on weekends.

### Constraints
- Several entry and exit gates operate at the same time.
- No need for networking, payment-provider integration or a UI.

## Reference answer

**Core classes.**
```
enum SpotSize { SMALL, COMPACT, LARGE }          // ordered by size
enum VehicleType { MOTORCYCLE(SMALL), CAR(COMPACT), VAN(LARGE) }   // minimum spot size
class ParkingSpot { id; level; SpotSize size; Vehicle parked;
                    boolean fits(Vehicle v) { return size >= v.type.minSize; } }
class Level { id; Map<SpotSize, Deque<ParkingSpot>> free; }
class ParkingLot { List<Level> levels; SpotAssigner assigner; PricingStrategy pricing;
                   Ticket enter(Vehicle v); Receipt exit(Ticket t, Instant now); }
class Ticket { id; Vehicle vehicle; ParkingSpot spot; Instant enteredAt; }
```

**Fit rule.** Sizes are ordered, so "fits" is a single comparison on the spot. The lot never
switches on vehicle type. A `SpotAssigner` strategy picks a spot: smallest size that fits, nearest
level first, or "keep large spots for vans" as a policy that can be swapped.

**Finding a spot.** Keep a free list (deque) per size per level, which gives O(1) assignment and
makes the entrance counts trivial (`free[size].size()`). Scanning every spot would be O(n) per car.

**Entry and exit.**
- `enter`: the assigner takes a spot from a free list, marks it occupied and returns a `Ticket`.
  If nothing fits, the lot reports "full for this vehicle type".
- `exit`: `fee = pricing.price(ticket.enteredAt, now)`; once paid, the spot goes back on its free
  list.

**Pricing.** `interface PricingStrategy { Money price(Instant in, Instant out); }` with
implementations such as `HourlyPricing` and `WeekendPricing`, or a composite. New rules are new
classes, and `ParkingLot` doesn't change (open/closed principle).

**Concurrency.** Several gates assign spots at once, so taking a spot from the free list must be
atomic: one lock per level (or per free list), or a concurrent deque where `poll()` is atomic.
Two cars can then never get the same spot.
