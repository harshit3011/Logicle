---
id: networking-002
slug: transport-and-modern-http
title: TCP, QUIC & modern HTTP
topic: networking
format: quiz
level: mid
tags: [tcp, quic, http2, http3]
estimated_minutes: 3
questions:
  - prompt: HTTP/3 runs on top of which transport?
    kind: mcq
    options: ["QUIC over UDP", "TCP", "SCTP", "TLS over TCP"]
    answer: "QUIC over UDP"
    explanation: >-
      HTTP/3 maps HTTP onto QUIC, a transport built on UDP with TLS 1.3 integrated into its
      handshake. Building on UDP let QUIC evolve in user space without waiting for OS kernels and
      middleboxes to change.
  - prompt: Which problem does HTTP/2 still have that HTTP/3 fixes?
    kind: mcq
    options:
      - "Head-of-line blocking at the TCP layer"
      - "No header compression"
      - "Only one request per connection"
      - "No support for binary framing"
    answer: "Head-of-line blocking at the TCP layer"
    explanation: >-
      HTTP/2 multiplexes many streams over one TCP connection, but TCP delivers bytes strictly in
      order, so a single lost packet stalls every stream. QUIC streams are independent, so a loss only
      stalls the stream it belongs to.
  - prompt: Name the TCP state the side that actively closes a connection enters, which lingers for 2×MSL.
    kind: short
    answer: "TIME_WAIT"
    accept: ["TIME-WAIT", "TIME WAIT", "TIMEWAIT"]
    explanation: >-
      TIME_WAIT makes sure the final ACK can be retransmitted and that stray segments from the old
      connection die before the same 4-tuple is reused. Busy clients that open many short connections
      can exhaust ephemeral ports this way; connection pooling and keep-alive help.
  - prompt: Nagle's algorithm combined with delayed ACKs commonly causes what?
    kind: mcq
    options: ["Extra latency on small writes", "Packet loss", "Duplicate packets", "Connection resets"]
    answer: "Extra latency on small writes"
    explanation: >-
      Nagle holds back small segments while earlier data is unacknowledged, and the receiver's delayed
      ACK waits up to ~40 ms or more before acknowledging. Together they produce periodic stalls.
      Latency-sensitive protocols set TCP_NODELAY (Go does this by default).
  - prompt: What does the TCP receive window advertised by a receiver control?
    kind: mcq
    options:
      - "Flow control: how much unacknowledged data the sender may have in flight to that receiver"
      - "Congestion control across the network path"
      - "The maximum segment size"
      - "The retransmission timeout"
    answer: "Flow control: how much unacknowledged data the sender may have in flight to that receiver"
    explanation: >-
      The receive window stops a fast sender from overrunning a slow receiver's buffer. Congestion
      control is a separate, sender-side window (cwnd) that protects the network, and the effective
      limit is the minimum of the two.
---

Transport-layer trivia that shows up in real latency bugs.
