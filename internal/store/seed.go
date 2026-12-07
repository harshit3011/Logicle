package store

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/harshit3011/logicle/internal/content"
)

// seedLockKey is the pg_advisory_xact_lock key for Sync (distinct from migrationLockKey).
const seedLockKey = 7_401_822_120

// SyncReport summarizes what a seed run changed.
type SyncReport struct {
	Topics              int
	ChallengesInserted  int
	ChallengesUpdated   int
	ChallengesUnchanged int
	ChallengesRetired   int
	RotationRows        int
	ScheduleUpserted    int
	ScheduleRemoved     int
	ScheduleKept        []string // "date/track" overrides ignored because that day was already played
	// Warnings: pins that put a challenge within content.MinRepeatGap of another daily of the
	// same challenge (a pin or an automatic pick already in the database). Not fatal.
	Warnings []string
}

func (r SyncReport) String() string {
	return fmt.Sprintf("topics=%d challenges(inserted=%d updated=%d unchanged=%d retired=%d) rotation=%d schedule(upserted=%d removed=%d)",
		r.Topics, r.ChallengesInserted, r.ChallengesUpdated, r.ChallengesUnchanged, r.ChallengesRetired,
		r.RotationRows, r.ScheduleUpserted, r.ScheduleRemoved) + keptSuffix(r.ScheduleKept)
}

func keptSuffix(kept []string) string {
	if len(kept) == 0 {
		return ""
	}
	return fmt.Sprintf(" schedule-ignored(already played: %s)", strings.Join(kept, ", "))
}

