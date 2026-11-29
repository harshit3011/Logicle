---
id: frontend-001
slug: infinite-feed-component
title: Design an infinite-scroll feed component
topic: frontend
format: design
level: mid
tags: [performance, virtualization, accessibility, react]
estimated_minutes: 25
hints:
  - What triggers loading the next page — scroll events or something cheaper? How do you avoid duplicate or out-of-order page requests?
  - With 10,000 items loaded, what happens to the DOM? How do you render only what's visible when items have different heights?
  - Late-loading images and new posts arriving at the top can both move content under the reader. How do you keep their position stable?
key_points:
  - Fetches the next cursor page when an IntersectionObserver sentinel appears, with in-flight dedupe and error/retry state
  - Virtualizes the list (visible window + overscan) and measures variable item heights
  - Prevents layout shift by reserving media space (width/height or aspect-ratio) and anchoring scroll
  - Buffers new top items behind a "N new posts" pill instead of inserting them above the reader
  - Restores scroll position on back navigation by caching loaded pages plus an anchor item/offset
  - Stays accessible with feed/article semantics, focus management and a "Load more" fallback
---

Design a reusable infinite-scrolling feed component for a web app: a timeline of posts, many with
images.

### Requirements
- Loads more items automatically as the user scrolls down.
- Stays smooth with 10,000+ items loaded.
- Items have variable heights (text length, images that load late).
- Opening a post and pressing Back returns the user to exactly where they were.
- New posts that arrive while reading appear as a "12 new posts" pill, without the view jumping.
- Usable with keyboard and screen readers.

### Constraints
- Must perform well on mid-range Android phones.
- The API returns cursor-paginated pages of 20 items.

## Reference answer

**Loading.** Place a sentinel element near the end of the list and watch it with
**IntersectionObserver** (with `rootMargin` of about one viewport, so loading starts early). Don't use
scroll handlers. Keep page state in a store or query cache (`pages[], nextCursor, status`). Only one
request may be in flight per cursor, and stale responses are ignored (track a request ID). Show a
skeleton while loading and an inline "Couldn't load, retry" button on errors, and stop when
`nextCursor` is null.

**Virtualization.** Rendering 10k complex rows makes the DOM huge, slowing layout and spiking memory.
Render only the visible window plus some overscan, inside a spacer of the total height. With variable
heights, use estimated heights at first, **measure** real heights with a ResizeObserver once rendered,
cache them by item ID, and correct the offsets. Libraries like TanStack Virtual do this. Memoize row
components so scrolling doesn't re-render everything.

**Layout stability.** Give images explicit `width`/`height` or CSS `aspect-ratio` from API metadata
so space is reserved before they load (this is what keeps CLS low). Use `overflow-anchor` or manual
scroll anchoring: when content above the viewport changes height, adjust `scrollTop` by the delta so
the item being read stays put.

**New items.** Poll or subscribe for newer items, but don't insert them while the user is scrolled
down. Buffer them and show a "N new posts" pill. Tapping it prepends them and scrolls to the top. If
the user is already at the very top, insert directly.

**Back navigation.** Keep loaded pages in a cache that outlives the route (query cache or history
state), and save the anchor item ID plus its offset when navigating away. On return, render from the
cache synchronously and restore the position before paint. Don't refetch from page 1.

**Accessibility.** Use `role="feed"` with `role="article"` items (`aria-posinset`/`aria-setsize`,
with setsize `-1` when unknown) and `aria-busy` while loading. Every item must be focusable, with
predictable focus when items load. Infinite scroll traps keyboard users before the footer, so offer a
visible "Load more" button as a fallback and keep footer links reachable.

**Mobile performance.** Use lazy images (`loading="lazy"`, responsive `srcset`), avoid heavy work on
scroll, stick to `transform`/`opacity` animations, and cap how many pages stay in memory if needed.
