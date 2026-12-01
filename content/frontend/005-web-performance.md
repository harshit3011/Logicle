---
id: frontend-005
slug: web-performance-vitals
title: Web performance & Core Web Vitals
topic: frontend
format: quiz
level: mid
tags: [performance, core-web-vitals, images, caching]
estimated_minutes: 3
questions:
  - prompt: Which Core Web Vital measures how long the largest image or text block takes to appear?
    kind: short
    answer: "LCP"
    accept: ["largest contentful paint"]
    explanation: >-
      Largest Contentful Paint should be under about 2.5 s. Common fixes: preload the hero image,
      serve it at the right size in a modern format, don't lazy-load it, and cut render-blocking CSS
      and JS.
  - prompt: Content jumps down when an ad or image loads. Which metric gets worse, and what is the usual fix?
    kind: mcq
    options:
      - "CLS; reserve space with width/height or aspect-ratio"
      - "LCP; compress the image"
      - "INP; debounce events"
      - "TTFB; add a CDN"
    answer: "CLS; reserve space with width/height or aspect-ratio"
    explanation: >-
      Cumulative Layout Shift measures unexpected movement. Give images and embeds dimensions (or a
      CSS aspect-ratio) so the browser reserves their space, and don't insert content above what the
      user is reading.
  - prompt: Clicking a button feels laggy because a 400 ms task runs on the main thread. Which metric captures this?
    kind: mcq
    options: ["INP (Interaction to Next Paint)", "LCP", "CLS", "FCP"]
    answer: "INP (Interaction to Next Paint)"
    explanation: >-
      INP measures the delay from a user interaction to the next frame, across the visit. Long tasks
      block it. Split work into chunks, yield to the main thread, move heavy work to a worker, and
      avoid huge synchronous re-renders.
  - prompt: How should a site cache `app.3f9c2a.js`, whose file name contains a content hash?
    kind: mcq
    options:
      - "Cache-Control: public, max-age=31536000, immutable"
      - "Cache-Control: no-store"
      - "Cache-Control: max-age=60"
      - "Don't send any caching headers"
    answer: "Cache-Control: public, max-age=31536000, immutable"
    explanation: >-
      A hashed file name changes whenever the content changes, so the old URL can be cached forever.
      The HTML that references it should be revalidated (`no-cache`), so users pick up new hashes on
      the next load.
  - prompt: What does `loading="lazy"` on an image do?
    kind: mcq
    options:
      - "Defers loading until the image is near the viewport"
      - "Loads a low-quality placeholder first"
      - "Compresses the image in the browser"
      - "Loads the image after all scripts finish"
    answer: "Defers loading until the image is near the viewport"
    explanation: >-
      Native lazy loading saves bandwidth for images below the fold. Don't use it for the main image
      at the top of the page: delaying it makes LCP worse.
---

What makes a page feel fast, measured the way Google measures it.
