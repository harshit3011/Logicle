package content

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

const topicsYAML = `topics:
  - {slug: dsa, name: DSA, emoji: "🧮", color: "#bf3989"}
  - {slug: lld, name: LLD, emoji: "🧩", color: "#8250df"}
`

const rotationYAML = `tracks:
  mix: {mon: [dsa], tue: [lld], wed: [dsa], thu: [dsa, lld], fri: [lld], sat: [dsa], sun: [lld]}
`

const validDesign = `---
id: lld-001
slug: thing
title: Design a thing
topic: lld
format: design
level: mid
tags: [oop]
estimated_minutes: 20
hints: [one, two, three]
key_points: [a, b, c, d, e]
---

The prompt.

## Reference answer

The answer.
`

const validQuiz = `---
id: dsa-001
slug: quiz
title: Quiz
topic: dsa
format: quiz
level: junior
tags: []
estimated_minutes: 3
questions:
  - {prompt: p1, kind: mcq, options: [x, y], answer: x, explanation: e}
  - {prompt: p2, kind: short, answer: 443, accept: [port 443], explanation: e}
  - {prompt: p3, kind: mcq, options: [x, y], answer: y, explanation: e}
  - {prompt: p4, kind: mcq, options: [x, y], answer: y, explanation: e}
  - {prompt: p5, kind: mcq, options: [x, y], answer: y, explanation: e}
---
Intro.
`

func cfgFS(schedule string) fstest.MapFS {
	return fstest.MapFS{
		"topics.yaml":   {Data: []byte(topicsYAML)},
		"rotation.yaml": {Data: []byte(rotationYAML)},
		"schedule.yaml": {Data: []byte(schedule)},
	}
}

func contentFS(files map[string]string) fstest.MapFS {
	m := fstest.MapFS{}
	for k, v := range files {
		m[k] = &fstest.MapFile{Data: []byte(v)}
	}
	return m
}

