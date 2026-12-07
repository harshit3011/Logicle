package httpapi

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"
)

var practiceOnlyTopics = []string{"backend-apis", "frontend"}

// TestPracticeSpoilerRule: practice (and direct access by id) only offers challenges that have
// already been a daily, plus practice-only topics. A rotation challenge that has never run is a
// potential future first-time daily and must stay hidden.
func TestPracticeSpoilerRule(t *testing.T) {
	e := setup(t, launch.Add(10*time.Hour), nil) // launch day, Sat 2026-12-05

	// Launch day: only practice-only topics, minus frontend-002 (pinned for 2026-12-08).
	seen := map[string]bool{}
	for range 80 {
		r := e.do("GET", "/api/practice", "")
		expect(t, r, 200, "practice at launch")
		id := r.body["challenge"].(map[string]any)["id"].(string)
		topic, _, _ := strings.Cut(id, "-")
		if c := e.challenge(id); !slices.Contains(practiceOnlyTopics, c.Topic) {
			t.Fatalf("practice offered %s (%s), a rotation challenge that has never been a daily", id, topic)
		}
		if id == "frontend-002" {
			t.Fatal("practice offered a challenge pinned as a future daily")
		}
		seen[id] = true
	}
	if len(seen) != 9 {
		t.Errorf("want all 9 eligible practice-only challenges over 80 picks, saw %d: %v", len(seen), seen)
	}

	// Never-run rotation challenges are hidden everywhere, not just from the random pick.
	for _, p := range []string{"/api/challenges/lld-001", "/api/challenges/lld-001/hint/1", "/api/challenges/dsa-002"} {
		expect(t, e.do("GET", p, ""), 404, p)
	}
	expect(t, e.do("POST", "/api/challenges/lld-001/reveal", ""), 404, "reveal of a future daily")

	// Today's daily is playable by id, but practice never offers it.
	r := e.do("GET", "/api/daily", "")
	expect(t, r, 200, "daily")
	today := r.body["challenge"].(map[string]any)["id"].(string)
	todayTopic := e.challenge(today).Topic
	expect(t, e.do("GET", "/api/challenges/"+today, ""), 200, "today's daily by id")
	expect(t, e.do("GET", "/api/practice?topic="+todayTopic, ""), 404, "today's daily is not practice")

	// The next day, yesterday's daily unlocks for practice and stays playable by id.
	e.clk.Set(launch.Add(34 * time.Hour))
	r = e.do("GET", "/api/practice?topic="+todayTopic, "")
	expect(t, r, 200, "yesterday's daily in practice")
	if got := r.body["challenge"].(map[string]any)["id"]; got != today {
		t.Fatalf("the only practiceable %s challenge should be yesterday's daily %s, got %v", todayTopic, today, got)
	}
	expect(t, e.do("GET", "/api/challenges/"+today, ""), 200, "yesterday's daily by id")
}

// A challenge marked practice_only in a rotation topic is in practice from day one, is never
// picked as a daily, and shows up in the availability counts.
func TestPracticeOnlyChallenge(t *testing.T) {
	e := setup(t, launch.Add(10*time.Hour), nil)
	for i := range e.bundle.Challenges {
		if e.bundle.Challenges[i].ID == "lld-001" {
			e.bundle.Challenges[i].PracticeOnly = true
		}
	}
	if _, err := e.st.Sync(context.Background(), e.bundle, launch); err != nil {
		t.Fatal(err)
	}

	r := e.do("GET", "/api/practice?topic=lld", "")
	expect(t, r, 200, "practice-only challenge in a rotation topic")
	if got := r.body["challenge"].(map[string]any)["id"]; got != "lld-001" {
		t.Fatalf("the only practiceable lld challenge at launch is lld-001, got %v", got)
	}
	expect(t, e.do("GET", "/api/challenges/lld-001", ""), 200, "practice-only by id")

	// Availability counts it under lld.
	r = e.do("GET", "/api/practice/availability", "")
	expect(t, r, 200, "availability")
	if cc := r.hdr.Get("Cache-Control"); !strings.Contains(cc, "public") {
		t.Errorf("availability Cache-Control = %q", cc)
	}
	total, lld := 0, 0
	for _, c := range r.body["combos"].([]any) {
		m := c.(map[string]any)
		n := int(m["count"].(float64))
		total += n
		if m["topic"] == "lld" {
			lld += n
		}
		if _, ok := m["id"]; ok {
			t.Fatal("availability must not list challenge ids")
		}
	}
	if lld != 1 || total != 10 { // 9 practice-only-topic challenges (frontend-002 is pinned) + lld-001
		t.Fatalf("availability: lld=%d total=%d", lld, total)
	}

	// Never a daily: walk eight weeks of Wednesdays (lld's weekday) and every other day too.
	for d := range 56 {
		e.clk.Set(launch.Add(time.Duration(d)*24*time.Hour + 10*time.Hour))
		r := e.do("GET", "/api/daily", "")
		expect(t, r, 200, "daily")
		if id := r.body["challenge"].(map[string]any)["id"]; id == "lld-001" {
			t.Fatalf("practice-only lld-001 became the daily on day %d", d+1)
		}
	}
}
