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
| `/practice?topic=&format=&level=` | Unlimited practice. Filters live in the URL, so `/practice?topic=databases&format=quiz` is shareable. |
| `/profile` | Streaks, a year heatmap of daily scores, per-topic stats and recent plays. |

There are no accounts in v1. A random device id, your history and any in-progress game live in
`localStorage`, and the timer survives a refresh.

## Architecture

```mermaid
flowchart LR
  subgraph Browser
    SPA["React SPA<br/>(Vite · TS · Tailwind)"]
    LS[("localStorage<br/>device id · history<br/>game state · theme")]
    SPA <--> LS
  end

  subgraph Static["Cloudflare Pages / Vercel"]
    Assets["index.html + hashed assets"]
  end

  subgraph API["Go API (Fly.io / Render)"]
    Router["chi router<br/>rate limits · CORS · caches"]
    Daily["daily resolver<br/>rotation → deterministic pick"]
    Game["game: spoiler-safe views<br/>server-side scoring"]
    Stats["stats: distributions<br/>percentile"]
    OG["og: 1200×630 PNG<br/>(Inter · Twemoji)"]
    Router --> Daily & Game & Stats & OG
  end

  DB[("Postgres (Neon)<br/>topics · challenges<br/>weekday_rotation · daily_schedule<br/>results")]

  subgraph Repo["This repo"]
    Content["content/&lt;topic&gt;/*.md<br/>config/*.yaml"]
  end

  SPA -- "GET /" --> Assets
  SPA -- "/api/*" --> Router
  Crawler["X / Slack / iMessage<br/>link crawlers"] -- "GET /og/daily.png" --> OG
  Daily & Game & Stats --> DB
  Content -- "logicle seed / AUTO_SEED<br/>(validate + idempotent sync)" --> DB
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

**How the daily is chosen.** Day *N* is counted from `launchDate` in `config/app.json`. For each
UTC date, the API checks `daily_schedule` first (manual pins from `config/schedule.yaml`, plus
earlier automatic picks). If there's no entry, it takes that weekday's topics from
`config/rotation.yaml` and picks deterministically from a hash of the date. Challenges never used
before come first, then the least recently used one. The pick is written back as `auto`, so it
never changes after the fact. Challenges pinned to a future date are embargoed: they 404
everywhere and are left out of practice.

## Quick start

Requirements: Go 1.27+, Node 20+, Docker, GNU make (Windows: `scoop install make`).

```sh
make dev        # Postgres (host port 5433) + API on :8080; the API auto-migrates
make seed       # in another terminal: validate content + upsert into Postgres
make web        # frontend on http://localhost:5173 (proxies /api and /og to :8080)
```

Before launch day, `/api/daily` returns `not_launched` and the site shows a countdown. To play any
day locally, fake the server clock:

```sh
LOGICLE_NOW=2026-12-07T09:00:00Z docker compose up -d api   # a Monday → system design
```

| Make target | Does |
|---|---|
| `make validate` | Check all content and config; no database needed |
| `make test` | Go unit tests (DB tests skip without `TEST_DATABASE_URL`) |
| `make test-db` | Every Go test, including API and store integration tests against `logicle_test` |
| `make test-web` | Vitest + type-check |
| `make migrate` / `make seed` | Apply migrations / sync content into `DATABASE_URL` |
| `make build` / `make web-build` | Build the binary / static frontend |
| `make db` / `make down` | Start only Postgres / stop everything |

CI (`.github/workflows/ci.yml`) runs gofmt, vet, content validation, the full Go suite against a
Postgres service, the web tests and build, and a Docker build.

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
3. `make validate` reports every problem at once, as `file: field: problem`.
4. `make seed` locally. In production, deploying runs the same sync on boot (`AUTO_SEED=true`).

Deleting a file retires the challenge (`active = false`) rather than deleting its row, so
history and stats stay intact.

## Rotation and schedule

**Weekday rotation** (`config/rotation.yaml`). List one or more topics for each weekday. When a
day lists several topics, the pick comes from all of them together.

```yaml
tracks:
  mix:
    mon: [system-design]
    thu: [networking, os-concurrency]
    # … all seven days are required
