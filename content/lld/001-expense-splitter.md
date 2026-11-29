---
id: lld-001
slug: expense-splitter
title: Design an expense-sharing app's core
topic: lld
format: design
level: mid
tags: [strategy-pattern, money, oop, ledger]
estimated_minutes: 25
hints:
  - Model "how an expense is split" as an interface that, given a total and participants, returns each person's share. Where should validation live — e.g. percentages summing to 100?
  - Floating point and money don't mix. How do you split 100.00 three ways so the shares still add up to exactly 100.00?
  - Balances can be recomputed from all expenses or kept as a running ledger. For "simplify debts", think about each person's single net balance.
key_points:
  - Puts split logic behind a strategy interface (equal, exact, percentage) so new types don't modify existing code
  - Stores money as integer minor units (paise/cents) and distributes rounding remainders deterministically
  - Validates splits (exact amounts sum to total, percentages to 100) before recording anything
  - Maintains balances as a ledger updated per expense, with settlements recorded as entries too
  - Simplifies debts by netting balances and greedily matching the largest debtor to the largest creditor
  - Separates entities (User, Group, Expense) from services (ExpenseService, BalanceService)
---

Design the core classes for an expense-sharing app in the style of a flatmates' "who owes whom"
tracker. Focus on the object model and APIs, not the UI or storage engine.

### Requirements
- Users and groups (a group has members).
- Add an expense: one user paid an amount, split among participants **equally**, by **exact
  amounts**, or by **percentage**.
- Show balances: "you owe Priya ₹450", and per-group totals.
- Record a settlement ("Arjun paid Priya ₹450").
- "Simplify debts" for a group: the minimum-ish set of payments that settles everyone.

### Constraints
- Money must never drift due to rounding: shares always sum to the expense total.
- Adding a new split type (e.g. by shares/weights) must not require editing existing split classes.
- In-memory is fine, but don't paint yourself into a corner for persistence later.

## Reference answer

**Entities.** `User{id, name}`, `Group{id, members}`, `Expense{id, groupId, paidBy, total: Money,
splits: List<Split>, createdAt}`, `Split{userId, amount: Money}`, `Settlement{from, to, amount}`.
`Money` is a value object wrapping a **long of minor units** (paise) plus currency. Never a float.

**Split strategies.**
```
interface SplitStrategy {
  List<Split> split(Money total, List<UserId> participants, SplitParams params);
}
EqualSplit, ExactSplit, PercentSplit   // + SharesSplit later, no edits elsewhere
```
A `SplitStrategyFactory`/registry maps `SplitType → strategy` (open/closed). Each strategy
validates its own params: `ExactSplit` checks the amounts sum to total; `PercentSplit` checks they
sum to 100. Invalid input throws before anything is recorded.

**Rounding.** 10000 paise / 3 = 3333 rem 1. Give the remainder paise one at a time to participants in a
deterministic order (e.g. sorted by user ID, or the payer first): 3334, 3333, 3333. Percent splits
compute floor(total × pct / 100) each and distribute the leftover the same way. Invariant:
`sum(splits) == total`, asserted in `Expense`'s constructor.

**Balances.** `ExpenseService.addExpense()` creates the Expense and calls `BalanceService.apply()`,
which updates a ledger: for each split where `user != paidBy`, `balance[user][paidBy] += amount`
(netting the reverse direction). Settlements are ledger entries in the opposite direction. Keeping
an append-only list of expenses and settlements means balances can always be recomputed, which helps
with persistence and audits.

**Simplify debts.** Compute each member's **net** (paid − owed). Put debtors and creditors in two
max-heaps; repeatedly match the largest debtor with the largest creditor, transfer `min(debt,
credit)`, push back the remainder. This produces at most n−1 payments. (Truly minimizing the count is
NP-hard; greedy is the standard answer.)

**Services & seams.** `ExpenseService`, `BalanceService`, `GroupService`, with repositories behind
interfaces (`ExpenseRepository`), so the in-memory implementation can later swap for a database. Use
a lock or single-writer per group if concurrent adds are possible.
