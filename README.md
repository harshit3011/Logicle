# Logicle

A Wordle-style daily interview-prep game for developers. Everyone gets the same challenge each
day (it resets at 00:00 UTC), you share a spoiler-free emoji grid, and you can practise as much
as you like in between. Topics rotate by weekday across system design, low-level design,
databases, networking, OS & concurrency, DSA, backend APIs, DevOps & cloud, GenAI & agentic
systems and frontend.

There are two formats:

- **Design**: an open-ended prompt with a running timer and up to 3 hints. Press **Push** to see
  the reference answer and 5–6 key points, then tick the ones you covered.
- **Quiz**: 5 rapid-fire questions (multiple choice or short exact-match answers) with a soft 30 s
  timer each and an explanation after every answer.

```
Logicle #42 · 🗄️ Databases · 18:32
🟩🟩⬛🟩🟩🟨
4/5 key points · 1 hint
https://logicle.example.com
```

| Page | What's there |
|---|---|
| `/` | Today's challenge. Finishing shows the results card (styled as a merged PR), share buttons, everyone's score distribution and your percentile. |
| `/practice?topic=&format=&level=` | Unlimited practice with past dailies and practice-only topics (never a future daily). Filters live in the URL, so `/practice?topic=databases&format=quiz` is shareable. |
| `/profile` | Streaks, a year heatmap of daily scores, per-topic stats and recent plays. |

There are no accounts in v1. A random device id, your history and any in-progress game live in
`localStorage`, and the timer survives a refresh.

## Architecture

One Go binary serves everything: the React app (embedded with `embed.FS`), the JSON API and the
share image. It also embeds the migrations, the challenges and the config, so the production
image is just that binary on distroless (about 25 MB).

```mermaid
flowchart LR
  subgraph Browser
    SPA["React SPA<br/>(Vite · TS · Tailwind)"]
    LS[("localStorage<br/>device id · history<br/>game state · theme")]
    SPA <--> LS
  end

  CF["Cloudflare<br/>DNS · TLS · CDN cache"]

  subgraph Fly["Fly.io (sin): one binary"]
    Web["web app<br/>embedded dist/ · SPA fallback"]
    Router["chi router<br/>security headers · gzip<br/>rate limits · timeouts"]
    Daily["daily resolver<br/>rotation → deterministic pick"]
    Game["game: spoiler-safe views<br/>server-side scoring"]
    Stats["stats: distributions<br/>percentile"]
    OG["og: 1200×630 PNG<br/>(Inter · Twemoji)"]
    Router --> Web & Daily & Game & Stats & OG
  end

  DB[("Postgres (Neon)<br/>topics · challenges<br/>weekday_rotation · daily_schedule<br/>results")]
  Widget["vidya-bodha.com<br/>Question of the Day card"]
  Crawler["X / Slack / iMessage<br/>link crawlers"]

  SPA -- "/, /assets/*, /api/*" --> CF --> Router
  Widget -- "GET /api/today (CORS)" --> CF
  Crawler -- "GET /og/daily.png" --> CF
  Daily & Game & Stats --> DB
  CI["GitHub Actions<br/>logicle release"] -- "migrate + seed<br/>(every deploy)" --> DB
```

A daily play never sends the answer up front:

```mermaid
sequenceDiagram
  participant B as Browser
  participant A as API
  B->>A: GET /api/daily
  A-->>B: prompt, hint count, key-point count (no spoilers)
  B->>A: GET /api/challenges/:id/hint/1 (optional, up to 3)
  B->>A: POST /api/challenges/:id/reveal ("Push")
  A-->>B: reference answer + key points
  B->>A: POST /api/results {device_id, covered_key_points, time, hints}
  A-->>B: server-computed score (once per device per day)
  B->>A: GET /api/daily/stats?score=&time=
  A-->>B: distribution + "better than N%"
```

**How the daily is chosen.** Day *N* is counted from `LAUNCH_DATE` (day 1). For each
UTC date, the API checks `daily_schedule` first (manual pins from `config/schedule.yaml`, plus
earlier automatic picks). If there's no entry, it takes that weekday's topics from
`config/rotation.yaml` and picks deterministically from a hash of the date. Challenges never used
before come first, then the least recently used one. The pick is written back as `auto`, so it
never changes after the fact. When every challenge for a weekday has run, it repeats in
least-recently-used order (no error, no blank day); a weekday with no challenges at all falls
back to any topic.

