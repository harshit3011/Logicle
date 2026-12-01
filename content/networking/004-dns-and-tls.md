---
id: networking-004
slug: dns-and-tls
title: DNS & TLS rapid fire
topic: networking
format: quiz
level: mid
tags: [dns, tls, certificates, https]
estimated_minutes: 3
questions:
  - prompt: Which DNS record type points a name at another name rather than at an IP address?
    kind: short
    answer: "CNAME"
    accept: ["cname record"]
    explanation: >-
      A CNAME aliases one name to another, for example `www.example.com → example.netlify.app`. It
      can't sit at the zone apex next to other records, which is why providers offer ALIAS/ANAME or
      "CNAME flattening" for the bare domain.
  - prompt: You lower a record's TTL from 1 day to 60 seconds, then immediately change the IP. Why do some users still reach the old IP for hours?
    kind: mcq
    options:
      - "Resolvers cached the old record with the old 1-day TTL"
      - "TTL changes need a domain transfer to apply"
      - "Browsers ignore DNS entirely"
      - "The new TTL only applies to IPv6"
    answer: "Resolvers cached the old record with the old 1-day TTL"
    explanation: >-
      Caches keep the answer for the TTL they were given at the time. Lower the TTL first, wait at
      least the old TTL so caches pick up the short one, and only then change the IP.
  - prompt: How many round trips does a full TLS 1.3 handshake take before the client can send application data?
    kind: mcq
    options: ["1", "2", "3", "0"]
    answer: "1"
    explanation: >-
      TLS 1.3 completes the key exchange in one round trip, down from two in TLS 1.2. With session
      resumption, 0-RTT can send data in the first flight, but that early data can be replayed, so
      it should only carry idempotent requests.
  - prompt: What lets a server on one IP address present the right certificate for each of many hostnames?
    kind: mcq
    options: ["SNI (Server Name Indication)", "OCSP stapling", "HSTS", "ALPN"]
    answer: "SNI (Server Name Indication)"
    explanation: >-
      The client sends the hostname in the ClientHello via SNI, so the server can pick the matching
      certificate before encryption starts. ALPN negotiates the protocol (h2, http/1.1); HSTS and
      OCSP stapling solve different problems.
  - prompt: A browser says the certificate is valid but "not trusted" on some devices only. What is the most likely cause?
    kind: mcq
    options:
      - "The server isn't sending the intermediate certificate in the chain"
      - "The private key is too long"
      - "DNS is misconfigured"
      - "The certificate uses ECDSA"
    answer: "The server isn't sending the intermediate certificate in the chain"
    explanation: >-
      Clients build a chain from the leaf certificate up to a root they trust. If the server omits
      the intermediate, clients that happen to have it cached work and others fail. Serve the full
      chain (leaf plus intermediates) and test with a tool like SSL Labs.
---

Names, certificates and handshakes: the layer most outages hide in.
