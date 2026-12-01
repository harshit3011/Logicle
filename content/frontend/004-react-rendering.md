---
id: frontend-004
slug: react-rendering-and-state
title: React rendering & state
topic: frontend
format: quiz
level: mid
tags: [react, hooks, rendering, performance]
estimated_minutes: 3
questions:
  - prompt: A component calls `setCount(count + 1)` three times in one click handler. Starting from 0, what is count after the re-render?
    kind: mcq
    options: ["1", "3", "0", "2"]
    answer: "1"
    explanation: >-
      All three calls read the same `count` from that render (0), so each one sets it to 1. Use the
      updater form, `setCount(c => c + 1)`, when the next value depends on the previous one; React
      then applies the updates in order and you get 3.
  - prompt: Why do keys matter when rendering a list?
    kind: mcq
    options:
      - "They let React match items between renders so state and DOM stay with the right item"
      - "They make the list render faster in all cases"
      - "They are only used by React DevTools"
      - "They set the HTML id attribute"
    answer: "They let React match items between renders so state and DOM stay with the right item"
    explanation: >-
      React matches children by key. Using the array index as the key breaks when items are inserted,
      removed or reordered: an input's text or a checkbox's state can end up on the wrong row. Use a
      stable id from the data.
  - prompt: A `useEffect` that fetches data depends on an object created during render, and it runs on every render. Why?
    kind: mcq
    options:
      - "A new object is created each render, so the dependency is never equal to the last one"
      - "useEffect always runs on every render"
      - "Fetching inside effects is not allowed"
      - "The component is missing a key"
    answer: "A new object is created each render, so the dependency is never equal to the last one"
    explanation: >-
      Dependencies are compared with Object.is, so a new `{...}` or `[...]` each render always counts
      as changed. Depend on the primitive values instead, create the object inside the effect, or
      memoise it with useMemo.
  - prompt: Which hook keeps a mutable value across renders without causing a re-render when it changes?
    kind: short
    answer: "useRef"
    accept: ["ref", "useref hook"]
    explanation: >-
      A ref is a stable box `{ current }` that persists for the component's lifetime. Changing
      `.current` doesn't re-render, so it suits DOM nodes, timer ids and the latest value for use
      inside callbacks, but not values the UI displays.
  - prompt: In development with StrictMode, why do some effects run twice when a component mounts?
    kind: mcq
    options:
      - "React mounts, unmounts and remounts to expose effects with missing cleanup"
      - "It's a bug in React"
      - "The browser fires DOMContentLoaded twice"
      - "Hot module reload duplicated the component"
    answer: "React mounts, unmounts and remounts to expose effects with missing cleanup"
    explanation: >-
      StrictMode deliberately runs setup, then cleanup, then setup again in development. An effect
      whose cleanup undoes its setup (unsubscribe, clear a timer, abort a fetch) behaves the same,
      and one that doesn't shows its bug right away. Production runs effects once.
---

How React decides what to render, and the bugs that come from it.
