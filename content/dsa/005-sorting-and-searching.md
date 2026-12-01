---
id: dsa-005
slug: sorting-and-searching
title: Sorting & searching
topic: dsa
format: quiz
level: junior
tags: [sorting, binary-search, two-pointers, complexity]
estimated_minutes: 3
questions:
  - prompt: Binary search needs the input to be what?
    kind: short
    answer: "sorted"
    accept: ["sorted array", "ordered", "in order"]
    explanation: >-
      Binary search halves the range on each step by comparing with the middle element, which only
      works when everything to one side is smaller. On sorted input it finds an item in O(log n).
  - prompt: You sort people by age, and people with the same age must keep their original order. What property do you need?
    kind: mcq
    options: ["A stable sort", "An in-place sort", "A comparison sort", "A sort with O(n) worst case"]
    answer: "A stable sort"
    explanation: >-
      A stable sort keeps equal elements in their original relative order. Merge sort and Timsort
      (Python, Java objects) are stable; a typical quicksort and heapsort are not. Stability lets you
      sort by name first and then by age to get "age, then name".
  - prompt: Quicksort is O(n log n) on average. When does a naive version (first element as pivot) hit O(n²)?
    kind: mcq
    options: ["On input that is already sorted", "On random input", "On input with all distinct values", "On very small arrays"]
    answer: "On input that is already sorted"
    explanation: >-
      With the first element as pivot, sorted input splits into sizes 0 and n−1 at every level, so
      there are n levels. Random or median-of-three pivots avoid this in practice, and introsort falls
      back to heapsort if recursion gets too deep.
  - prompt: In a sorted array, find two numbers that add up to a target. What is the best time complexity without extra memory?
    kind: mcq
    options: ["O(n) with two pointers", "O(n log n) with nested binary searches", "O(n²)", "O(log n)"]
    answer: "O(n) with two pointers"
    explanation: >-
      Start one pointer at each end. If the sum is too small, move the left one right; if too big,
      move the right one left. Each step discards one element, so it's O(n) with O(1) extra space.
      For unsorted input, a hash set gives O(n) time with O(n) space.
  - prompt: What is the lower bound on the worst case of any comparison-based sort?
    kind: mcq
    options: ["O(n log n)", "O(n)", "O(log n)", "O(n²)"]
    answer: "O(n log n)"
    explanation: >-
      There are n! possible orderings, and each comparison at best halves the possibilities, so you
      need about log₂(n!) ≈ n log n comparisons. Counting sort and radix sort beat it by not comparing
      elements, which works for bounded integer keys.
---

Classic interview foundations, asked quickly.
