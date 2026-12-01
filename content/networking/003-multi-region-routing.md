---
id: networking-003
slug: multi-region-traffic-routing
title: Route users to the nearest healthy region
topic: networking
format: design
level: senior
tags: [dns, anycast, load-balancing, failover]
estimated_minutes: 30
hints:
  - Compare GeoDNS / latency-based DNS with anycast. What decides which region a user reaches in each case, and how quickly does a change take effect?
  - When a region fails, what has to notice, and how long do clients keep going to the old place? Think about DNS TTLs and resolvers that ignore them.
  - Users in Mumbai hit the API over a long path. What can you terminate close to them even if the data lives far away?
key_points:
  - Compares GeoDNS/latency-based DNS with anycast and their trade-offs in control and failover speed
  - Uses health checks at the routing layer to pull a failed region out automatically
  - Explains that DNS failover is bounded by TTLs and resolver caching, so keeps TTLs short or uses anycast
  - Terminates TLS and TCP at nearby edge PoPs and reuses warm connections back to the origin
  - Addresses data locality, e.g. reads served regionally while writes go to the home region of the data
  - Avoids cascading overload on failover with capacity headroom, load shedding and gradual traffic shifting
---

Your API runs in three regions: `us-east`, `eu-west` and `ap-south`. Design how user traffic
reaches them.

### Requirements
- Users should reach the region with the lowest latency for them.
- If a region (or its load balancer) goes down, traffic should move to the others within a minute
  or two.
- You must be able to drain a region for maintenance and shift traffic gradually (e.g. 10% at a
  time).

### Constraints
- Users are global and mostly on mobile networks.
- The primary database for each customer lives in one region; data replicates to the others with
  a delay of a few seconds.

## Reference answer

**Steering options.**
- **Latency-based / GeoDNS** (Route 53, Cloud DNS, NS1): the DNS answer depends on where the
  resolver is. You get fine control (weights, per-country rules, gradual shifts), but changes only
  apply as cached answers expire, and the resolver's location is only a proxy for the user's.
- **Anycast**: every region (or edge PoP) announces the same IP, and BGP sends each user to the
  "closest" one in routing terms. Failover is fast (withdraw the route) and nothing is cached, but
  you have less control over exactly which site gets which users.
A common setup is anycast to a global edge (CDN or global load balancer) plus health-checked origin
selection behind it.

**Health and failover.** The routing layer runs active health checks against each region's
load balancer (a deep `/healthz`, not just a TCP ping) and removes failing regions. For DNS
steering, use short TTLs (30–60 s), but expect some resolvers and clients to cache longer, so you
should still keep the failed region from accepting traffic.

**Edge termination.** Terminate TLS and TCP at a PoP near the user. That saves the handshake round
trips to a distant region (several RTTs on mobile). The edge keeps pooled, warm connections back
to the origins, can cache public GETs, and absorbs DDoS traffic.

**Data locality.** Routing to the nearest region only helps if that region can serve the request.
Serve reads from the regional replica where slightly stale data is acceptable, and send writes
(and read-your-own-writes paths) to the region that owns that customer's data, for example by a
region tag in the customer's token. Pure latency routing is not enough for writes.

**Draining and safety.** Use weighted records or load balancer weights to shift traffic in steps.
Before failing a region over, check that the others have headroom (plan for N−1 capacity), and add
load shedding and rate limits so a failover doesn't overload them in turn.
