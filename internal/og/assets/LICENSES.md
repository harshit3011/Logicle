# Third-party assets

Embedded into the binary to draw `/og/daily.png`.

| Files | Source | License |
|---|---|---|
| `Inter-Regular.ttf`, `Inter-Bold.ttf` | [Inter](https://rsms.me/inter/) by Rasmus Andersson (latin subset, via Fontsource) | SIL Open Font License 1.1 |
| `JetBrainsMono-Medium.ttf` | [JetBrains Mono](https://www.jetbrains.com/lp/mono/) by JetBrains (latin subset, via Fontsource) | SIL Open Font License 1.1 |
| `emoji/*.png` | [Twemoji](https://github.com/jdecked/twemoji) 15.1.0, 72×72 | CC-BY 4.0 — graphics © Twitter, Inc and other contributors |

Adding a topic with a new emoji? Download its PNG from
`https://cdn.jsdelivr.net/gh/jdecked/twemoji@15.1.0/assets/72x72/<codepoints>.png`
(lowercase hex code points joined by `-`, dropping `fe0f` unless the emoji contains `200d`).
`go test ./internal/og` fails until every topic in `config/topics.yaml` has its icon.