func TestLoadBundleValid(t *testing.T) {
	b, err := LoadBundle(cfgFS("overrides:\n  - {date: 2026-12-05, challenge: dsa-001}\n"), contentFS(map[string]string{
		"lld/001.md":      validDesign,
		"dsa/001.md":      strings.ReplaceAll(validQuiz, "\n", "\r\n"), // CRLF must work
		"_templates/x.md": "garbage is ignored",
		"dsa/_draft.md":   "also ignored",
		"dsa/notes.txt":   "not markdown",
	}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(b.Challenges) != 2 || b.Challenges[0].ID != "dsa-001" {
		t.Fatalf("challenges = %+v", b.Challenges)
	}
	d := b.Challenges[1]
	if d.PromptMD != "The prompt." || d.ReferenceMD != "The answer." {
		t.Errorf("design split wrong: prompt=%q ref=%q", d.PromptMD, d.ReferenceMD)
	}
	q := b.Challenges[0]
	if q.Questions[1].Answer != "443" {
		t.Errorf("numeric YAML answer should decode as string, got %q", q.Questions[1].Answer)
	}
	if len(b.Rotation) != 8 {
		t.Errorf("rotation rows = %d, want 8 (thu has two topics)", len(b.Rotation))
	}
	if len(b.Schedule) != 1 || b.Schedule[0].Track != DefaultTrack {
		t.Errorf("schedule = %+v", b.Schedule)
	}
}

func TestChallengeValidationErrors(t *testing.T) {
	cases := []struct {
		name      string
		path      string
		src       string
		wantField string // "file: field" substring expected in the error
	}{
		{"no frontmatter", "lld/a.md", "# hi", "content/lld/a.md: file must start"},
		{"unclosed frontmatter", "lld/a.md", "---\nid: x\n", "content/lld/a.md: frontmatter is not closed"},
		{"unknown field", "lld/a.md", strings.Replace(validDesign, "key_points:", "keypoints:", 1), "frontmatter: invalid YAML"},
		{"bad id", "lld/a.md", strings.Replace(validDesign, "id: lld-001", "id: LLD 1", 1), "content/lld/a.md: id:"},
		{"missing title", "lld/a.md", strings.Replace(validDesign, "title: Design a thing", "title: ''", 1), "title: required"},
		{"unknown topic", "lld/a.md", strings.Replace(validDesign, "topic: lld", "topic: cooking", 1), "topic: unknown topic"},
		{"topic/dir mismatch", "dsa/a.md", validDesign, `topic: "lld" does not match its directory`},
		{"bad format", "lld/a.md", strings.Replace(validDesign, "format: design", "format: essay", 1), "format: must be one of"},
		{"bad level", "lld/a.md", strings.Replace(validDesign, "level: mid", "level: staff", 1), "level: must be one of"},
		{"bad tag", "lld/a.md", strings.Replace(validDesign, "tags: [oop]", "tags: [OOP Stuff]", 1), "tags[0]:"},
		{"bad minutes", "lld/a.md", strings.Replace(validDesign, "estimated_minutes: 20", "estimated_minutes: 0", 1), "estimated_minutes:"},
		{"two hints", "lld/a.md", strings.Replace(validDesign, "[one, two, three]", "[one, two]", 1), "hints: design challenges need exactly 3"},
		{"empty hint", "lld/a.md", strings.Replace(validDesign, "[one, two, three]", "[one, '', three]", 1), "hints[1]: must not be empty"},
		{"four key points", "lld/a.md", strings.Replace(validDesign, "[a, b, c, d, e]", "[a, b, c, d]", 1), "key_points: need 5-6"},
		{"long key point", "lld/a.md", strings.Replace(validDesign, "[a, b, c, d, e]", "[a, b, c, d, "+strings.Repeat("x", 161)+"]", 1), "key_points[4]: keep key points short"},
		{"no reference", "lld/a.md", strings.Replace(validDesign, "## Reference answer", "## Notes", 1), `body: missing a "## Reference answer"`},
		{"two references", "lld/a.md", validDesign + "\n## Reference answer\nagain\n", `body: has 2 "## Reference answer"`},
		{"empty reference", "lld/a.md", strings.Replace(validDesign, "The answer.", "", 1), "body: reference answer section must not be empty"},
		{"design with questions", "lld/a.md", strings.Replace(validDesign, "hints:", "questions: [{prompt: p}]\nhints:", 1), "questions: not allowed for format design"},
		{"four questions", "dsa/a.md", strings.Replace(validQuiz, "  - {prompt: p5, kind: mcq, options: [x, y], answer: y, explanation: e}\n", "", 1), "questions: quizzes need exactly 5"},
		{"mcq answer not in options", "dsa/a.md", strings.Replace(validQuiz, "options: [x, y], answer: x", "options: [x, y], answer: z", 1), "questions[0].answer: must exactly match"},
		{"mcq one option", "dsa/a.md", strings.Replace(validQuiz, "options: [x, y], answer: x", "options: [x], answer: x", 1), "questions[0].options: mcq needs 2-6"},
		{"mcq duplicate option", "dsa/a.md", strings.Replace(validQuiz, "options: [x, y], answer: x", "options: [x, x], answer: x", 1), "questions[0].options[1]: duplicate option"},
		{"short with options", "dsa/a.md", strings.Replace(validQuiz, "kind: short, answer: 443", "kind: short, options: [a, b], answer: 443", 1), "questions[1].options: not allowed for kind short"},
		{"bad kind", "dsa/a.md", strings.Replace(validQuiz, "{prompt: p3, kind: mcq", "{prompt: p3, kind: essay", 1), "questions[2].kind:"},
		{"missing explanation", "dsa/a.md", strings.Replace(validQuiz, "answer: y, explanation: e}", "answer: y, explanation: ''}", 1), "questions[2].explanation: required"},
		{"quiz with hints", "dsa/a.md", strings.Replace(validQuiz, "questions:", "hints: [a, b, c]\nquestions:", 1), "hints: not allowed for format quiz"},
		{"quiz with reference", "dsa/a.md", validQuiz + "\n## Reference answer\nnope\n", `body: "## Reference answer" is only for design`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := LoadBundle(cfgFS("overrides: []\n"), contentFS(map[string]string{tc.path: tc.src}))
			if err == nil {
				t.Fatal("expected a validation error")
			}
			var errs Errors
			if !errors.As(err, &errs) {
				t.Fatalf("want content.Errors, got %T", err)
			}
			if !strings.Contains(err.Error(), tc.wantField) {
				t.Fatalf("error does not mention %q:\n%v", tc.wantField, err)
			}
		})
	}
}

func TestDuplicateIDAndSlugAcrossFiles(t *testing.T) {
	dupe := strings.Replace(validDesign, "slug: thing", "slug: other", 1)
	_, err := LoadBundle(cfgFS("overrides: []\n"), contentFS(map[string]string{"lld/a.md": validDesign, "lld/b.md": dupe}))
	if err == nil || !strings.Contains(err.Error(), `id: duplicate id "lld-001"`) {
		t.Fatalf("want duplicate id error, got %v", err)
	}
	dupeSlug := strings.Replace(validDesign, "id: lld-001", "id: lld-002", 1)
	_, err = LoadBundle(cfgFS("overrides: []\n"), contentFS(map[string]string{"lld/a.md": validDesign, "lld/b.md": dupeSlug}))
	if err == nil || !strings.Contains(err.Error(), `slug: duplicate slug "thing"`) {
		t.Fatalf("want duplicate slug error, got %v", err)
	}
}

func TestCollectsAllErrorsAtOnce(t *testing.T) {
	bad := strings.NewReplacer("level: mid", "level: x", "format: design", "format: design", "estimated_minutes: 20", "estimated_minutes: 999").Replace(validDesign)
	_, err := LoadBundle(cfgFS("overrides: []\n"), contentFS(map[string]string{"lld/a.md": bad, "cooking/b.md": validDesign}))
	var errs Errors
	if !errors.As(err, &errs) || len(errs) != 3 {
		t.Fatalf("want 3 errors (level, minutes, unknown dir), got %v", err)
	}
}

func TestConfigValidation(t *testing.T) {
	cases := []struct {
		name, file, data, want string
	}{
		{"bad color", "topics.yaml", `topics: [{slug: dsa, name: DSA, emoji: x, color: red}]`, "topics[0].color"},
		{"duplicate topic", "topics.yaml", `topics: [{slug: dsa, name: a, emoji: x, color: "#000000"}, {slug: dsa, name: b, emoji: y, color: "#000000"}]`, "topics[1].slug: duplicate"},
		{"missing weekday", "rotation.yaml", `tracks: {mix: {mon: [dsa], tue: [dsa], wed: [dsa], thu: [dsa], fri: [dsa], sat: [dsa]}}`, "tracks.mix.sun: missing weekday"},
		{"unknown weekday", "rotation.yaml", `tracks: {mix: {mon: [dsa], tue: [dsa], wed: [dsa], thu: [dsa], fri: [dsa], sat: [dsa], sun: [dsa], funday: [dsa]}}`, "tracks.mix.funday: unknown weekday"},
		{"rotation unknown topic", "rotation.yaml", `tracks: {mix: {mon: [nope], tue: [dsa], wed: [dsa], thu: [dsa], fri: [dsa], sat: [dsa], sun: [dsa]}}`, `tracks.mix.mon: unknown topic "nope"`},
		{"no mix track", "rotation.yaml", `tracks: {other: {mon: [dsa], tue: [dsa], wed: [dsa], thu: [dsa], fri: [dsa], sat: [dsa], sun: [dsa]}}`, `the "mix" track is required`},
		{"schedule bad date", "schedule.yaml", `overrides: [{date: 05-12-2026, challenge: lld-001}]`, "overrides[0].date: want YYYY-MM-DD"},
		{"schedule unknown challenge", "schedule.yaml", `overrides: [{date: 2026-12-05, challenge: nope}]`, `overrides[0].challenge: unknown challenge id "nope"`},
		{"schedule duplicate", "schedule.yaml", `overrides: [{date: 2026-12-05, challenge: lld-001}, {date: 2026-12-05, track: mix, challenge: lld-001}]`, "overrides[1].date: duplicate override"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := cfgFS("overrides: []\n")
			cfg[tc.file] = &fstest.MapFile{Data: []byte(tc.data)}
			_, err := LoadBundle(cfg, contentFS(map[string]string{"lld/a.md": validDesign}))
			if err == nil || !strings.Contains(err.Error(), "config/"+tc.file) || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("want error in config/%s mentioning %q, got %v", tc.file, tc.want, err)
			}
		})
	}
}

