package daily

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"
)

func d(s string) time.Time {
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestDateOfUsesUTC(t *testing.T) {
	ist := time.FixedZone("IST", 5*3600+1800)
	pst := time.FixedZone("PST", -8*3600)
	cases := []struct {
		in   time.Time
		want string
	}{
		{time.Date(2026, 12, 6, 2, 0, 0, 0, ist), "2026-12-05"},  // 20:30 UTC on the 5th
		{time.Date(2026, 12, 5, 17, 0, 0, 0, pst), "2026-12-06"}, // 01:00 UTC on the 6th
		{time.Date(2026, 12, 5, 23, 59, 59, 0, time.UTC), "2026-12-05"},
		{time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC), "2026-12-06"},
	}
	for _, c := range cases {
		if got := DateOf(c.in).Format(time.DateOnly); got != c.want {
			t.Errorf("DateOf(%v) = %s, want %s", c.in, got, c.want)
		}
	}
}

func TestNumber(t *testing.T) {
	launch := d("2026-12-05")
	cases := map[string]int{"2026-12-05": 1, "2026-12-06": 2, "2027-01-01": 28, "2027-12-05": 366, "2026-12-04": 0}
	for date, want := range cases {
		if got := Number(launch, d(date)); got != want {
			t.Errorf("Number(%s) = %d, want %d", date, got, want)
		}
	}
	// Late on launch day in a far-west zone is still #1 only if it's still the 5th in UTC.
	if got := Number(launch, time.Date(2026, 12, 5, 23, 0, 0, 0, time.UTC)); got != 1 {
		t.Errorf("got %d", got)
	}
}

func TestNextReset(t *testing.T) {
	got := NextReset(time.Date(2026, 12, 5, 23, 59, 0, 0, time.UTC))
	if !got.Equal(time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("NextReset = %v", got)
	}
	got = NextReset(time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC))
	if !got.Equal(time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("NextReset at exactly midnight = %v", got)
	}
}

func TestPickIsDeterministicAndOrderIndependent(t *testing.T) {
	a := Pick(d("2026-12-07"), []string{"c", "a", "b"}, nil)
	b := Pick(d("2026-12-07"), []string{"b", "c", "a"}, nil)
	if a != b || a == "" {
		t.Fatalf("pick not deterministic: %q vs %q", a, b)
	}
	// Different dates should spread across candidates.
	seen := map[string]bool{}
	for i := range 30 {
		seen[Pick(d("2026-12-01").AddDate(0, 0, i), []string{"a", "b", "c"}, nil)] = true
	}
	if len(seen) < 2 {
		t.Errorf("30 dates always picked the same challenge: %v", seen)
	}
	if Pick(d("2026-12-07"), nil, nil) != "" {
		t.Error("empty candidates should give empty pick")
	}
}

func TestPickPrefersUnusedThenLeastRecentlyUsed(t *testing.T) {
	used := map[string]time.Time{"a": d("2026-12-01"), "b": d("2026-12-02")}
	for i := range 20 {
		if got := Pick(d("2026-12-10").AddDate(0, 0, i), []string{"a", "b", "c"}, used); got != "c" {
			t.Fatalf("should pick the only unused challenge, got %q", got)
		}
	}
	used["c"] = d("2026-12-03")
	if got := Pick(d("2026-12-10"), []string{"a", "b", "c"}, used); got != "a" {
		t.Fatalf("all used: should pick least recently used 'a', got %q", got)
	}
}

// fakeRepo is an in-memory daily.Repo.
type fakeRepo struct {
	schedule   map[string]string // "date/track" -> id
	rotation   map[time.Weekday][]string
	challenges map[string]string // id -> topic (active only)
	inserts    int
}

func key(date time.Time, track string) string { return date.Format(time.DateOnly) + "/" + track }

func (f *fakeRepo) ScheduledChallenge(_ context.Context, date time.Time, track string) (string, bool, error) {
	id, ok := f.schedule[key(date, track)]
	return id, ok, nil
}
func (f *fakeRepo) RotationTopics(_ context.Context, _ string, wd time.Weekday) ([]string, error) {
	return f.rotation[wd], nil
}
func (f *fakeRepo) ActiveChallengeIDs(_ context.Context, topics []string) ([]string, error) {
	var out []string
	for id, topic := range f.challenges {
		if len(topics) == 0 || slices.Contains(topics, topic) {
			out = append(out, id)
		}
	}
	return out, nil
}
func (f *fakeRepo) LastScheduled(_ context.Context, track string, ids []string, exclude time.Time) (map[string]time.Time, error) {
	out := map[string]time.Time{}
	for k, id := range f.schedule {
		date := d(k[:10])
		if k[11:] != track || date.Equal(exclude) || !slices.Contains(ids, id) {
			continue
		}
		if date.After(out[id]) {
			out[id] = date
		}
	}
	return out, nil
}
func (f *fakeRepo) InsertAutoSchedule(_ context.Context, date time.Time, track, id string) (string, error) {
	k := key(date, track)
	if existing, ok := f.schedule[k]; ok {
		return existing, nil
	}
	f.inserts++
	f.schedule[k] = id
	return id, nil
}

