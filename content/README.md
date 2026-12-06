# Content

Challenges live in `content/<topic>/*.md`: YAML frontmatter followed by a markdown body.
`<topic>` must be a slug from `config/topics.yaml`. Anything starting with `_` or `.` is ignored
(see `_templates/` for copy-paste starters).

```sh
make validate   # check every file, no database needed
make seed       # validate, then upsert into Postgres (idempotent, keyed by id)
```

Validation fails loudly with `file: field: problem` for every error at once.

## Common frontmatter

| field               | rules                                                         |
|---------------------|---------------------------------------------------------------|
| `id`                | required, unique, stable forever (results reference it)       |
| `slug`              | required, unique                                              |
| `title`             | required                                                      |
| `topic`             | must exist in `config/topics.yaml` **and** match the folder    |
| `format`            | `design` or `quiz`                                            |
| `level`             | `junior`, `mid` or `senior`                                   |
| `tags`              | list of lowercase-dash words                                  |
| `estimated_minutes` | 1–120                                                         |

Unknown keys are rejected (so a typo like `keypoints:` can't silently drop data).

## design

- `hints`: exactly 3, revealed one at a time — order them from gentle to specific.
- `key_points`: 5–6 short, checkable statements (≤ 160 chars). Players tick the ones they covered.
- Body: the prompt (requirements/constraints), then exactly one `## Reference answer` heading;
  everything after it is the spoiler, served only by the reveal endpoint.

## quiz

- `questions`: exactly 5, each `{ prompt, kind, options, answer, explanation }`.
- `kind: mcq` — 2–6 unique `options`; `answer` must equal one option exactly.
- `kind: short` — no options; `answer` is compared case-insensitively ignoring whitespace.
  Optional `accept: [...]` lists alternative spellings.
- Body is an optional intro. No reference-answer section.

Deleting a file retires the challenge (`active = false`) rather than deleting it, so history stays intact.

## Dailies and practice

A challenge in a topic that's on a weekday (`config/rotation.yaml`) becomes a daily once, then
practice offers it from the next day. Until it has run it's hidden everywhere, because it could
still be a future daily. Topics listed under `practice_only` never become dailies; their
challenges are in practice from day one. `make validate` warns if a weekday draws from fewer
than 5 challenges, and `make runway` shows when dailies will start to repeat.
