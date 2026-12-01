---
id: lld-005
slug: solid-and-patterns
title: SOLID & design patterns rapid fire
topic: lld
format: quiz
level: mid
tags: [solid, design-patterns, oop]
estimated_minutes: 3
questions:
  - prompt: A `Square` subclass of `Rectangle` breaks code that sets width and height separately. Which SOLID principle does it violate?
    kind: mcq
    options: ["Liskov substitution", "Single responsibility", "Interface segregation", "Dependency inversion"]
    answer: "Liskov substitution"
    explanation: >-
      Liskov substitution says a subtype must work anywhere its base type is expected. Callers of
      `Rectangle` assume width and height change independently; a square silently changes both, so
      substituting it breaks them. Modelling both as separate `Shape`s avoids the problem.
  - prompt: You want to add logging and retries around a payment client without changing its class. Which pattern fits best?
    kind: mcq
    options: ["Decorator", "Singleton", "Factory method", "Visitor"]
    answer: "Decorator"
    explanation: >-
      A decorator implements the same interface and wraps another instance, adding behaviour before
      or after delegating. Wrappers stack (`Retrying(Logging(RealClient))`), and callers can't tell
      the difference. Go's HTTP middleware is the same idea.
  - prompt: High-level business code should depend on interfaces, not on concrete database classes. Which principle is this?
    kind: mcq
    options: ["Dependency inversion", "Open/closed", "Liskov substitution", "Don't repeat yourself"]
    answer: "Dependency inversion"
    explanation: >-
      Dependency inversion means both the high-level policy and the low-level detail depend on an
      abstraction, often one owned by the high-level module. This is what lets you test business
      logic with a fake repository and swap Postgres for something else.
  - prompt: Which pattern lets you swap a pricing or sorting algorithm at runtime behind one interface?
    kind: short
    answer: "Strategy"
    accept: ["strategy pattern"]
    explanation: >-
      The Strategy pattern puts each algorithm in its own class behind a common interface, and the
      context holds one and calls it. Adding a new algorithm means adding a class, not editing
      if/else chains, which also follows the open/closed principle.
  - prompt: Why is the Singleton pattern often discouraged in application code?
    kind: mcq
    options:
      - "It hides global state, which makes testing and reasoning harder"
      - "It always causes memory leaks"
      - "It can't be made thread-safe"
      - "It is slower than creating a new object each time"
    answer: "It hides global state, which makes testing and reasoning harder"
    explanation: >-
      A singleton is global mutable state reached from anywhere. Dependencies become invisible, and
      tests can't easily swap in fakes or reset state between runs. Creating one instance at startup
      and passing it in (dependency injection) keeps the "only one" benefit without those costs.
---

Five questions on the vocabulary of object-oriented design interviews.
