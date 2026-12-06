package httpapi

import (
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
