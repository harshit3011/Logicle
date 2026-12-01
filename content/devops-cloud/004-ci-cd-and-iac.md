---
id: devops-cloud-004
slug: ci-cd-and-iac
title: CI/CD & infrastructure as code
topic: devops-cloud
format: quiz
level: junior
tags: [ci-cd, terraform, deployment, gitops]
estimated_minutes: 3
questions:
  - prompt: In a canary release, what happens first?
    kind: mcq
    options:
      - "A small share of traffic goes to the new version while you watch its metrics"
      - "The whole fleet switches to the new version at once"
      - "The new version runs alongside the old one with no traffic"
      - "Users choose which version they want"
    answer: "A small share of traffic goes to the new version while you watch its metrics"
    explanation: >-
      A canary sends, say, 5% of traffic to the new version, compares its error rate and latency
      with the old one, then increases the share or rolls back automatically. Bugs reach a few users
      instead of all of them.
  - prompt: Which Terraform command shows what would change without changing anything?
    kind: short
    answer: "terraform plan"
    accept: ["plan"]
    explanation: >-
      `terraform plan` compares the configuration with the state and the real infrastructure and
      prints the creates, updates and destroys it would make. Review plans in pull requests, and
      `apply` the exact saved plan you reviewed.
  - prompt: Why should the same build artifact (e.g. one image digest) be deployed to staging and then production?
    kind: mcq
    options:
      - "So production runs exactly what was tested, not a rebuild that could differ"
      - "Because rebuilding is always slower"
      - "Because registries only keep one image"
      - "So staging and production share a database"
    answer: "So production runs exactly what was tested, not a rebuild that could differ"
    explanation: >-
      Rebuilding per environment can pull different dependency versions or base images. Build once,
      tag the artifact by commit or digest, promote that same artifact through environments, and keep
      environment differences in configuration.
  - prompt: Someone changed a security group by hand in the cloud console, so it no longer matches the Terraform code. What is this called?
    kind: mcq
    options: ["Configuration drift", "A merge conflict", "A race condition", "Blue-green deployment"]
    answer: "Configuration drift"
    explanation: >-
      Drift is when real infrastructure differs from code. The next `apply` may silently undo the
      manual fix, or the code no longer documents reality. Detect it with scheduled plans and make
      every change through code.
  - prompt: Where should a CI pipeline get the cloud credentials it uses to deploy?
    kind: mcq
    options:
      - "Short-lived credentials from the CI provider's identity (e.g. OIDC federation)"
      - "An access key committed to the repo"
      - "A long-lived admin key pasted into the build script"
      - "The developer's personal credentials"
    answer: "Short-lived credentials from the CI provider's identity (e.g. OIDC federation)"
    explanation: >-
      With OIDC, the CI job proves its identity to the cloud and gets temporary credentials scoped
      to a deploy role. There's no long-lived secret to leak, and you can restrict it by repo and
      branch.
---

How code gets from a merge to production safely.