// TestRepoContent guards the real seed content: every file must validate, and every topic
// needs at least two challenges.
func TestRepoContent(t *testing.T) {
	b, err := LoadBundle(os.DirFS("../../config"), os.DirFS("../../content"))
	if err != nil {
		t.Fatal(err)
	}
	perTopic := map[string]int{}
	for _, c := range b.Challenges {
		perTopic[c.Topic]++
	}
	for _, tp := range b.Topics {
		if perTopic[tp.Slug] < 2 {
			t.Errorf("topic %s has %d challenges, want >= 2", tp.Slug, perTopic[tp.Slug])
		}
	}
}

func designFor(topic string, n int) string {
	return strings.NewReplacer("id: lld-001", fmt.Sprintf("id: %s-%03d", topic, n), "slug: thing", fmt.Sprintf("slug: %s-%d", topic, n),
		"topic: lld", "topic: "+topic).Replace(validDesign)
}

func TestWarnings(t *testing.T) {
	files := map[string]string{}
	for i := 1; i <= 5; i++ {
		files[fmt.Sprintf("dsa/%d.md", i)] = designFor("dsa", i)
	}
	files["lld/1.md"] = designFor("lld", 1)
	files["lld/2.md"] = designFor("lld", 2)
	files["web/1.md"] = designFor("web", 1)

	cfg := cfgFS("overrides:\n  - {date: 2026-12-05, challenge: dsa-001}\n  - {date: 2026-12-30, challenge: dsa-001}\n  - {date: 2027-03-01, challenge: dsa-001}\n")
	cfg["topics.yaml"] = &fstest.MapFile{Data: []byte(topicsYAML + `  - {slug: web, name: Web, emoji: "🖥️", color: "#0969da"}
`)}
	b, err := LoadBundle(cfg, contentFS(files))
	if err != nil {
		t.Fatal(err)
	}
	all := strings.Join(b.Warnings, "\n")
	for _, want := range []string{
		`topic "web" has 1 challenge(s) but no weekday`,
		"tracks.mix.tue draws from [lld] with only 2 challenge(s): its daily repeats every 2 week(s)",
		"tracks.mix.thu", // dsa + lld = 7: fine, must NOT appear
		"dsa-001 is pinned on 2026-12-05 and 2026-12-30 (track mix), 25 days apart",
	} {
		if want == "tracks.mix.thu" {
			if strings.Contains(all, want) {
				t.Errorf("thu draws from 7 challenges and must not warn:\n%s", all)
			}
			continue
		}
		if !strings.Contains(all, want) {
			t.Errorf("missing warning %q in:\n%s", want, all)
		}
	}
	if strings.Contains(all, "2027-03-01") {
		t.Errorf("a pin 61 days after the previous one must not warn:\n%s", all)
	}

	// Listing the topic as practice-only silences the idle-topic warning.
	cfg["rotation.yaml"] = &fstest.MapFile{Data: []byte(rotationYAML + "practice_only: [web]\n")}
	b, err = LoadBundle(cfg, contentFS(files))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.Join(b.Warnings, "\n"), `"web"`) || len(b.PracticeOnly) != 1 {
		t.Errorf("practice_only topic should not warn: %v", b.Warnings)
	}
}

