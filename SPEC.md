I want to build "Logicle" — a Wordle-style daily interview prep game for developers on tech
Twitter, covering many engineering topics, with a GitHub-inspired look. Read this whole spec,
propose a plan and folder structure, and wait for my OK before writing any code.

## Concept
- ONE global DAILY challenge, same for everyone, resetting at 00:00 UTC, numbered (#1, #2, ...)
  from a launch date. The topic rotates by weekday via a configurable rotation, e.g.
  Mon System Design · Tue Databases · Wed LLD · Thu Networking & OS · Fri GenAI & Agentic AI ·
  Sat DevOps & Cloud · Sun DSA. I must be able to override any specific date.
- Unlimited PRACTICE mode: random challenge filtered by topic, format, and level.
- Design the schema so per-topic daily tracks can be added later without a rewrite
  (daily_schedule keyed by date + track, with "mix" as the only track in v1).

## Topics (data-driven, in a topics table seeded from config — not hardcoded enums)
system-design, lld, databases, networking, os-concurrency, dsa, backend-apis, devops-cloud,
genai-agentic, frontend. Each topic has slug, name, emoji, color.

## Two challenge formats
1. DESIGN (open-ended): prompt → timer → up to 3 hints unlocked one at a time → "Push" →
   reference answer + 5-6 key points → user ticks the key points they covered → score.
2. QUIZ (rapid fire): 5 questions, each multiple-choice (single correct) or short exact-match
   answer, 30s soft timer each, explanation shown after each answer → score.

## Share format (copy-to-clipboard, Wordle style)
Design:
  Logicle #42 · 🗄️ Databases · 18:32
  🟩🟩⬛🟩🟨🟩
  4/5 key points · 1 hint
Quiz:
  Logicle #43 · 🌐 Networking · Quiz
  🟩🟩🟥🟩🟩  4/5 · 1:47
(🟩 covered/correct, ⬛ missed, 🟥 wrong, 🟨 hint used) + site URL.
Also offer a "Share on X" button using the web intent URL with the text prefilled.

## Name & visual theme
App name lives in ONE constant (frontend + backend) so it's trivial to rename.
GitHub-inspired dark theme — inspired, NOT a clone: no GitHub/Octocat logos or copied assets.
- Palette as Tailwind theme tokens: canvas #0d1117, surface #161b22, border #30363d,
  text #e6edf3, muted #7d8590, accent #2f81f7, success #3fb950, danger #f85149,
  attention #d29922. Define light-variant tokens too (no UI toggle needed in v1).
- Typography: Inter or system sans for UI; JetBrains Mono / ui-monospace for timers,
  numbers, code, and the share preview.
- Profile/history page: contribution-graph style heatmap of daily results
  (cell intensity = score %), plus current and longest streak and per-topic stats.
- Topic chips styled like issue labels using each topic's color.
- Challenge header styled like an issue: "#42 <title>" · "opened today" · label chips.
- Light git flavour, kept subtle: primary submit button "Push"; results card styled like a
  merged PR ("✓ Merged · 4/5 key points"). Don't overdo puns elsewhere.
- Subtle borders, 6px radius, minimal shadows, no gradients. Mobile-first — most players
  arrive from a tweet on their phone.

## Stack
- Backend: Go, net/http + chi, Postgres via pgx, plain SQL or sqlc, no ORM, slog logging.
- Frontend: React + Vite + TypeScript + Tailwind.
- Local dev: docker-compose (api, postgres). Makefile targets: dev, test, migrate, seed.
- Single Go service. No microservices, no queues, no Redis in v1. Expected load is small
  (tens of thousands of plays/day max); the daily payload is CDN-cacheable and writes are
  one result per player per day. Keep it boring.

## Content
Challenges are markdown files with YAML frontmatter in /content/<topic>/, synced into Postgres
by a seed command (idempotent upsert by id).
Common frontmatter: id, slug, title, topic, format (design | quiz), level (junior|mid|senior),
tags[], estimated_minutes.
- design: hints[3], key_points[5-6] (short, checkable statements);
  body = prompt with requirements/constraints + a "## Reference answer" section.
- quiz: questions[5], each { prompt, kind: mcq|short, options[], answer, explanation }.
Validate all content on seed and fail loudly with file + field on errors.

## Data
Tables: topics, challenges, daily_schedule (date, track, challenge_id),
weekday_rotation (track, weekday, topic),
results (anon_device_id, challenge_id, date, track, mode, format, time_seconds, hints_used,
score, max_score, detail jsonb, created_at; unique on device+date+track for daily mode).
If no explicit schedule exists for a date, pick an unused challenge of that weekday's topic
deterministically (seeded by date) so the daily never breaks.

## API
GET  /api/topics
GET  /api/daily                          → today's challenge WITHOUT hints/key points/answers
GET  /api/challenges/:id/hint/:n         → design hint n (1-3)
POST /api/challenges/:id/reveal          → design reference answer + key points
POST /api/challenges/:id/quiz/:q/answer  → check one quiz answer → correct + explanation
POST /api/results                        → submit result (rate limited per device + IP;
                                           daily mode once per device)
GET  /api/daily/stats                    → plays, avg time, score + hint distributions,
                                           percentile for a given score/time
GET  /api/practice?topic=&format=&level= → random challenge
GET  /og/daily.png                       → Open Graph image in the app theme: number,
                                           topic emoji/name, title
Daily + stats responses send CDN-friendly Cache-Control headers (short TTL for stats).
Consistent error JSON and input validation on every endpoint.

## Client
- Anonymous device id (uuid in localStorage); streaks, history, per-topic stats,
  and "already played today" state in localStorage.
- Timer survives page refresh (store the start timestamp).
- Spoiler safety: never ship hints, key points, or answers in initial payloads.
- Home shows today's topic + a "tomorrow: <topic>" teaser and a countdown to reset.

## Seed content
Create the format plus 2 high-quality challenges per topic (networking/os/dsa lean quiz;
system-design/lld lean design; others mixed). I'll write the rest myself.

## Quality
- Tests: daily selection (UTC date, rotation, override, fallback), quiz answer checking,
  result validation, stats aggregation, rate limiting, content validation.
- README: setup, mermaid architecture diagram, "how to add a challenge", how to edit the
  rotation/schedule.
- Dockerfile for the API; deploy notes for Cloudflare Pages or Vercel (frontend),
  Fly.io or Render (API), Neon (Postgres).

## NOT in v1
Accounts/login, AI grading of written answers, leaderboards, comments, per-topic daily tracks.
Leave clean seams for GitHub OAuth, an AI-grading endpoint, and tracks.

## Milestones
1. Skeleton, docker-compose, migrations, topics, content loader + validation + seed content
2. API endpoints + tests
3. Frontend: theme tokens + daily flow for both formats → score → share
4. Stats, practice mode, topic filters, profile heatmap
5. OG image, polish, README, deploy configs
Work milestone by milestone and stop for my review after each one.