---
id: dsa-003
slug: autocomplete-top-k
title: Design autocomplete with top-k suggestions
topic: dsa
format: design
level: mid
tags: [trie, heap, top-k, strings]
estimated_minutes: 25
hints:
  - Which structure finds every stored word with a given prefix without scanning the whole list?
  - Collecting every word under the prefix "a" and sorting them is far too slow. What could each node store so the answer is already waiting there?
  - Counts change as people search. How does an update reach the precomputed answers, and how often must that happen?
key_points:
  - Uses a trie (or a sorted array with binary search for the prefix range) to find the prefix in O(length of prefix)
  - Caches the top k completions at each trie node so a lookup is O(prefix length + k)
  - Explains the update cost of cached top-k (walking the word's path) and the memory trade-off
  - Uses a min-heap of size k, or merging children's top-k lists, to build each node's top-k
  - Keeps the structure read-optimised by rebuilding periodically from aggregated counts rather than updating per keystroke
  - Mentions compressing the trie (radix tree) and handling case, Unicode and very short prefixes
---

Design the data structure behind a search box that suggests completions as the user types.

### Requirements
- Given a prefix, return the 5 most frequent past searches that start with it.
- About 10 million distinct queries, each with a count.
- Lookups must be very fast (well under a millisecond) because they run on every keystroke.
- Counts change as people search; suggestions can be a few minutes stale.

### Discuss
- The structure and the complexity of a lookup.
- How counts get updated.
- Memory use.

## Reference answer

**Find the prefix.** A **trie**: each node is a character, and the path from the root spells a
prefix. Reaching the node for `"pyt"` is O(p), where p is the prefix length, no matter how many
words are stored. (A sorted array of queries with binary search for the prefix range also works and
is very memory-efficient, but the top-k problem remains.)

**Top-k.** Collecting every word under a short prefix like `"a"` means millions of words, which is
too slow. Instead, **store the top-k completions (with counts) in each node**. A lookup walks to the
prefix node and returns its list: O(p + k).

Building it: compute bottom-up, where each node's top-k is the best k among its own word (if it ends
a query) and its children's top-k lists. Merge with a min-heap of size k: O(children × k log k) per
node, done once.

**Updates.** When a query's count changes, walk its path from the root and update each node's top-k
list (insert, or re-sort its position). That's O(L × k) per update, where L is the query length.
Per-keystroke updates at 100k searches/second would be wasteful. Since a few minutes of staleness is
fine, aggregate counts in a log or stream and **rebuild** (or patch) the trie every few minutes, then
swap it in atomically. Readers never see a half-built structure.

**Memory.** 10M queries × average 20 characters gives far fewer nodes than 200M because prefixes
are shared, but every node carrying k entries adds up. Reduce it by:
- a **radix tree** (compress single-child chains into one edge),
- storing query ids instead of strings in the top-k lists,
- only caching top-k at the first few levels and computing deeper ones on demand,
- precomputing the most common short prefixes into a plain hash map.

**Details.** Normalise case and Unicode (NFKC, lower-casing) before inserting and looking up,
filter blocked terms at build time, and possibly personalise by blending global suggestions with the
user's own recent searches.