func newFake() *fakeRepo {
	return &fakeRepo{
		schedule: map[string]string{},
		rotation: map[time.Weekday][]string{
			time.Monday:   {"system-design"},
			time.Thursday: {"networking", "os"},
			time.Sunday:   {"empty-topic"},
		},
		challenges: map[string]string{
			"sd-1": "system-design", "sd-2": "system-design",
			"net-1": "networking", "os-1": "os",
			"db-1": "databases",
		},
	}
}

func TestResolveUsesRotationAndPersists(t *testing.T) {
	repo := newFake()
	r := Resolver{Repo: repo}
	mon := d("2026-12-07") // Monday
	id, err := r.Resolve(context.Background(), mon.Add(15*time.Hour), "mix")
	if err != nil {
		t.Fatal(err)
	}
	if repo.challenges[id] != "system-design" {
		t.Fatalf("Monday should be system-design, got %s (%s)", id, repo.challenges[id])
	}
	again, _ := r.Resolve(context.Background(), mon, "mix")
	if again != id || repo.inserts != 1 {
		t.Fatalf("second resolve should reuse the persisted pick: %s vs %s, inserts=%d", again, id, repo.inserts)
	}
	// Next Monday must not repeat while another system-design challenge is unused.
	next, _ := r.Resolve(context.Background(), mon.AddDate(0, 0, 7), "mix")
	if next == id {
		t.Fatalf("next Monday repeated %s while an unused challenge exists", id)
	}
}

func TestResolveMultiTopicWeekday(t *testing.T) {
	repo := newFake()
	thu := d("2026-12-10")
	id, err := Resolver{Repo: repo}.Resolve(context.Background(), thu, "mix")
	if err != nil {
		t.Fatal(err)
	}
	if topic := repo.challenges[id]; topic != "networking" && topic != "os" {
		t.Fatalf("Thursday should draw from networking|os, got %s", topic)
	}
}

func TestResolveOverrideWins(t *testing.T) {
	repo := newFake()
	mon := d("2026-12-07")
	repo.schedule[key(mon, "mix")] = "db-1" // manual override, off-rotation topic
	id, err := Resolver{Repo: repo}.Resolve(context.Background(), mon, "mix")
	if err != nil || id != "db-1" || repo.inserts != 0 {
		t.Fatalf("override should win: id=%s err=%v inserts=%d", id, err, repo.inserts)
	}
	// Overrides are per track.
	other, _ := Resolver{Repo: repo}.Resolve(context.Background(), mon, "other")
	if other == "" {
		t.Fatal("other track should still resolve")
	}
}

func TestResolveFallbacks(t *testing.T) {
	repo := newFake()
	sun := d("2026-12-06") // rotation topic has no challenges
	id, err := Resolver{Repo: repo}.Resolve(context.Background(), sun, "mix")
	if err != nil || id == "" {
		t.Fatalf("empty topic should fall back to any challenge: id=%q err=%v", id, err)
	}
	tue := d("2026-12-08") // no rotation rows at all
	if id, err := (Resolver{Repo: repo}).Resolve(context.Background(), tue, "mix"); err != nil || id == "" {
		t.Fatalf("missing rotation should fall back: id=%q err=%v", id, err)
	}
	repo.challenges = map[string]string{}
	if _, err := (Resolver{Repo: repo}).Resolve(context.Background(), d("2026-12-09"), "mix"); !errors.Is(err, ErrNoChallenges) {
		t.Fatalf("want ErrNoChallenges, got %v", err)
	}
}

func TestResolveAvoidsFutureOverrides(t *testing.T) {
	repo := newFake()
	mon := d("2026-12-07")
	// sd-1 is pinned for a future date, so today's auto pick should take sd-2.
	repo.schedule[key(mon.AddDate(0, 0, 14), "mix")] = "sd-1"
	id, _ := Resolver{Repo: repo}.Resolve(context.Background(), mon, "mix")
	if id != "sd-2" {
		t.Fatalf("auto pick should avoid a challenge pinned for a future date, got %s", id)
	}
}

func TestTopicsFor(t *testing.T) {
	repo := newFake()
	r := Resolver{Repo: repo}
	topicOf := func(id string) (string, bool) { t, ok := repo.challenges[id]; return t, ok }
	thu := d("2026-12-10")
	got, _ := r.TopicsFor(context.Background(), thu, "mix", topicOf)
	if !slices.Equal(got, []string{"networking", "os"}) {
		t.Fatalf("rotation preview = %v", got)
	}
	repo.schedule[key(thu, "mix")] = "db-1"
	got, _ = r.TopicsFor(context.Background(), thu, "mix", topicOf)
	if !slices.Equal(got, []string{"databases"}) {
		t.Fatalf("override preview = %v", got)
	}
	if repo.inserts != 0 {
		t.Fatal("TopicsFor must not schedule anything")
	}
}
