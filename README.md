# Logicle

A Wordle-style daily interview-prep game for developers: one global challenge per day
(resets 00:00 UTC), plus unlimited practice. Topics rotate by weekday; formats are open-ended
**design** prompts and rapid-fire **quizzes**.

> Status: milestone 1 (skeleton, schema, content pipeline). Full README — architecture diagram,
> deploy notes — lands in milestone 5.

## Quick start

Requirements: Go 1.27+, Docker, GNU make (Windows: `scoop install make`).

```sh
make dev        # Postgres (host port 5433) + API on :8080; the API auto-migrates
make seed       # in another terminal: validate content + upsert into Postgres
curl localhost:8080/healthz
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

## Renaming the app

Edit `name` in `config/app.json`. The Go binary embeds it and the web client imports it.

## Rotation & schedule

- `config/rotation.yaml` maps each weekday to one or more topics for the `mix` track.
- `config/schedule.yaml` pins a specific challenge to a date. Unlisted dates are auto-picked
  deterministically from the weekday's topics (preferring challenges never used before).
- Run `make seed` after editing either file.
