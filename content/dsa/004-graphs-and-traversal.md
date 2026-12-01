---
id: dsa-004
slug: graphs-and-traversal
title: Graphs & traversal
topic: dsa
format: quiz
level: mid
tags: [graphs, bfs, dfs, shortest-path, topological-sort]
estimated_minutes: 3
questions:
  - prompt: Shortest path by number of edges in an unweighted graph. Which algorithm?
    kind: mcq
    options: ["Breadth-first search", "Depth-first search", "Dijkstra with a max-heap", "Topological sort"]
    answer: "Breadth-first search"
    explanation: >-
      BFS visits nodes in order of distance from the start, so the first time it reaches a node is
      along a shortest path, in O(V + E). Dijkstra generalises this to non-negative weights with a
      min-priority queue.
  - prompt: Build tasks have "must run after" dependencies. Which ordering puts every task after the tasks it depends on?
    kind: short
    answer: "topological sort"
    accept: ["topological order", "topological sorting", "toposort", "topo sort"]
    explanation: >-
      A topological order exists only for a directed acyclic graph. Kahn's algorithm repeatedly takes
      nodes with no remaining incoming edges; if nodes are left over at the end, there's a cycle.
  - prompt: Why does Dijkstra's algorithm give wrong answers on graphs with negative edge weights?
    kind: mcq
    options:
      - "It finalises a node's distance early, assuming later paths can't be shorter"
      - "It can't handle directed edges"
      - "Its priority queue overflows"
      - "It only works on trees"
    answer: "It finalises a node's distance early, assuming later paths can't be shorter"
    explanation: >-
      Dijkstra's greedy step relies on distances only growing along a path. A negative edge can make
      an already-finalised distance shorter. Bellman-Ford handles negative weights (and detects
      negative cycles) in O(V × E).
  - prompt: How do you detect a cycle in a directed graph with DFS?
    kind: mcq
    options:
      - "Find an edge to a node that is still on the current recursion stack"
      - "Find an edge to any already-visited node"
      - "Check whether E > V"
      - "Run BFS and compare depths"
    answer: "Find an edge to a node that is still on the current recursion stack"
    explanation: >-
      Colour nodes white (unvisited), grey (on the stack) and black (done). An edge to a grey node is
      a back edge, which means a cycle. An edge to a black node is fine in a directed graph, which is
      why "already visited" alone gives false positives.
  - prompt: You need to answer "are these two users in the same friend group?" while friendships are added over time. Which structure fits?
    kind: mcq
    options: ["Union-find (disjoint set union)", "Adjacency matrix", "Binary search tree", "Max-heap"]
    answer: "Union-find (disjoint set union)"
    explanation: >-
      Union-find merges groups and answers "same group?" in almost O(1) amortised time with path
      compression and union by rank. Rerunning BFS after every new friendship would be far slower.
---

The graph questions behind "find the shortest", "order these" and "are these connected".
