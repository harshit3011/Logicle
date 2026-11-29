package store

import (
	"context"
	"io"
	"log/slog"
	"os"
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
