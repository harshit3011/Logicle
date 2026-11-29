---
id: databases-001
slug: scale-orders-table
title: Scale an orders table past one Postgres primary
topic: databases
format: design
level: senior
tags: [sharding, partitioning, replication, migration]
estimated_minutes: 25
hints:
  - Before reaching for sharding, what can partitioning, archiving and moving reads elsewhere buy you? Which data is hot and which is cold?
  - "Picking a shard key: which key keeps the most frequent query on a single shard — and what does that choice do to the merchant dashboard?"
  - How do you move from one node to N shards without downtime, and how will you add shards again in two years?
key_points:
  - Partitions by time and archives cold orders before (or alongside) sharding
  - Picks customer_id as the shard key so order history is single-shard; order IDs embed or map to the shard
  - Serves merchant dashboards and finance reports from a separate read model (CDC → OLAP/warehouse)
  - Uses many logical shards mapped onto fewer physical nodes so resharding moves shards instead of rehashing rows
  - Migrates online via backfill + CDC/dual writes, verification, then gradual read and write cutover
  - Avoids cross-shard transactions, or handles them explicitly with sagas and idempotency
---

You run an e-commerce platform on a single Postgres primary with two read replicas. The primary is
struggling and you've been asked for a plan that lasts the next two years.

### Current state
- `orders` has 800M rows, grows ~2M/day, and is 6 TB with indexes.
- Write peaks hit 5k orders/s during sales; primary CPU sits at 85% at peak.
- Autovacuum can't keep up; index bloat is growing.

### Query patterns
1. Customer's order history (by far the most frequent).
2. Fetch a single order by ID (from emails, support tools, webhooks).
3. Merchant dashboard: a merchant's orders by date range, with filters.
4. Finance: monthly revenue reports across everything.

### Constraints
- No downtime longer than a few seconds.
- Orders older than 18 months are almost never read but must be retained for 7 years.

## Reference answer

**1. Buy time first.** Partition `orders` by month (declarative partitioning). Vacuum and index
maintenance then work per partition, old partitions become read-only, and dropping/archiving is a
metadata operation. Move partitions older than 18 months to cheaper storage (a separate archive
database, or Parquet in object storage queryable by the warehouse). That alone cuts the hot working
set dramatically. Push all analytical reads (pattern 4) off the primary immediately.

**2. Shard key.** The hottest query is "orders for customer X", so shard by **`customer_id`**. Order
history becomes a single-shard query, and a customer's orders are naturally co-located with their cart
and payments. Make **order IDs routable**: embed the shard (or a customer hash) in the order ID, or
keep a small `order_id → shard` lookup table/cache so pattern 2 stays a single-shard read.

**3. The cross-cutting queries.** Merchants see orders from every customer, so patterns 3 and 4 would
scatter-gather across all shards. Don't serve them from the OLTP shards. Stream changes via **CDC**
(logical replication / Debezium) into a read model: a merchant-partitioned store (or Elasticsearch)
for dashboards, and a warehouse (BigQuery/Snowflake/ClickHouse) for finance. They're eventually
consistent by seconds, which is acceptable for both.

**4. Logical shards.** Hash `customer_id` into, say, 1024 logical shards, mapped onto 8 physical
nodes at first. Growing means moving whole logical shards to new nodes (copy + catch-up + switch the
mapping), never rehashing every row. Citus or Vitess-style tooling can do this; a small routing
layer works too.

**5. Online migration.**
1. Create the shards and backfill historical data.
2. Tail CDC from the old primary to keep the shards in sync (or dual-write from the app with
   idempotent writes).
3. Verify with row counts, checksums and shadow reads comparing old and new results.
4. Cut reads over gradually behind a flag.
5. Cut writes over with a brief write freeze measured in seconds.
6. Keep the old primary as a fallback for a period.

**6. Transactions.** Design so an order touches a single shard (customer-scoped). Things that span
customers, such as inventory, belong to a different service and use sagas with idempotency keys,
not distributed 2PC.
