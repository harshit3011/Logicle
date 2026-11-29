---
id: lld-002
slug: vending-machine
title: Design a vending machine
topic: lld
format: design
level: junior
tags: [state-pattern, oop, state-machine]
estimated_minutes: 20
hints:
  - List the machine's states and which actions are valid in each. Is one big switch statement the cleanest way to encode that?
  - With a limited supply of coins in the machine, when can you fail to make change — and what must you check before taking the customer's money for good?
  - Keep inventory (products, coins) separate from the state-machine logic so each part can be tested alone.
key_points:
  - Uses the State pattern (Idle, HasMoney, Dispensing, ...) with explicit transitions instead of scattered conditionals
  - Rejects actions that are invalid for the current state with clear errors
  - Checks stock and that exact change can be made before committing the sale
  - Tracks coin inventory and computes change, aware that greedy can fail with limited coins
  - Refunds inserted money on cancel or failure; a sale is all-or-nothing
  - Separates Inventory, CoinBank and the machine controller into distinct classes
---

Design the classes for a snack vending machine.

### Requirements
- Customer selects a product slot (e.g. `B4`), inserts coins/notes, and receives the product plus change.
- Customer can cancel at any time before dispensing and get their money back.
- Handle: product out of stock, insufficient money, machine can't make change.
- An operator can restock products and coins, and collect cash.

### Constraints
- Invalid actions in the current state must be rejected cleanly (e.g. inserting money while dispensing).
- One machine, one customer at a time; no networking.

## Reference answer

**States.** `Idle` → (select product) → `ProductSelected` → (insert money ≥ price) → `Dispensing` →
`Idle`. Cancel from `ProductSelected` refunds and returns to `Idle`. A `Maintenance` state blocks
customers while an operator restocks.

**State pattern.**
```
interface State {
  void selectProduct(String slot);
  void insert(Denomination d);
  void cancel();
  void dispense();
}
class VendingMachine {          // context
  State state; Inventory inventory; CoinBank bank; int insertedAmount; Slot selected;
  void setState(State s);
}
```
Each concrete state implements only the transitions it allows and throws `InvalidActionException`
otherwise (e.g. `DispensingState.insert()`). This keeps rules local and avoids an ever-growing
switch over `(state, action)`.

**Inventory & money.** `Inventory` maps `slot → {Product, qty}`. `CoinBank` maps `Denomination →
count`. Amounts are integers in the smallest unit.

**Making change.** When inserted ≥ price, compute `change = inserted − price` against the *current*
coin counts (including the coins just inserted). Greedy (largest coin first) is optimal for canonical
coin systems with unlimited coins, but with limited counts it can fail even when a solution exists
(e.g. needing 6 from {5×1, 2×3}: greedy takes 5, then has no 1). Use a small DP / backtracking over
counts, or greedy plus verification. If change can't be made, don't sell: reject with "exact change
only" and keep the customer in `ProductSelected` so they can cancel.

**Atomicity.** The sale is all-or-nothing: verify stock and change *first*, then decrement inventory,
move coins into the bank, dispense product and change. On any failure (a jam is reported by the
hardware interface), refund the inserted coins and return to `Idle`.

**Separation.** `VendingMachine` orchestrates; `Inventory`, `CoinBank`, `ChangeMaker` and a
`HardwareDispenser` interface are separately testable (fake the hardware in tests).
