---
id: backend-apis-005
slug: api-styles-and-evolution
title: API styles & evolution
topic: backend-apis
format: quiz
level: mid
tags: [rest, grpc, graphql, versioning, compatibility]
estimated_minutes: 3
questions:
  - prompt: Which change to a public JSON API response is usually backward compatible?
    kind: mcq
    options:
      - "Adding a new optional field"
      - "Renaming a field"
      - "Changing a field from a string to a number"
      - "Removing a field nobody seems to use"
    answer: "Adding a new optional field"
    explanation: >-
      Clients that ignore unknown fields keep working when fields are added. Renames, type changes
      and removals break someone, even for fields that look unused. Make those changes through a new
      version or a long deprecation period.
  - prompt: Which style uses Protocol Buffers over HTTP/2 with generated clients and built-in streaming?
    kind: short
    answer: "gRPC"
    accept: ["grpc"]
    explanation: >-
      gRPC suits internal service-to-service calls: compact binary messages, strict schemas,
      generated clients in many languages and bidirectional streaming. Browsers need a proxy
      (gRPC-Web), which is why public APIs more often stay with REST/JSON.
  - prompt: A mobile screen needs data from 6 REST endpoints. What problem is GraphQL designed to solve here?
    kind: mcq
    options:
      - "Over- and under-fetching: one query returns exactly the fields the screen needs"
      - "Making the server faster"
      - "Replacing the database"
      - "Removing the need for authorisation"
    answer: "Over- and under-fetching: one query returns exactly the fields the screen needs"
    explanation: >-
      The client describes the shape it wants in one request. The trade-offs move to the server:
      N+1 resolver queries (use dataloaders), harder HTTP caching, and the need to limit query depth
      and cost.
  - prompt: In protobuf, what must you never do with a field number after the field has been in production?
    kind: mcq
    options:
      - "Reuse it for a different field"
      - "Reserve it"
      - "Add a comment to it"
      - "Mark the field deprecated"
    answer: "Reuse it for a different field"
    explanation: >-
      The wire format identifies fields by number, not name. Reusing a number makes old clients read
      new data as the old field, which corrupts data silently. Delete the field and add the number to
      `reserved` instead.
  - prompt: An endpoint is being retired. Which response header tells clients when it stops working?
    kind: mcq
    options: ["Sunset", "Expires", "Retry-After", "Cache-Control"]
    answer: "Sunset"
    explanation: >-
      The `Sunset` header (RFC 8594) gives the date a resource will stop responding, and is often
      paired with a `Deprecation` header and a link to migration docs. Expires and Cache-Control are
      about caching; Retry-After is about backing off.
---

REST, gRPC, GraphQL, and changing an API without breaking clients.