// Sync upserts a validated bundle in one transaction. It is idempotent: running it twice
// with the same files changes nothing the second time.
//
//   - topics: upserted by slug (topics removed from config are left in place, since
//     challenges and results may still reference them).
//   - challenges: upserted by id; rows only change when the file's content hash changes.
//     Challenges whose files were deleted are marked inactive, never deleted (results
//     reference them).
//   - weekday_rotation: replaced wholesale from config.
//   - daily_schedule: manual overrides upserted (replacing an auto pick for that date);
//     manual rows for today or later that were removed from config are deleted so the
//     date falls back to the rotation. Past rows are history and are kept, and an override
//     for a past date — or for today once anyone has played it — is ignored (and reported)
//     rather than rewriting a daily people already played.
func (s *Store) Sync(ctx context.Context, b *content.Bundle, today time.Time) (SyncReport, error) {
	var r SyncReport
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		// Serialise concurrent seeds (two overlapping deploys). Transaction-scoped: released on
		// commit or rollback, so a crashed release can't leave it held.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, seedLockKey); err != nil {
			return fmt.Errorf("acquire seed lock: %w", err)
		}
		for i, t := range b.Topics {
			if _, err := tx.Exec(ctx, `
				INSERT INTO topics (slug, name, emoji, color, sort_order)
				VALUES ($1, $2, $3, $4, $5)
				ON CONFLICT (slug) DO UPDATE SET
					name = EXCLUDED.name, emoji = EXCLUDED.emoji, color = EXCLUDED.color,
					sort_order = EXCLUDED.sort_order, updated_at = now()
				WHERE (topics.name, topics.emoji, topics.color, topics.sort_order)
				   IS DISTINCT FROM (EXCLUDED.name, EXCLUDED.emoji, EXCLUDED.color, EXCLUDED.sort_order)`,
				t.Slug, t.Name, t.Emoji, t.Color, i); err != nil {
				return fmt.Errorf("upsert topic %s: %w", t.Slug, err)
			}
			r.Topics++
		}

		ids := make([]string, 0, len(b.Challenges))
		for _, c := range b.Challenges {
			ids = append(ids, c.ID)
			hints, _ := json.Marshal(c.Hints)
			keyPoints, _ := json.Marshal(c.KeyPoints)
			questions, _ := json.Marshal(c.Questions)
			var inserted bool
			err := tx.QueryRow(ctx, `
				INSERT INTO challenges (id, slug, title, topic, format, level, tags, estimated_minutes,
					prompt_md, reference_md, hints, key_points, questions, source_path, content_hash, practice_only, active)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11::jsonb, $12::jsonb, $13::jsonb, $14, $15, $16, true)
				ON CONFLICT (id) DO UPDATE SET
					slug = EXCLUDED.slug, title = EXCLUDED.title, topic = EXCLUDED.topic,
					format = EXCLUDED.format, level = EXCLUDED.level, tags = EXCLUDED.tags,
					estimated_minutes = EXCLUDED.estimated_minutes, prompt_md = EXCLUDED.prompt_md,
					reference_md = EXCLUDED.reference_md, hints = EXCLUDED.hints,
					key_points = EXCLUDED.key_points, questions = EXCLUDED.questions,
					source_path = EXCLUDED.source_path, content_hash = EXCLUDED.content_hash,
					practice_only = EXCLUDED.practice_only, active = true, updated_at = now()
				WHERE challenges.content_hash IS DISTINCT FROM EXCLUDED.content_hash
				   OR challenges.source_path IS DISTINCT FROM EXCLUDED.source_path
				   OR challenges.practice_only IS DISTINCT FROM EXCLUDED.practice_only
				   OR NOT challenges.active
				RETURNING (xmax = 0)`,
				c.ID, c.Slug, c.Title, c.Topic, c.Format, c.Level, c.Tags, c.EstimatedMinutes,
				c.PromptMD, c.ReferenceMD, string(hints), string(keyPoints), string(questions),
				c.SourcePath, c.ContentHash, c.PracticeOnly,
			).Scan(&inserted)
			switch {
			case err == pgx.ErrNoRows:
				r.ChallengesUnchanged++
			case err != nil:
				return fmt.Errorf("upsert challenge %s (%s): %w", c.ID, c.SourcePath, err)
			case inserted:
				r.ChallengesInserted++
			default:
				r.ChallengesUpdated++
			}
		}
		tag, err := tx.Exec(ctx, `
			UPDATE challenges SET active = false, updated_at = now()
			WHERE active AND NOT (id = ANY($1))`, ids)
		if err != nil {
			return fmt.Errorf("retire removed challenges: %w", err)
		}
		r.ChallengesRetired = int(tag.RowsAffected())

		if _, err := tx.Exec(ctx, `DELETE FROM weekday_rotation`); err != nil {
			return fmt.Errorf("clear rotation: %w", err)
		}
		for _, e := range b.Rotation {
			if _, err := tx.Exec(ctx, `INSERT INTO weekday_rotation (track, weekday, topic) VALUES ($1, $2, $3)`,
				e.Track, e.Weekday, e.Topic); err != nil {
				return fmt.Errorf("insert rotation %s/%d/%s: %w", e.Track, e.Weekday, e.Topic, err)
			}
			r.RotationRows++
		}

		// A challenge newly marked practice_only loses any automatic pick after today (today's
		// stays: it may already be in play). The scheduler picks again on the day.
		if _, err := tx.Exec(ctx, `
			DELETE FROM daily_schedule ds USING challenges c
			WHERE c.id = ds.challenge_id AND c.practice_only AND ds.source = 'auto' AND ds.date > $1::date`,
			today.Format(time.DateOnly)); err != nil {
			return fmt.Errorf("unschedule practice-only challenges: %w", err)
		}

		dates, tracks := make([]string, 0, len(b.Schedule)), make([]string, 0, len(b.Schedule))
		for _, e := range b.Schedule {
			dates, tracks = append(dates, e.Date), append(tracks, e.Track)
		}
		tag, err = tx.Exec(ctx, `
			DELETE FROM daily_schedule ds
			WHERE ds.source = 'manual' AND ds.date >= $1::date
			  AND NOT EXISTS ( -- never swap out a daily someone already played
				SELECT 1 FROM results res
				WHERE res.mode = 'daily' AND res.date = ds.date AND res.track = ds.track)
			  AND NOT EXISTS (
				SELECT 1 FROM unnest($2::date[], $3::text[]) AS keep(date, track)
				WHERE keep.date = ds.date AND keep.track = ds.track)`,
			today.Format(time.DateOnly), dates, tracks)
		if err != nil {
			return fmt.Errorf("remove stale overrides: %w", err)
		}
		r.ScheduleRemoved = int(tag.RowsAffected())

		todayStr := today.Format(time.DateOnly)
		for _, e := range b.Schedule {
			if e.Date < todayStr {
				r.ScheduleKept = append(r.ScheduleKept, e.Date+"/"+e.Track)
				continue
			}
			if e.Date == todayStr {
				var played bool
				if err := tx.QueryRow(ctx, `
					SELECT EXISTS (SELECT 1 FROM results WHERE mode = 'daily' AND date = $1::date AND track = $2)`,
					e.Date, e.Track).Scan(&played); err != nil {
					return fmt.Errorf("check today's plays: %w", err)
				}
				if played {
					r.ScheduleKept = append(r.ScheduleKept, e.Date+"/"+e.Track)
					continue
				}
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO daily_schedule (date, track, challenge_id, source)
				VALUES ($1::date, $2, $3, 'manual')
				ON CONFLICT (date, track) DO UPDATE SET challenge_id = EXCLUDED.challenge_id, source = 'manual'
				WHERE (daily_schedule.challenge_id, daily_schedule.source) IS DISTINCT FROM (EXCLUDED.challenge_id, 'manual')`,
				e.Date, e.Track, e.ChallengeID); err != nil {
				return fmt.Errorf("upsert override %s/%s: %w", e.Date, e.Track, err)
			}
			r.ScheduleUpserted++

			// A pin close to another daily of the same challenge (pinned or auto-picked) is a
			// repeat players will notice. Only the database knows the automatic picks.
			rows, err := tx.Query(ctx, `
				SELECT date::text FROM daily_schedule
				WHERE track = $1 AND challenge_id = $2 AND date <> $3::date
				  AND abs(date - $3::date) < $4
				ORDER BY date`, e.Track, e.ChallengeID, e.Date, int(content.MinRepeatGap.Hours()/24))
			if err != nil {
				return fmt.Errorf("check pin spacing %s/%s: %w", e.Date, e.Track, err)
			}
			near, err := pgx.CollectRows(rows, pgx.RowTo[string])
			if err != nil {
				return err
			}
			if len(near) > 0 {
				r.Warnings = append(r.Warnings, fmt.Sprintf(
					"pin %s on %s (track %s) is within %d days of another daily of the same challenge on %s",
					e.ChallengeID, e.Date, e.Track, int(content.MinRepeatGap.Hours()/24), strings.Join(near, ", ")))
			}
		}
		return nil
	})
	return r, err
}
