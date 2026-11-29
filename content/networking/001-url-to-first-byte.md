---
id: networking-001
slug: url-to-first-byte
title: From URL to first byte
topic: networking
format: quiz
level: junior
tags: [dns, tcp, tls, http]
estimated_minutes: 3
questions:
  - prompt: Which DNS record type maps a hostname to an IPv4 address?
    kind: mcq
    options: ["A", "AAAA", "CNAME", "MX"]
    answer: "A"
    explanation: >-
      A records hold IPv4 addresses, AAAA records hold IPv6, CNAME aliases one name to another, and
      MX names the mail servers for a domain.
  - prompt: What is the default TCP port for HTTPS?
    kind: short
    answer: "443"
    accept: ["port 443", "tcp 443"]
    explanation: HTTP defaults to 80 and HTTPS to 443. HTTP/3 also uses 443, but over UDP.
  - prompt: What is the order of the TCP three-way handshake?
    kind: mcq
    options: ["SYN → SYN-ACK → ACK", "SYN → ACK → FIN", "HELLO → ACK → SYN", "SYN → SYN → ACK"]
    answer: "SYN → SYN-ACK → ACK"
    explanation: >-
      The client sends SYN with its initial sequence number. The server replies SYN-ACK
      (acknowledging the client's and sending its own), and the client ACKs. That costs one round trip
      before any data flows.
  - prompt: For a fresh connection (no session resumption), how many round trips does a TLS 1.3 handshake add before the client can send its HTTP request?
    kind: mcq
    options: ["0-RTT", "1-RTT", "2-RTT", "3-RTT"]
    answer: "1-RTT"
    explanation: >-
      TLS 1.3 cut the full handshake to one round trip (TLS 1.2 needed two). 0-RTT exists only for
      resumed sessions, and that early data can be replayed, so it should only carry idempotent
      requests.
  - prompt: Which HTTP/1.1 request header tells the server which website the client wants, so many sites can share one IP address?
    kind: short
    answer: "Host"
    accept: ["host header", "host:"]
    explanation: >-
      The Host header enables name-based virtual hosting. For HTTPS the server needs the name even
      before decrypting, which is what the TLS SNI (Server Name Indication) extension provides.
---

What actually happens between hitting Enter and the first byte coming back?
