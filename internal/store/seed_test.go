package store

import (
	"context"
	"io"
	"log/slog"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/harshit3011/logicle/internal/content"
	"github.com/harshit3011/logicle/migrations"
)

// openTestStore connects to TEST_DATABASE_URL (a throwaway database — tables are dropped!)
// and skips the test when it's unset, so `go test ./...` works without Docker.
func openTestStore(t *testing.T) *Store {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping database integration test")
	}
	ctx := context.Background()
	st, err := Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	_, err = st.Pool.Exec(ctx, `DROP TABLE IF EXISTS results, daily_schedule, weekday_rotation, challenges, topics, schema_migrations CASCADE`)
	if err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	if _, err := st.Migrate(ctx, migrations.FS, log); err != nil {
		t.Fatal(err)
	}
	if n, err := st.Migrate(ctx, migrations.FS, log); err != nil || n != 0 {
		t.Fatalf("second migrate should be a no-op, applied=%d err=%v", n, err)
	}
	return st
}

func TestSyncIsIdempotent(t *testing.T) {
	st := openTestStore(t)
	ctx := context.Background()
	b, err := content.LoadBundle(os.DirFS("../../config"), os.DirFS("../../content"))
	if err != nil {
		t.Fatal(err)
	}
	b.Schedule = []content.ScheduleEntry{{Date: "2030-01-01", Track: "mix", ChallengeID: b.Challenges[0].ID}}
	today := time.Date(2029, 12, 1, 0, 0, 0, 0, time.UTC)

	r1, err := st.Sync(ctx, b, today)
	if err != nil {
		t.Fatal(err)
	}
	if r1.ChallengesInserted != len(b.Challenges) {
		t.Fatalf("first sync: %s", r1)
	}
	r2, err := st.Sync(ctx, b, today)
	if err != nil {
		t.Fatal(err)
	}
	if r2.ChallengesUnchanged != len(b.Challenges) || r2.ChallengesInserted+r2.ChallengesUpdated+r2.ChallengesRetired != 0 {
		t.Fatalf("second sync should change nothing: %s", r2)
	}

	// Edit one challenge, remove another, drop the override.
	b.Challenges[1].ContentHash = "changed"
	removed := b.Challenges[2].ID
	b.Challenges = append(b.Challenges[:2], b.Challenges[3:]...)
	b.Schedule = nil
	r3, err := st.Sync(ctx, b, today)
	if err != nil {
		t.Fatal(err)
	}
	if r3.ChallengesUpdated != 1 || r3.ChallengesRetired != 1 || r3.ScheduleRemoved != 1 {
		t.Fatalf("third sync: %s", r3)
	}
	var active bool
	if err := st.Pool.QueryRow(ctx, `SELECT active FROM challenges WHERE id = $1`, removed).Scan(&active); err != nil || active {
		t.Fatalf("removed challenge should be retired, active=%v err=%v", active, err)
	}
}

// Editing schedule.yaml must never swap out a daily that people already played.
func TestSyncNeverRewritesPlayedDays(t *testing.T) {
	st := openTestStore(t)
	ctx := context.Background()
	b, err := content.LoadBundle(os.DirFS("../../config"), os.DirFS("../../content"))
	if err != nil {
		t.Fatal(err)
	}
	a, c, d := b.Challenges[0], b.Challenges[1], b.Challenges[2]
	today := time.Date(2029, 12, 10, 0, 0, 0, 0, time.UTC)
	b.Schedule = []content.ScheduleEntry{
		{Date: "2029-12-10", Track: "mix", ChallengeID: a.ID}, // today
		{Date: "2029-12-11", Track: "mix", ChallengeID: a.ID}, // tomorrow
	}
	if _, err := st.Sync(ctx, b, today); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Pool.Exec(ctx, `
		INSERT INTO results (anon_device_id, challenge_id, date, track, mode, format, time_seconds, score, max_score)
		VALUES ('11111111-1111-4111-8111-111111111111', $1, '2029-12-10', 'mix', 'daily', $2, 60, 1, 5)`, a.ID, a.Format); err != nil {
		t.Fatal(err)
	}

	// Re-pin today and a past date: both ignored. Re-pinning tomorrow still works.
	b.Schedule = []content.ScheduleEntry{
		{Date: "2029-12-01", Track: "mix", ChallengeID: c.ID},
		{Date: "2029-12-10", Track: "mix", ChallengeID: c.ID},
		{Date: "2029-12-11", Track: "mix", ChallengeID: d.ID},
	}
	r, err := st.Sync(ctx, b, today)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.ScheduleKept) != 2 || r.ScheduleUpserted != 1 {
		t.Fatalf("report: %s", r)
	}
	pinned := func(date string) string {
		var id string
		err := st.Pool.QueryRow(ctx, `SELECT challenge_id FROM daily_schedule WHERE date = $1::date AND track = 'mix'`, date).Scan(&id)
		if err != nil {
			return "none"
		}
		return id
	}
	if got := pinned("2029-12-10"); got != a.ID {
		t.Errorf("today's played daily changed to %s", got)
	}
	if got := pinned("2029-12-01"); got != "none" {
		t.Errorf("past date got pinned to %s", got)
	}
	if got := pinned("2029-12-11"); got != d.ID {
		t.Errorf("tomorrow = %s, want %s", got, d.ID)
	}

	// Removing today's pin from config must not drop it either.
	b.Schedule = nil
	if _, err := st.Sync(ctx, b, today); err != nil {
		t.Fatal(err)
	}
	if got := pinned("2029-12-10"); got != a.ID {
		t.Errorf("removing the override dropped today's played daily (now %s)", got)
	}
	if got := pinned("2029-12-11"); got != "none" {
		t.Errorf("tomorrow's removed override should fall back to rotation, still %s", got)
	}
}

// A pin within five weeks of another daily of the same challenge (here an automatic pick) is
// reported, not refused.
func TestSyncWarnsWhenAPinRepeatsTooSoon(t *testing.T) {
	st := openTestStore(t)
	ctx := context.Background()
	b, err := content.LoadBundle(os.DirFS("../../config"), os.DirFS("../../content"))
	if err != nil {
		t.Fatal(err)
	}
	today := time.Date(2029, 12, 10, 0, 0, 0, 0, time.UTC)
	if _, err := st.Sync(ctx, b, today); err != nil {
		t.Fatal(err)
	}
	id := b.Challenges[0].ID
	if _, err := st.InsertAutoSchedule(ctx, time.Date(2029, 12, 3, 0, 0, 0, 0, time.UTC), "mix", id); err != nil {
		t.Fatal(err)
	}
	b.Schedule = []content.ScheduleEntry{
		{Date: "2029-12-20", Track: "mix", ChallengeID: id},                 // 17 days after the auto pick
		{Date: "2030-03-01", Track: "mix", ChallengeID: b.Challenges[1].ID}, // nothing nearby
	}
	r, err := st.Sync(ctx, b, today)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Warnings) != 1 || !strings.Contains(r.Warnings[0], id+" on 2029-12-20") || !strings.Contains(r.Warnings[0], "2029-12-03") {
		t.Fatalf("warnings = %v", r.Warnings)
	}
}