```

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
`content/<slug>/` and add it to the rotation. The share image needs that emoji's Twemoji PNG in
`internal/og/assets/emoji/`. See `internal/og/assets/LICENSES.md` for the download URL, and
`go test ./internal/og` fails until the PNG is there.

**Renaming the app.** Change `name` (and `siteUrl`) in `config/app.json`. The Go binary embeds it,
the web client imports it, and the HTML meta tags are filled from it at build time.

## API

Every error has the same shape: `{"error": {"code", "message", "fields"?, "details"?}}`.
Validation errors are 422 with per-field messages.

| Endpoint | Notes |
|---|---|
| `GET /api/topics` | Cached 5 min |
| `GET /api/daily[?track=mix]` | Today's challenge with no spoilers, a `tomorrow` teaser and `server_time` for clock skew. CDN-cached until the reset at most. |
| `GET /api/daily/stats[?date=&score=&time=]` | Plays, average score, median time, score and hint distributions, and your percentile. Cached 30 s. |
| `GET /api/practice[?topic=&format=&level=&exclude=a,b]` | A random challenge, never today's or a future daily |
| `GET /api/challenges/:id` | Spoiler-free view |
| `GET /api/challenges/:id/hint/:n` | Design hint *n* (1–3) |
| `POST /api/challenges/:id/reveal` | Design reference answer and key points |
| `POST /api/challenges/:id/quiz/:q/answer` | `{"answer": "…"}` returns `correct`, `answer` and `explanation` |
| `POST /api/results` | Scored on the server. One daily result per device; rate limited per device and per IP. |
| `GET /og/daily.png` | 1200×630 social card for today (or a launch teaser). Cached until the reset, 1 h at most. |
| `GET /healthz` | Checks the database connection |

Spoiler safety:
- Initial payloads never contain hints, key points, answers or explanations.
- MCQ options are shuffled deterministically on the server.
- Quiz results are re-graded on the server.
- A daily started before 00:00 UTC can still be submitted for its own day for 2 hours.

## Configuration

| Env var | Default | Purpose |
|---|---|---|
| `DATABASE_URL` | local compose DB | Postgres connection string |
| `PORT` | `8080` | HTTP port |
| `AUTO_MIGRATE` | `false` | Apply migrations on boot (behind an advisory lock) |
| `AUTO_SEED` | `false` | Sync `content/` and `config/` on boot (idempotent) |
| `CORS_ORIGINS` | `http://localhost:5173` | Comma-separated allowed origins, or `*` |
| `CLIENT_IP_HEADER` | unset (socket address) | Trusted proxy header for rate limiting: `Fly-Client-IP`, `X-Forwarded-For` (rightmost entry) or `CF-Connecting-IP` |
| `LOG_FORMAT` | `text` | `json` in production |
| `LOGICLE_NOW` | unset | **Dev only.** Pretend it's another date or time |
| `VITE_API_URL` (web build) | unset | API origin when it runs on a separate host. Also used for the `og:image` URL. |

## Deploy

Postgres runs on **Neon**, the API on **Fly.io** or **Render**, and the static frontend on
**Cloudflare Pages** or **Vercel**. The frontend talks to the API cross-origin, so each user's
real IP reaches the rate limiter.

1. **Domain and brand.** Set `siteUrl` in `config/app.json` (for example `https://logicle.dev`)
   and pick an API host (for example `https://api.logicle.dev`).
2. **Database (Neon).** Create a project and copy the **direct** connection string, not the
   pooled one: migrations take a session-level advisory lock, and pgx uses prepared statements.
   Keep `?sslmode=require` on the end.
3. **API on Fly.io** (`fly.toml`):
   ```sh
   fly launch --no-deploy --copy-config      # rename `app` first
   fly secrets set DATABASE_URL='postgres://…/logicle?sslmode=require'
   # set CORS_ORIGINS in fly.toml to your siteUrl
   fly deploy
   fly certs add api.logicle.dev            # optional custom domain
   ```
   `AUTO_MIGRATE` and `AUTO_SEED` are on, so each deploy migrates and syncs the content baked
   into the image. `CLIENT_IP_HEADER=Fly-Client-IP` is already set.

   **Or on Render:** create a Blueprint from `render.yaml`, paste `DATABASE_URL` when asked and
   set `CORS_ORIGINS`.
4. **Frontend.** The project root is `web/` and the build command is `npm run build`, which
   outputs `dist/`. Set `VITE_API_URL=https://api.logicle.dev` as a build variable.
   - **Cloudflare Pages:** headers come from `web/public/_headers`. With no `404.html`, Pages
     serves the app for every route.
   - **Vercel:** `web/vercel.json` sets the SPA rewrite and cache headers.
5. **Check it.**
   - `curl https://api.logicle.dev/healthz`
   - Open the site and play today's challenge.
   - Paste the URL into a card validator to see `/og/daily.png`.

Operational notes:
- **Run one API instance.** Rate limits and the small response caches are in memory, so this
  setup assumes one instance (`min_machines_running = 1`). That is plenty for a daily game;
  scaling out would mean moving the limiter to Postgres or Redis first.
- **Crawlers cache the share image.** They key on the image URL, so an old card can stick around
  on a platform for a while. The image itself is never cached past the daily reset.
- **Clocks.** The reset is 00:00 UTC on the server's clock. Clients correct for their own clock
  skew using `server_time`.

## Project layout

```
cmd/logicle/        single binary: serve | migrate | seed | validate
config/             app.json (name, siteUrl, launch date; shared with web/), topics.yaml,
                    rotation.yaml (weekday → topics), schedule.yaml (date pins)
content/<topic>/    challenges as markdown + YAML frontmatter (content/README.md)
migrations/         forward-only SQL, embedded
internal/
  content/          loading + validation of content and config
  store/            Postgres via pgx and plain SQL; migration runner; idempotent seed sync
  daily/            day numbering, reset time, rotation-based deterministic pick
  game/             spoiler-safe views, quiz checking, scoring (DesignGrader seam)
  stats/            distributions and percentiles
  ratelimit/        in-memory token buckets
  og/               PNG social card renderer + embedded fonts/emoji
  httpapi/          chi routes, middleware, handlers, end-to-end tests
web/                React + Vite + TypeScript + Tailwind client
  src/features/     daily, design, quiz, practice, profile
  src/lib/          API client, storage, share text, history/streaks, profile maths
deploy/             local Postgres init (test database)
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
