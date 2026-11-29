---
id: devops-cloud-002
slug: containers-and-kubernetes
title: Containers & Kubernetes essentials
topic: devops-cloud
format: quiz
level: mid
tags: [kubernetes, containers, linux, deployments]
estimated_minutes: 3
questions:
  - prompt: What happens when a pod's readiness probe starts failing?
    kind: mcq
    options:
      - "It's removed from Service endpoints but not restarted"
      - "The container is restarted"
      - "The pod is rescheduled onto another node"
      - "The Deployment is rolled back"
    answer: "It's removed from Service endpoints but not restarted"
    explanation: >-
      Readiness answers "should I get traffic?", while liveness answers "should I be restarted?".
      Using liveness probes that depend on downstream services (like the DB) is a classic way to
      cause cascading restarts.
  - prompt: A container exits with code 137 and the reason `OOMKilled`. What happened?
    kind: mcq
    options:
      - "It exceeded its memory limit and the kernel killed it with SIGKILL"
      - "It exceeded its CPU limit"
      - "The image pull failed"
      - "Its liveness probe failed"
    answer: "It exceeded its memory limit and the kernel killed it with SIGKILL"
    explanation: >-
      137 = 128 + 9 (SIGKILL). Exceeding a memory limit gets you killed. Exceeding a CPU limit only
      gets you *throttled*, which shows up as latency instead of crashes.
  - prompt: Which Linux kernel feature enforces a container's CPU and memory limits?
    kind: short
    answer: "cgroups"
    accept: ["cgroup", "control groups", "cgroups v2", "cgroup v2"]
    explanation: >-
      Control groups *limit and account* for resources, while namespaces *isolate* what a process can
      see (PIDs, network, mounts). A container is just a process using both.
  - prompt: "A Deployment has `maxUnavailable: 0` and `maxSurge: 1`. How does a rolling update proceed?"
    kind: mcq
    options:
      - "It adds one new pod at a time and removes an old one only after the new one is Ready"
      - "It kills all old pods first, then starts new ones"
      - "It updates containers in place inside the existing pods"
      - "It needs double capacity for the whole duration"
    answer: "It adds one new pod at a time and removes an old one only after the new one is Ready"
    explanation: >-
      Capacity never drops below the desired replica count, at the cost of a slower rollout and
      needing room for one extra pod.
  - prompt: What does a canary release give you that a plain blue-green switch doesn't?
    kind: mcq
    options:
      - "Real traffic hits the new version gradually, limiting the blast radius"
      - "Instant rollback by flipping all traffic back"
      - "No need for monitoring"
      - "Zero extra infrastructure"
    answer: "Real traffic hits the new version gradually, limiting the blast radius"
    explanation: >-
      Blue-green flips 100% of traffic at once. It's easy to roll back, but every user hits a bad
      release. A canary sends 1% → 5% → 25%... and watches error rates first. It only helps if you
      actually monitor the canary.
---

The parts of Kubernetes that page you at night.
