---
id: system-design-004
slug: chat-messaging
title: Design a 1:1 and group chat service
topic: system-design
format: design
level: senior
tags: [websockets, messaging, fan-out, ordering]
estimated_minutes: 35
hints:
  - A user's WebSocket lands on one of many gateway servers. How does a message from Alice, connected to gateway 3, reach Bob on gateway 17?
  - How do you order messages in a conversation when two people send at the same moment, and how does a client that was offline catch up?
  - Group chats with 5,000 members change the fan-out maths. Do you write to every member's inbox, or have members read from the conversation?
key_points:
  - Uses persistent connections (WebSockets) on stateless gateways plus a presence/routing registry to find a user's gateway
  - Persists the message before acknowledging, then delivers; offline users catch up later or get a push notification
  - Orders messages per conversation with a server-assigned sequence number, and dedups with client message ids
  - Clients sync by asking for messages after their last seen sequence per conversation
  - Stores messages partitioned by conversation id (e.g. Cassandra/DynamoDB) with time-ordered keys
  - Handles large groups by fanning out on read, and treats read receipts and typing as cheaper, lossy signals
---

Design the backend for a chat app like a simple WhatsApp/Slack DM.

### Requirements
- 1:1 and group chats (groups up to 5,000 members).
- Messages arrive in real time when the recipient is online; offline users get them on reconnect,
  plus a push notification.
- Message history on every device; per-conversation ordering must be consistent for everyone.
- Delivered / read indicators, typing indicators.

### Constraints
- 50M daily active users, ~20 messages per user per day.
- A user can be connected from phone and laptop at once.
- A sent message must never be lost once the sender sees it as "sent".

## Reference answer

**Connections.** Clients hold a WebSocket to a fleet of **gateway** servers behind a load balancer.
Gateways are stateless apart from the open sockets. On connect, a gateway records
`user → [gateway_id, device_id]` in a presence registry (Redis with TTL heartbeats).

**Send path.**
1. Client sends `{conversation_id, client_msg_id, body}` over its socket.
2. The **chat service** checks membership, assigns the next **per-conversation sequence number**
   (e.g. an atomic counter per conversation, or a single-writer partition per conversation), and
   **persists** the message. Only now does it ack the sender ("sent ✓").
3. It publishes to a queue (Kafka, partitioned by conversation id, which preserves order).
4. A **delivery** worker looks up each recipient's gateways in the presence registry and pushes the
   message to them. Recipients with no live connection get a push notification (APNs/FCM).

`client_msg_id` makes retries idempotent: a resend after a timeout returns the original sequence
number instead of creating a duplicate.

**Ordering and sync.** Ordering is per conversation, never global. Clients keep
`last_seq` per conversation; on reconnect they call `sync(conversation_id, after=last_seq)` and
page through what they missed. Gaps in the sequence tell a client it missed something.

**Storage.** Messages go in a wide-column store keyed by `(conversation_id, seq)`, which makes
"latest 50" and "after seq N" cheap range reads. Per-user conversation lists (with last message
and unread counts) live in a separate table updated on send.

**Groups.** For small groups, fan out on write (deliver to each online member). For large groups,
store the message once and **fan out on read**: members fetch from the conversation, and the
delivery step only nudges online members ("conversation X has new messages") rather than copying
the message 5,000 times.

**Receipts and typing.** Delivered/read receipts are stored as each member's "read up to seq N"
per conversation, which is one small update instead of one per message. Typing indicators are
fire-and-forget over the socket and never stored.

**Scale.** 50M × 20 = 1B messages/day, about 12k/s on average and several times that at peak,
which is comfortable for a partitioned log plus a wide-column store. Gateways scale on connection
count (tens of thousands of sockets each).