func TestPracticeOnlyValidation(t *testing.T) {
	for name, tc := range map[string]struct{ yaml, want string }{
		"unknown":     {"practice_only: [nope]\n", `practice_only[0]: unknown topic "nope"`},
		"in rotation": {"practice_only: [dsa]\n", `topic "dsa" is also on a weekday`},
	} {
		t.Run(name, func(t *testing.T) {
			cfg := cfgFS("overrides: []\n")
			cfg["rotation.yaml"] = &fstest.MapFile{Data: []byte(rotationYAML + tc.yaml)}
			_, err := LoadBundle(cfg, contentFS(map[string]string{"lld/a.md": validDesign}))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("want %q, got %v", tc.want, err)
			}
		})
	}
}

// The real repo config must be warning-free: every topic is on a weekday or practice-only,
// every weekday has at least MinWeekdayPool challenges, and no pin repeats too soon.
func TestRepoContentHasNoWarnings(t *testing.T) {
	b, err := LoadBundle(os.DirFS("../../config"), os.DirFS("../../content"))
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range b.Warnings {
		t.Error(w)
	}
}

func TestPracticeOnlyChallenges(t *testing.T) {
	po := strings.Replace(validDesign, "estimated_minutes:", "practice_only: true\nestimated_minutes:", 1)
	none := cfgFS("overrides: []\n")
	b, err := LoadBundle(none, contentFS(map[string]string{"lld/a.md": po}))
	if err != nil {
		t.Fatal(err)
	}
	if !b.Challenges[0].PracticeOnly {
		t.Fatal("practice_only: true not parsed")
	}
	// It doesn't count toward lld's weekday pools: those weekdays have no daily challenges.
	if !slices.ContainsFunc(b.Warnings, func(w string) bool {
		return strings.Contains(w, "tracks.mix.tue draws from [lld], which has no challenges")
	}) {
		t.Errorf("practice-only challenges must not count toward weekday pools: %v", b.Warnings)
	}
	// Still validated like any other challenge.
	bad := strings.Replace(po, "title: Design a thing", "title: ''", 1)
	if _, err := LoadBundle(none, contentFS(map[string]string{"lld/a.md": bad})); err == nil || !strings.Contains(err.Error(), "title: required") {
		t.Fatalf("practice-only challenges must be validated: %v", err)
	}
	// And can't be pinned.
	_, err = LoadBundle(cfgFS("overrides: [{date: 2026-12-25, challenge: lld-001}]\n"), contentFS(map[string]string{"lld/a.md": po}))
	if err == nil || !strings.Contains(err.Error(), `"lld-001" is practice_only`) {
		t.Fatalf("pinning a practice-only challenge must fail: %v", err)
	}
}
