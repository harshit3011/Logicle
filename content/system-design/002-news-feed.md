---
id: system-design-002
slug: home-timeline-news-feed
title: Design a home timeline for a social network
topic: system-design
format: design
level: senior
tags: [fan-out, caching, queues, feeds]
estimated_minutes: 30
hints:
  - Compare fan-out-on-write (push each new post into every follower's feed) with fan-out-on-read (assemble the feed when it's requested). What does each cost per post and per read?
  - Now an account with 50M followers posts. Walk through what happens under each model.
  - What exactly do you store in a precomputed feed — full posts or just IDs? How long is a feed, and what about users who haven't opened the app in months?
key_points:
  - Precomputes timelines with fan-out-on-write for regular accounts
  - Handles celebrity accounts with fan-out-on-read, merged at read time (hybrid model)
  - Stores feeds as bounded lists of post IDs in memory (e.g. Redis), hydrated from a post cache
  - Fans out via a queue and worker pool so posting stays fast and retries are safe
  - Skips inactive users during fan-out and rebuilds their feed lazily on next visit
  - Paginates with a cursor (post ID/time) and filters deleted posts and unfollows at read time
---

Design the reverse-chronological home timeline for a social network: when you open the app you see
recent posts from the accounts you follow.

### Requirements
- Load the first page of the timeline fast; infinite scroll for older posts.
- A new post appears in followers' timelines within a few seconds.
- Deleted posts and unfollowed accounts disappear from timelines.
- Ranking/ML is out of scope; order by time.

### Scale & constraints
- 300M daily active users; each opens the timeline ~10 times/day.
- Users follow ~200 accounts on average; some accounts have 50M+ followers.
- ~5k new posts/second on average.
- p99 timeline load under 200 ms.

## Reference answer

**Two basic models.** *Fan-out-on-read* ("pull"): at read time fetch recent posts of all ~200
followees and merge. Writes are cheap, but every timeline load becomes ~200 lookups plus a merge,
and with ~35k timeline loads/s that's far too expensive at p99. *Fan-out-on-write* ("push"): when
someone posts, insert the post ID into every follower's precomputed feed. Reads become a single list
lookup; writes cost O(followers).

**Hybrid.** Push works for typical accounts (hundreds of followers). It breaks for celebrities: one
post from a 50M-follower account means 50M inserts, minutes of lag and huge write spikes. So mark
accounts above a follower threshold as *pull* accounts. A timeline read = the user's precomputed
feed **merged with** recent posts from the few celebrities they follow (cached hot, since millions
of readers share them).

**Storage.** Each feed is a bounded list (e.g. the latest 800 entries) of `post_id` (plus author_id
and timestamp for filtering) in Redis or a similar in-memory store, sharded by user ID. Posts
themselves live in a durable post store and a post cache; the read path fetches IDs and then
multi-gets post bodies (*hydration*). IDs are tiny, so 300M users × 800 × ~16 bytes is a few TB of RAM
across a cluster, which is affordable.

**Write path.** `POST /posts` writes the post durably and enqueues a fan-out job. Workers page
through the follower list and push IDs in batches. Jobs are idempotent (pushing the same ID twice is
deduped), so retries are safe. Posting returns immediately; the latency target of "a few seconds" is
met by the queue.

**Inactive users.** Most registered users aren't daily-active. Skip pushing to users who haven't been
seen for N days. When they come back, rebuild the feed on demand with a pull-style merge, then
resume push.

**Reads & pagination.** Paginate with a cursor (`max_id`/timestamp) instead of offsets, since the feed
changes constantly. Apply deletions and unfollows at read time by filtering (deleted posts are
tombstoned in the post cache; unfollowed authors are filtered against the current follow set), with
background cleanup of the lists.

**Failure modes.** If the feed cache is lost, fall back to pull for affected shards while rebuilding.
Hot celebrity posts are cached and replicated to avoid hot-key overload.
