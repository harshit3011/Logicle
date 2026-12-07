---
# Copy to content/<topic>/NNN-short-name.md. Files/dirs starting with "_" are ignored by seed.
id: topic-000
slug: short-descriptive-slug
title: A rapid-fire round
topic: networking
format: quiz
level: junior
tags: [tcp]
estimated_minutes: 3
# practice_only: true         # optional: never a daily, always in practice (early-days content)
questions:                    # exactly 5
  - prompt: Multiple choice. The answer must match one option exactly.
    kind: mcq
    options: ["Option A", "Option B", "Option C", "Option D"]
    answer: "Option A"
    explanation: Why A is right (and why the tempting wrong answer is wrong).
  - prompt: Short answer, matched case-insensitively, ignoring whitespace.
    kind: short
    answer: "443"
    accept: ["port 443"]      # optional extra accepted spellings
    explanation: Shown after the player answers.
  - prompt: ...
    kind: mcq
    options: ["...", "..."]
    answer: "..."
    explanation: ...
  - prompt: ...
    kind: mcq
    options: ["...", "..."]
    answer: "..."
    explanation: ...
  - prompt: ...
    kind: mcq
    options: ["...", "..."]
    answer: "..."
    explanation: ...
---

Optional intro shown above the first question. Quizzes have no "## Reference answer" section.
