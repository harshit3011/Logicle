# Logicle

A Wordle-style daily interview-prep game for developers: one global challenge per day
(resets 00:00 UTC), plus unlimited practice. Topics rotate by weekday; formats are open-ended
**design** prompts and rapid-fire **quizzes**.

> Status: milestone 4 (daily stats, practice mode, profile). Full README — architecture
> diagram, deploy notes — lands in milestone 5.

**Pages:** `/` today's daily (results card + everyone's score distribution and your
percentile) · `/practice?topic=&format=&level=` unlimited practice; filters live in the URL,
so links like `/practice?topic=databases&format=quiz` can be shared · `/profile` streaks,
a year heatmap of daily scores, per-topic stats and recent plays. Profile data lives in
`localStorage` only (no accounts in v1).

## Quick start

Requirements: Go 1.27+, Node 20+, Docker, GNU make (Windows: `scoop install make`).

```sh
make dev        # Postgres (host port 5433) + API on :8080; the API auto-migrates
make seed       # in another terminal: validate content + upsert into Postgres
make web        # frontend on http://localhost:5173
# Before launch day the daily 404s with "not_launched"; to play a given day locally:
#   LOGICLE_NOW=2026-12-07 docker compose up -d api
```

Other targets: `make validate` (content check, no DB), `make test`, `make test-db`
(integration tests against the `logicle_test` database), `make migrate`, `make db`, `make down`.

## Layout

```
cmd/logicle/        single binary: serve | migrate | seed | validate
config/             app.json (app name & brand constants, shared with the web client),
                    topics.yaml, rotation.yaml (weekday → topics), schedule.yaml (date overrides)
content/<topic>/    challenges as markdown + YAML frontmatter — see content/README.md
internal/content/   loader + validation
internal/store/     Postgres (pgx, plain SQL), migrations runner, idempotent seed sync
internal/httpapi/   HTTP routes (chi)
migrations/         forward-only SQL migrations (embedded)
```

## API

All errors share one shape: `{"error": {"code", "message", "fields"?, "details"?}}`.

| Endpoint | Notes |
|---|---|
| `GET /api/topics` | cached 5 min |
| `GET /api/daily[?track=mix]` | today's challenge, spoiler-free; `tomorrow` teaser; CDN-cached until (at most) the reset |
| `GET /api/daily/stats[?date=&score=&time=]` | plays, avg/median time, score + hint distributions, percentile; cached 30 s |
| `GET /api/practice[?topic=&format=&level=&exclude=a,b]` | random challenge (never today's or a future daily) |
| `GET /api/challenges/:id` | spoiler-free view (for reloading a practice game) |
| `GET /api/challenges/:id/hint/:n` | design hint n (1–3) |
| `POST /api/challenges/:id/reveal` | design reference answer + key points |
| `POST /api/challenges/:id/quiz/:q/answer` | `{"answer": "..."}` → `correct`, `answer`, `explanation` |
| `POST /api/results` | server-scored; daily once per device; rate limited per device + IP |

Spoiler safety: initial payloads never contain hints, key points, answers or explanations; MCQ
options are shuffled deterministically; challenges pinned to a *future* date 404 everywhere.
A daily started before 00:00 UTC can still be submitted for its own day for 2 hours.

Env: `DATABASE_URL`, `PORT`, `AUTO_MIGRATE`, `CORS_ORIGINS` (comma-separated, or `*`),
`CLIENT_IP_HEADER` (trusted proxy header such as `Fly-Client-IP` / `CF-Connecting-IP`; unset =
socket address), `LOG_FORMAT=json`, and dev-only `LOGICLE_NOW=2026-12-07` to play any day locally.

## Renaming the app

Edit `name` in `config/app.json`. The Go binary embeds it and the web client imports it.

## Rotation & schedule

- `config/rotation.yaml` maps each weekday to one or more topics for the `mix` track.
- `config/schedule.yaml` pins a specific challenge to a date. Unlisted dates are auto-picked
  deterministically from the weekday's topics (preferring challenges never used before).
- Run `make seed` after editing either file.
