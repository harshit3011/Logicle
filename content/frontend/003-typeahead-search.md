---
id: frontend-003
slug: typeahead-search-box
title: Design a typeahead search component
topic: frontend
format: design
level: mid
tags: [react, accessibility, debouncing, race-conditions]
estimated_minutes: 25
hints:
  - The user types "rea" and then "react". The response for "rea" arrives after the one for "react". What does the list show, and how do you prevent it?
  - Firing a request on every keystroke hammers the server. What do you add, and what does it cost in perceived speed?
  - A screen-reader user tabs into the box. How do they learn suggestions exist, move through them, and pick one?
key_points:
  - Debounces input (around 150-300 ms) and skips empty or very short queries
  - Prevents stale results from out-of-order responses by aborting old requests or checking the latest query
  - Caches results per query (small LRU) so going back to an earlier prefix is instant
  - Implements the ARIA combobox pattern with listbox and options, aria-activedescendant and keyboard navigation
  - Handles loading, empty and error states without the list flickering
  - Highlights the matched text safely (no raw HTML injection) and supports mouse and touch selection
---

Design a reusable `<SearchBox>` that shows suggestions while the user types, like a site-wide
search for a docs site.

### Requirements
- Suggestions come from `GET /api/suggest?q=...` (about 50–300 ms per request).
- Up to 8 suggestions with the matching part highlighted.
- Keyboard: arrow keys move through suggestions, Enter selects, Escape closes.
- Works with screen readers and on mobile.
- Selecting a suggestion navigates to its page; Enter with no selection runs a full search.

### Constraints
- The suggest API is rate limited; don't send a request for every keystroke.
- Network quality varies a lot.

## Reference answer

**State.** `query`, `results`, `status` (`idle | loading | ready | error`), `activeIndex`, `open`.
Keep the input controlled. Derive what to show from status and results, so a new request doesn't
blank the list (keep showing old results, perhaps dimmed, while loading).

**Debounce.** Wait about 200 ms after the last keystroke before fetching, and don't fetch for empty
or one-character queries. Too long a delay feels sluggish, too short wastes requests.

**Out-of-order responses.** Responses can arrive in any order. Either:
- give each request an `AbortController` and abort the previous one when a new one starts, or
- tag each response with its query and ignore it unless it matches the latest query.
Without this, a slow "rea" response can overwrite the "react" results.

**Caching.** Keep a small LRU map of `query → results`. Backspacing to an earlier prefix shows
results instantly with no request.

**Accessibility (ARIA combobox pattern).**
```html
<input role="combobox" aria-expanded="true" aria-controls="sugg"
       aria-autocomplete="list" aria-activedescendant="sugg-2">
<ul role="listbox" id="sugg">
  <li role="option" id="sugg-2" aria-selected="true">...</li>
</ul>
```
Focus stays in the input; arrow keys change `aria-activedescendant` (focus doesn't move into the
list). Enter selects the active option or submits the search, Escape closes and then clears. Announce
the result count through a polite live region ("5 suggestions").

**Highlighting.** Split the suggestion text around the match and wrap the match in `<mark>` as
React elements. Never build HTML strings from API data with `dangerouslySetInnerHTML`.

**Pointer and touch.** Select on `mousedown`/`pointerdown` (or prevent the input's blur first) so
the list doesn't close before the click lands. Close on outside click. Use large enough touch
targets.

**States.** Show a spinner only if a request takes longer than ~300 ms, show "No results" for empty
results, and on error show a quiet message while leaving full search usable.
