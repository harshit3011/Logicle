---
id: databases-005
slug: sql-and-modelling-basics
title: SQL & data modelling basics
topic: databases
format: quiz
level: junior
tags: [sql, joins, normalization, modelling]
estimated_minutes: 3
questions:
  - prompt: You want every customer, including those with no orders. Which join from customers to orders do you use?
    kind: mcq
    options: ["LEFT JOIN", "INNER JOIN", "CROSS JOIN", "RIGHT JOIN from customers"]
    answer: "LEFT JOIN"
    explanation: >-
      `customers LEFT JOIN orders` keeps every customer row and fills order columns with NULL where
      there is no match. An INNER JOIN would drop customers without orders.
  - prompt: Which clause filters groups after aggregation, as in "customers with more than 5 orders"?
    kind: short
    answer: "HAVING"
    accept: ["having clause"]
    explanation: >-
      WHERE filters rows before grouping; HAVING filters groups after aggregation, for example
      `GROUP BY customer_id HAVING count(*) > 5`.
  - prompt: How do you model a many-to-many relationship between students and courses?
    kind: mcq
    options:
      - "A join table, e.g. enrollments(student_id, course_id)"
      - "A comma-separated list of course ids on each student"
      - "A course_id column on students"
      - "One table per course"
    answer: "A join table, e.g. enrollments(student_id, course_id)"
    explanation: >-
      A join (junction) table with a foreign key to each side, and a primary key or unique
      constraint on the pair, is the standard design. It can also hold facts about the relationship
      itself, such as the enrolment date or grade.
  - prompt: What does `WHERE discount = NULL` return in standard SQL?
    kind: mcq
    options: ["No rows", "Rows where discount is NULL", "An error", "Every row"]
    answer: "No rows"
    explanation: >-
      Comparing anything to NULL with `=` gives UNKNOWN, not TRUE, so no row matches. Use
      `discount IS NULL`. The same three-valued logic catches people out with `NOT IN` on a
      subquery that contains NULLs.
  - prompt: Storing a customer's address on every order row instead of in a customers table is an example of what?
    kind: mcq
    options: ["Denormalization", "Normalization", "Sharding", "Indexing"]
    answer: "Denormalization"
    explanation: >-
      Duplicating data trades update anomalies (change it in one place, forget another) for simpler
      or faster reads. It can still be the right call: the address on an order is a snapshot of
      where it shipped, which should not change when the customer moves.
---

The SQL questions that come up in almost every backend interview.
