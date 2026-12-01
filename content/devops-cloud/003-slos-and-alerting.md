---
id: devops-cloud-003
slug: slos-and-alerting
title: Design SLOs and alerting for a checkout service
topic: devops-cloud
format: design
level: senior
tags: [sre, slo, alerting, observability]
estimated_minutes: 25
hints:
  - Today you alert on "CPU > 80%" and "any 500 error". Which of those does a customer actually feel, and how many pages a week would they cause?
  - Write one SLI as a ratio of good events to total events. Where would you measure it so it reflects what users experience?
  - A 99.9% monthly target leaves an error budget. How do you alert on burning it fast vs slowly without paging for every blip?
key_points:
  - Defines SLIs as good/total ratios for availability and latency, measured close to the user (LB or client)
  - Sets SLO targets with an explicit error budget, such as 99.9% over 30 days being about 43 minutes
  - Pages on multi-window burn-rate alerts instead of raw thresholds or single errors
  - Sends cause-based signals (CPU, disk, queue depth) to dashboards or tickets, not pages
  - Uses the error budget policy to decide between shipping features and reliability work
  - Makes alerts actionable, with a runbook link, an owner and context from traces and logs
---

The checkout service's on-call engineers get paged about 40 times a week, and real incidents still
reach customers first. Redesign its reliability targets and alerting.

### Requirements
- Measure what customers care about: can they check out, and is it fast enough?
- Page a human only when customers are being hurt, or soon will be.
- Give product and engineering a shared rule for when to slow down feature work.

### Context
- The service runs on Kubernetes behind a load balancer and calls payments and inventory services.
- You have Prometheus-style metrics, logs and traces.

## Reference answer

**SLIs (good events / total events).**
- *Availability:* checkout requests that return a non-5xx response (and don't time out) / all
  checkout requests.
- *Latency:* checkout requests served in under 800 ms / all checkout requests.
Measure at the load balancer, or better from real clients, so you see failures that never reach
the pods (bad deploys, DNS, LB misconfiguration).

**SLOs.** For example 99.9% availability and 99% under 800 ms, over a rolling 30 days. 99.9% leaves
an **error budget** of 0.1%, about 43 minutes of full outage a month, or a 1% error rate for about
three days. Choose targets with the business: higher than needed costs a lot, and nothing is 100%.

**Burn-rate alerts.** Page on how fast the budget is being used, not on single errors:
- *Fast burn:* error rate above 14.4× the budgeted rate over 1 hour **and** over 5 minutes. That
  spends about 2% of the monthly budget in an hour, so page right away.
- *Slow burn:* above 6× over 6 hours and 30 minutes (page), or 1× over 3 days (ticket).
The short window makes the alert stop soon after recovery, and the long window ignores brief blips.
This removes most of the 40 weekly pages.

**Causes go to dashboards.** CPU, memory, pod restarts, queue depth and a slow dependency are
useful context but not pages by themselves. If they matter, the SLO alert fires. Disk filling up
and certificates about to expire are the exceptions: they predict certain failure, so they get a
ticket or page with plenty of lead time.

**Error budget policy.** If the budget is spent, freeze risky launches and spend the time on
reliability until it recovers. If it's healthy, ship faster. This turns "is it reliable enough?"
into a number both sides agree on.

**Actionable alerts.** Every page links to a runbook and a dashboard, names an owning team, and
includes the burn rate and the most-failing endpoints and dependencies (exemplar traces help).
Review every page in a weekly ops meeting and delete or fix alerts nobody acted on.
