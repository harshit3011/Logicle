package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/harshit3011/logicle/internal/runway"
)

// RunwaySnapshot reads what the daily scheduler sees for track (practice-only challenges count
// as inactive: they are never scheduled), inside a READ ONLY
// transaction: `logicle runway` never writes, even when given a read-write DATABASE_URL.
func (s *Store) RunwaySnapshot(ctx context.Context, track string) (runway.Snapshot, error) {
	snap := runway.Snapshot{
		Track:      track,
		Rotation:   map[time.Weekday][]string{},
		Challenges: map[string]runway.Challenge{},
		Schedule:   map[string]runway.ScheduleRow{},
	}
	err := pgx.BeginTxFunc(ctx, s.Pool, pgx.TxOptions{AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT weekday, topic FROM weekday_rotation WHERE track = $1`, track)
		if err != nil {
			return err
		}
		var wd int
		var topic string
		if _, err := pgx.ForEachRow(rows, []any{&wd, &topic}, func() error {
			snap.Rotation[time.Weekday(wd)] = append(snap.Rotation[time.Weekday(wd)], topic)
			return nil
		}); err != nil {
			return err
		}

		rows, err = tx.Query(ctx, `SELECT id, topic, active AND NOT practice_only FROM challenges`)
		if err != nil {
			return err
		}
		var id string
		var active bool
		if _, err := pgx.ForEachRow(rows, []any{&id, &topic, &active}, func() error {
			snap.Challenges[id] = runway.Challenge{Topic: topic, Active: active}
			return nil
		}); err != nil {
			return err
		}

		rows, err = tx.Query(ctx, `SELECT date::text, challenge_id, source FROM daily_schedule WHERE track = $1`, track)
		if err != nil {
			return err
		}
		var date, source string
		_, err = pgx.ForEachRow(rows, []any{&date, &id, &source}, func() error {
			snap.Schedule[date] = runway.ScheduleRow{ID: id, Source: source}
			return nil
		})
		return err
	})
	return snap, err
}
