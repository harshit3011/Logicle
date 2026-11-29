---
id: frontend-002
slug: browser-internals
title: Browser internals rapid fire
topic: frontend
format: quiz
level: mid
tags: [event-loop, rendering, web-vitals, cors, react]
estimated_minutes: 3
questions:
  - prompt: |
      What does this log?

      ```js
      console.log('A');
      setTimeout(() => console.log('B'), 0);
      Promise.resolve().then(() => console.log('C'));
      console.log('D');
      ```
    kind: mcq
    options: ["A D C B", "A B C D", "A C D B", "A D B C"]
    answer: "A D C B"
    explanation: >-
      Synchronous code runs first (A, D). Then the microtask queue drains (the promise callback, C)
      before the event loop takes the next macrotask (the timer, B).
  - prompt: Which CSS property can typically be animated on the compositor without triggering layout or paint?
    kind: mcq
    options: ["transform", "width", "top", "margin-left"]
    answer: "transform"
    explanation: >-
      `transform` and `opacity` can be handled by the compositor on the GPU. Animating geometry like
      width, top or margin forces layout on every frame, which janks on low-end phones.
  - prompt: Which Core Web Vital measures visual stability? (abbreviation)
    kind: short
    answer: "CLS"
    accept: ["cumulative layout shift"]
    explanation: >-
      Cumulative Layout Shift measures unexpected movement of visible content. LCP measures loading
      and INP measures responsiveness. Reserve space for images and ads to keep CLS low.
  - prompt: Before your `fetch()` with a custom header to another origin, the browser sends an OPTIONS request. Why?
    kind: mcq
    options:
      - "It's a CORS preflight, asking whether the server allows this cross-origin request"
      - "To warm up the TCP connection"
      - "To check whether the cached response is still fresh"
      - "To negotiate HTTP/2"
    answer: "It's a CORS preflight, asking whether the server allows this cross-origin request"
    explanation: >-
      Non-simple requests (custom headers, methods like PUT/DELETE, JSON content type) are
      preflighted. The server must answer with matching Access-Control-Allow-* headers.
      `Access-Control-Max-Age` lets the browser cache the preflight.
  - prompt: In React, why should list items use stable keys (like an ID) instead of the array index when the list can reorder?
    kind: mcq
    options:
      - "So React can match elements across renders and keep the right state and DOM for each item"
      - "Keys make rendering asynchronous"
      - "Keys are needed for CSS selectors"
      - "Index keys cause memory leaks"
    answer: "So React can match elements across renders and keep the right state and DOM for each item"
    explanation: >-
      With index keys, reordering or inserting at the top makes React reuse the wrong component
      instance. Input values, focus and local state then "stick" to the wrong row, and more of the
      DOM gets re-rendered than necessary.
---

Event loop, rendering pipeline and the browser rules that bite.