**What practice can show (no spoilers).** A challenge is offered in practice, or reachable at
`/api/challenges/:id`, only if it isn't scheduled for today or later and either:

- it has already been a daily (on an earlier date), or
- it can never be a daily: its topic is on no weekday (listed under `practice_only` in
  `config/rotation.yaml`), or the challenge itself has `practice_only: true` in its frontmatter
  (see [content/README.md](content/README.md#practice_only-true)).

A rotation challenge that has never run could still be a future first-time daily, so it stays
hidden (404, as if it didn't exist) until the day after it runs. Today's daily is reachable only
as the daily. At launch, practice offers the 10 practice-only challenges (backend APIs and
frontend: 4 design, 6 quiz), and each day adds yesterday's daily. The practice page shows how
many challenges each filter would give, and when a combination is empty it says so (not as an
error) and offers one-click "Any level / Any format / All topics" fallbacks that have results.

## Quick start

Requirements: Go 1.27+, Node 20+, Docker, GNU make (Windows: `scoop install make`).

```sh
make db         # Postgres on host port 5433
make release    # migrate + seed, exactly what a deploy runs
make serve      # API on :8080 (go run, APP_ENV=dev)
make web        # in another terminal: frontend on http://localhost:5173 (proxies /api and /og)
```

Or run the production image locally (web app + API on http://localhost:8080; it runs `release`
first, then `serve`):

```sh
make dev        # docker compose up --build
```

Before launch day, `/api/daily` returns `not_launched` and the site shows a countdown. To play any
day locally, fake the server clock. `DEV_NOW` is honoured **only** when `APP_ENV=dev`. In
production it's ignored (with a warning in the log), so "today" is always the real UTC date there.

```sh
DEV_NOW=2026-12-07 make serve                  # a Monday → system design
DEV_NOW=2026-12-07T09:00:00Z docker compose up
```

A shifted clock writes real rows: the first request for a day saves that day's pick, and plays
are stored under the shifted date. Clean those up before going back to the real clock (or
`docker compose down -v` to start over).

| Make target | Does |
|---|---|
| `make validate` | Check all content and config; no database needed |
| `make test` | Go unit tests (DB tests skip without `TEST_DATABASE_URL`) |
| `make test-db` | Every Go test, including API and store integration tests against `logicle_test` |
| `make test-web` | Vitest + type-check |
| `make migrate` / `make seed` / `make release` | Migrations / content sync / both, against `DATABASE_URL` |
| `make runway` | Upcoming dailies and days until the first repeat |
| `make build` | Frontend + single binary with it embedded → `bin/logicle` |
| `make image` | Production Docker image |
| `make db` / `make down` | Start only Postgres / stop everything |

The web app is embedded only in builds tagged `embedweb` (`make build`, the Dockerfile).
Plain `go run`/`go test` builds serve the API alone, so they don't need a frontend build.

## Adding a challenge

1. Copy a starter from `content/_templates/` (`design.md` or `quiz.md`) to
   `content/<topic>/<topic>-NNN.md`. The folder must be a topic slug from `config/topics.yaml`.
2. Fill in the frontmatter. `id` must be unique and must never change, because results
   reference it. See [content/README.md](content/README.md) for every field and rule.
   - **Design:** exactly 3 hints (gentle → specific), 5–6 checkable key points, and a body
     whose `## Reference answer` heading separates the prompt from the spoiler.
   - **Quiz:** exactly 5 questions. `mcq` takes 2–6 options and `answer` must be one of them;
     `short` is matched case- and whitespace-insensitively, with optional `accept: [...]`
     alternatives.
3. `make validate` reports every problem at once, as `file: field: problem`, plus warnings
   (below) that don't block anything.
4. `make seed` locally. In production, every deploy runs the same sync (`logicle release`)
   before the new version takes traffic.
5. Check the runway: `make runway` locally. In production the deploy summary shows it, and a
   weekly job warns below 14 days (see [Daily runway](#daily-runway)).

Deleting a file retires the challenge (`active = false`) rather than deleting its row, so
history and stats stay intact.

## Rotation and schedule

**Weekday rotation** (`config/rotation.yaml`). List one or more topics for each weekday. When a
day lists several topics, the pick comes from all of them together. Topics deliberately kept
out of dailies go under `practice_only`: their challenges are practice-only, which gives
practice something to offer from day one.

```yaml
tracks:
  mix:
    mon: [system-design]
    thu: [networking, os-concurrency]
    # … all seven days are required
practice_only: [backend-apis, frontend]
```

A weekday's daily repeats every *N* weeks, where *N* is the number of challenges in its
topics. The shortest weekday therefore sets the runway: with 5 challenges on most days, that's
35 days.

**Validation warnings.** `logicle validate` (and `seed`) also warn, without failing, about:

- a topic that has challenges but no weekday and isn't `practice_only` (its content would sit idle),
- a weekday drawing from fewer than 5 challenges (it repeats sooner than every 5 weeks),
- a challenge pinned twice within 5 weeks in `schedule.yaml`.

`seed` additionally warns when a pin lands within 5 weeks of another daily of the same challenge
already in the database (including automatic picks). CI shows warnings as annotations
(`validate -github`), and the real config is kept warning-free by a test.

**Pinning a date** (`config/schedule.yaml`). A pin always wins over rotation, which suits launch
day, holidays and themed weeks:

```yaml
overrides:
  - date: 2026-12-25
    challenge: frontend-001
    # track: mix   (default)
```

Run `make seed` (or deploy) after editing either file. Played days are history: the seed ignores
(and reports) pins for past dates, and for today once anyone has played it, so a typo can't
swap out a daily mid-day. A pin for tomorrow also updates the "Tomorrow" teaser on the site.

**Adding a topic.** Add it to `config/topics.yaml` (slug, name, emoji, label colour), create
`content/<slug>/` and add it to a weekday (or to `practice_only`). The share image needs that emoji's Twemoji PNG in
`internal/og/assets/emoji/`. See `internal/og/assets/LICENSES.md` for the download URL, and
`go test ./internal/og` fails until the PNG is there.

**Renaming the app.** Change `name` in `config/app.json`. The Go binary embeds it, the web client
imports it, and the HTML meta tags are filled from it at build time. The site URL is `APP_URL`,
filled into `index.html` when the server starts, so one image works on any domain.

## API

Every error has the same shape: `{"error": {"code", "message", "fields"?, "details"?}}`.
Validation errors are 422 with per-field messages.

| Endpoint | Notes |
|---|---|
| `GET /api/topics` | Cached 5 min |
| `GET /api/daily[?track=mix]` | Today's challenge with no spoilers and a `tomorrow` teaser. CDN-cached with a weak ETag, never past the reset (see below). |
| `GET /api/today` | Public Question of the Day widget feed (below). The only route with CORS. |
| `GET /api/daily/stats[?date=&score=&time=]` | Plays, average score, median time, score and hint distributions, and your percentile. Cached 30 s. |
| `GET /api/practice[?topic=&format=&level=&exclude=a,b]` | A random past daily or practice-only challenge (see "What practice can show"). 404 when nothing matches yet. |
| `GET /api/practice/availability` | `{date, combos: [{topic, format, level, count}]}`: what practice offers today, for filter counts. No ids. Cached 5 min, never past the reset. |
| `GET /api/challenges/:id` | Spoiler-free view |
| `GET /api/challenges/:id/hint/:n` | Design hint *n* (1–3) |
| `POST /api/challenges/:id/reveal` | Design reference answer and key points |
| `POST /api/challenges/:id/quiz/:q/answer` | `{"answer": "…"}` returns `correct`, `answer` and `explanation` |
| `POST /api/results` | Scored on the server. One daily result per device; rate limited per device and per IP. |
| `GET /og/daily.png` | 1200×630 social card for today (or a launch teaser). Cached until the reset, 1 h at most. |
| `GET /healthz` | `{"status":"ok","version":"<git sha>"}`; 503 if the database is unreachable |
| everything else | The web app: real files from `dist/`, otherwise `index.html` for client routes. `/api/*` and `/og/*` never fall back. |

Spoiler safety:
- Initial payloads never contain hints, key points, answers or explanations.
- MCQ options are shuffled deterministically on the server.
- Quiz results are re-graded on the server.
- A daily started before 00:00 UTC can still be submitted for its own day for 2 hours.

**Caching.** `/api/daily` and `/api/today` send
`public, max-age=60, s-maxage=300, stale-while-revalidate=300`, with every lifetime capped so
`s-maxage + stale-while-revalidate` never reaches past 00:00 UTC. That way no browser or CDN
serves yesterday's challenge. They also carry a weak `ETag` (ignoring `server_time`), so
revalidation gets a `304`. Hashed files under `/assets/` are `immutable` for a year,
`index.html` is `no-cache`, and other static files get 1 hour. Text responses are gzipped.

**Security headers** on every response: a CSP with no `unsafe-inline` scripts (the pre-paint
theme script is allowed by its hash, computed at startup), `frame-ancestors 'none'`, HSTS (when
`APP_URL` is https), `nosniff`, `Referrer-Policy`, `Permissions-Policy` and COOP.

### Question of the Day widget: `GET /api/today`

A read-only, answer-free summary of today's puzzle for an external card on vidya-bodha.com.
Contract **version 1** (fields may be added, never renamed or removed without bumping `version`):

```json
{
  "version": 1,
  "id": "system-design-004",
  "date": "2026-12-07",
  "number": 1,
  "title": "Design 1:1 and group chat",
  "topic": "System Design",
  "difficulty": "hard",
  "playUrl": "https://logicle-app.fly.dev/?utm_source=vidya-bodha&utm_medium=widget&utm_campaign=qotd",
  "resetsAt": "2026-12-08T00:00:00Z"
}
```

- `number` is days since `LAUNCH_DATE` + 1. `topic` is the topic's display name. `difficulty`
  maps content levels: junior → `easy`, mid → `medium`, senior → `hard`.
- It never includes the prompt, options, hints, key points, answers or explanations.
  `TestTodayNeverLeaksAnswers` checks a whole week of responses for both formats.
- **CORS** applies to this route only. An `Origin` listed in `WIDGET_ALLOWED_ORIGINS` is echoed
  back (never `*`), preflights are answered, and `Vary: Origin` is sent. Other origins get the
  same public body but no CORS headers, so browsers won't hand it to their scripts.
- Before launch it returns `404 {"error":{"code":"not_launched",…}}`, with CORS headers so the
  widget can read it.
- Cached like `/api/daily`. It has its own per-IP rate limit (300 burst, 600/min), separate from
  the app's.

## Configuration

Everything is an environment variable. The binary checks them at startup and lists every
missing or malformed one before doing anything, so a bad deploy fails in the release step or
the health check, not on the first request.

| Env var | Required | Default | Purpose |
|---|---|---|---|
| `DATABASE_URL` | serve, migrate, seed, release | none | Postgres connection string. Neon: the direct string, `sslmode=require`. |
| `APP_URL` | serve | none | Public site origin, e.g. `https://logicle.example.com`. Fills `og:url`/`og:image`, the share-card host and the widget's `playUrl`. |
| `LAUNCH_DATE` | serve (optional for runway) | none | The **public** launch day, `YYYY-MM-DD` (UTC). That day's puzzle is #1; before it, the site, `/api/daily`, `/api/today` and the share image show a countdown, and no daily is picked or saved. Never change it after launch: every number, share text and stat counts from it. |
| `PORT` | | `8080` | HTTP port |
| `APP_ENV` | | `prod` | `prod` or `dev`. Only `dev` honours `DEV_NOW`. |
| `DEV_NOW` | | unset | **Dev only.** Pretend it's this date or time (RFC 3339 or `YYYY-MM-DD`). Ignored, with a warning, unless `APP_ENV=dev`. |
| `CLIENT_IP_HEADER` | | unset (socket address) | Trusted proxy header for rate limiting: `Fly-Client-IP` on Fly, `X-Forwarded-For` (rightmost entry) on Render. When that peer is a Cloudflare edge, `CF-Connecting-IP` is used automatically. |
| `WIDGET_ALLOWED_ORIGINS` | | unset (no CORS) | Comma-separated origins allowed to read `GET /api/today`, e.g. `https://vidya-bodha.com,https://www.vidya-bodha.com`. No wildcards. |
| `LOG_FORMAT` | | `text` | `json` in production |

`logicle seed` and `release` use the content and config embedded in the binary. Pass
`-config dir -content dir` to read them from disk instead (the Makefile does).

## Deploying

Production is one Fly.io machine in Singapore (`sin`) running the image, Postgres on **Neon**, and
**Cloudflare** in front for DNS, TLS and caching. Every push to `main` runs
`.github/workflows/deploy.yml`:

1. **Test**: gofmt, vet, content validation, the Go suite against a Postgres service, web tests and build.
2. **Build** the image, tagged with the commit SHA, and push it to `registry.fly.io/logicle-app`.
3. **Release**: `docker run … logicle release` against the production database, using that same
   image. Migrations are forward-only and advisory-locked; the seed is idempotent, locked, and
   never rewrites a day that has been played. If this step fails, nothing is deployed.
4. **Deploy** that exact image with `flyctl deploy --image`.
5. **Smoke test**: wait for `/healthz` to report the new SHA, then check `/`, a client route,
   `/api/daily`, `/api/today` and an unknown API path.

Pull requests run step 1 plus a Docker build.

### 1. Neon (database)

1. Create a project at neon.tech. Pick the region closest to Mumbai: AWS Asia Pacific (Mumbai)
   if it's offered to you, otherwise Singapore.
2. Create a database `logicle` (or use the default one).
3. Copy the **direct** connection string, not the pooled (`-pooler`) one. Migrations hold a
   session-level advisory lock, and one machine with a small pool doesn't need PgBouncer. Keep
   `?sslmode=require`.
4. Optional: in Settings, set history retention as long as your plan allows. That's your
   point-in-time restore window.

### 2. Fly.io (app)

```sh
fly auth login
fly apps create logicle-app                  # a different name? change `app` in fly.toml and FLY_APP in the workflow
fly secrets set -a logicle-app DATABASE_URL='postgresql://…neon.tech/logicle?sslmode=require' --stage
fly tokens create deploy -a logicle-app      # → GitHub secret FLY_API_TOKEN
```

Non-secret settings live in `fly.toml` under `[env]`: `APP_URL`, `LAUNCH_DATE`,
`WIDGET_ALLOWED_ORIGINS`, `CLIENT_IP_HEADER=Fly-Client-IP` and `APP_ENV=prod`. Before the first
deploy:

- `APP_URL` is `https://logicle-app.fly.dev`, which works as is. Switch it to your own domain
  once that's set up (step 3).
- Set `LAUNCH_DATE` to the day the site goes public, so the first puzzle anyone sees is **#1**.
  Deploying earlier is fine: until that date, visitors see a countdown. A date already in the
  past means the first public puzzle is #2 or later.

Then in GitHub → **Settings → Secrets and variables → Actions**, add:

| Secret | Value |
|---|---|
| `FLY_API_TOKEN` | the deploy token from above |
| `PROD_DATABASE_URL` | the same Neon direct connection string |

Push to `main` (or run the workflow by hand) for the first deploy. The deploy uses `--ha=false`
on purpose: rate limits and small caches are in memory, so the app runs as exactly one machine.

A manual deploy from a laptop works too. Run the release step yourself first:

```sh
DATABASE_URL='postgresql://…' go run ./cmd/logicle release
fly deploy --ha=false
```

### 3. Custom domain via Cloudflare

1. Add the domain to Cloudflare (move its nameservers there).
2. Ask Fly for a certificate, and add the DNS records it prints (for an apex domain, the A/AAAA
   records, or a CNAME to `logicle-app.fly.dev`):
   ```sh
   fly certs add logicle.example.com
   fly certs show logicle.example.com           # wait for "Issued"
   ```
   Keep the records **DNS only** (grey cloud) until the certificate shows as issued, then
   switch them to **Proxied** (orange cloud).
3. **SSL/TLS → Overview:** set the mode to **Full (strict)**. Fly serves a valid certificate,
   and anything less risks redirect loops or unencrypted origin traffic.
4. **Caching → Cache Rules.** By default Cloudflare doesn't cache JSON, so add one rule:
   - *If* the URI path is in `/api/daily`, `/api/today` or `/og/daily.png`, or starts with
     `/assets/`
   - *Then* mark it eligible for cache, with Edge TTL set to **"Use cache-control header if
     present"** and Browser TTL set to **"Respect origin"**.

   The origin's `s-maxage` and `stale-while-revalidate` are already capped at 00:00 UTC, so
   Cloudflare never serves yesterday's daily. The query string is part of the cache key
   (`?track=`), and `/api/today` sends `Vary: Origin`. Don't cache anything else under `/api/`:
   it's per-user or `POST`.
5. Set `APP_URL` in `fly.toml` to `https://logicle.example.com`, add that domain to
   `WIDGET_ALLOWED_ORIGINS` if needed, and push.

Rate limiting keeps working behind the proxy. When a request arrives from a Cloudflare IP range
(as reported by `Fly-Client-IP`), the app keys on `CF-Connecting-IP`. A request that reaches
`logicle-app.fly.dev` directly can't forge that header.

The ranges are embedded from `internal/httpapi/cloudflare_ips.txt`. A scheduled workflow
(`.github/workflows/cloudflare-ips.yml`, Mondays, or run it by hand) compares that file with
https://www.cloudflare.com/ips-v4 and `/ips-v6`. If they differ, the job fails and an issue
opens listing the added and removed ranges. To update, paste the two lists into the file and
push. Run the same check locally with `.github/scripts/check-cloudflare-ips.sh`.

### Daily runway

`logicle runway` predicts the upcoming dailies by running the real scheduler against an
in-memory copy of the database, so its output is exactly what production will pick (unless
content or pins change). It prints the days until the first repeat, each weekday's first
repeat, and the upcoming schedule. It reads inside a `READ ONLY` transaction, and exits 3 when
the runway is below `-warn-days` (default 14). Before launch it counts from `LAUNCH_DATE`.

```sh
make runway                                            # local database
DATABASE_URL='postgresql://logicle_readonly:…' LAUNCH_DATE=2026-12-07 \
  go run ./cmd/logicle runway -warn-days 14 -format markdown
```

It runs in two places:

- **Every deploy:** a non-blocking step after the release adds the runway to the job summary.
  A low runway is a warning annotation, never a failed deploy.
- **Weekly** (`.github/workflows/runway.yml`, Mondays, or run it by hand): below 14 days the job
  fails and opens an issue (or comments on the open one) with the schedule and the weekdays to
  write for. It uses its own secret, `RUNWAY_DATABASE_URL`, for a **read-only** role.

Create that role once in the Neon SQL editor (replace `logicle` with the role that owns the
tables, the one in `PROD_DATABASE_URL`):

```sql
CREATE ROLE logicle_readonly WITH LOGIN PASSWORD '<generate a strong one>';
GRANT CONNECT ON DATABASE logicle TO logicle_readonly;
GRANT USAGE ON SCHEMA public TO logicle_readonly;
GRANT SELECT ON ALL TABLES IN SCHEMA public TO logicle_readonly;
-- tables created by future migrations too:
ALTER DEFAULT PRIVILEGES FOR ROLE logicle IN SCHEMA public GRANT SELECT ON TABLES TO logicle_readonly;
ALTER ROLE logicle_readonly SET default_transaction_read_only = on;
```

Then add its connection string (direct, `sslmode=require`) as the repo secret
`RUNWAY_DATABASE_URL`. Repeats are the fallback, so a low runway never breaks the game: the
warning is your cue to write more challenges for the weekdays listed.

### Rolling back

- **Code.** Go to Actions → **CI / Deploy** → **Run workflow** and enter the full SHA of an
  earlier `main` commit. That redeploys the image already built for it: no rebuild and no
  release step. From a terminal:
  ```sh
  fly releases -a logicle-app                                        # find a good version / image
  fly deploy -a logicle-app --image registry.fly.io/logicle-app:<sha> --ha=false
  ```
  Check `/healthz`: `version` shows the SHA that's live.
- **Database schema.** Migrations only go forward, so a rollback never undoes one. Write
  migrations so the previous release still works on the new schema: add columns and tables
  first, use them in a later release, and drop things one release after nothing reads them.
- **Data.** For a bad write, restore with Neon's point-in-time restore. Restore into a new
  branch, check it, then point `DATABASE_URL` at it (`fly secrets set …`) or restore the main
  branch in place.
- **Content.** Revert the commit and push. The seed updates changed challenges and retires
  deleted ones, but it never rewrites a day that has already been played.

### Render (alternative, not wired into CI)

`render.yaml` is a Blueprint for the same image: Docker runtime, Singapore region, `/healthz`
health check, and `preDeployCommand: /app/logicle release`. To switch hosts, create a Blueprint
from it, paste `DATABASE_URL` when asked, set `APP_URL`, and disable the `deploy` job in the
workflow so two hosts don't both deploy.

### Operational notes

- **One machine.** Rate limits and the small response caches are in memory. Scaling out would
  mean moving the limiter to Postgres or Redis first.
- **Graceful shutdown.** On SIGTERM the server stops accepting connections and drains in-flight
  requests for up to 15 s (`kill_timeout = 20s`). Each API request has a 10 s deadline.
- **Crawlers cache the share image** by URL, so an old card can stick around on a platform for a
  while. The image itself is never cached past the reset.
- **Clocks.** The reset is 00:00 UTC on the server's clock. The web app corrects for the device's
  clock skew using the response's `Date` and `Age` headers, which stay accurate through CDN hits
  and `304`s.

## Project layout

```
cmd/logicle/        single binary: serve | migrate | seed | release | validate
config/             app.json (name, tagline, default track; shared with web/), topics.yaml,
                    rotation.yaml (weekday → topics), schedule.yaml (date pins); YAML embedded
content/<topic>/    challenges as markdown + YAML frontmatter (content/README.md); embedded
migrations/         forward-only SQL, embedded
internal/
  settings/         environment variables: validation, fail-fast, DEV_NOW gate
  webui/            serves the embedded web app (dist/ built by Vite, `-tags embedweb`)
  content/          loading + validation of content and config
  store/            Postgres via pgx and plain SQL; migration runner; idempotent seed sync
  daily/            day numbering, reset time, rotation-based deterministic pick
  runway/           schedule simulation: days until the first repeat
  game/             spoiler-safe views, quiz checking, scoring (DesignGrader seam)
  stats/            distributions and percentiles
  ratelimit/        in-memory token buckets
  og/               PNG social card renderer + embedded fonts/emoji
  httpapi/          chi routes, middleware, handlers, /api/today widget, end-to-end tests
web/                React + Vite + TypeScript + Tailwind client (builds into internal/webui/dist)
  src/features/     daily, design, quiz, practice, profile
  src/lib/          API client, storage, share text, history/streaks, profile maths
deploy/             local Postgres init (test database)
.github/            workflows/deploy.yml (CI + deploy + rollback), cloudflare-ips.yml and
                    runway.yml (weekly checks), scripts/ (smoke test, range check)
fly.toml, render.yaml, Dockerfile, docker-compose.yml, Makefile
```

## Not in v1, with room left for it

- **Accounts (GitHub OAuth).** Results already carry an anonymous device id, so a `users` table
  plus a device→user link can claim history later. The routes would live under `/api/auth/github/*`.
- **AI grading.** Design scoring goes through the `game.DesignGrader` interface. Today it uses
  `SelfAssessed`; a model-backed grader can be dropped in without touching the handlers.
- **Per-topic tracks.** `weekday_rotation` and `daily_schedule` are keyed by `track` (only `mix`
  in v1), and `?track=` is already accepted by the daily, stats and image endpoints.
- Leaderboards and comments.

## Credits

The share image uses [Inter](https://rsms.me/inter/) and
[JetBrains Mono](https://www.jetbrains.com/lp/mono/) (SIL OFL 1.1) and
[Twemoji](https://github.com/jdecked/twemoji) graphics (CC-BY 4.0, © Twitter, Inc and other
contributors). The UI takes inspiration from GitHub's dark theme without copying its assets.
