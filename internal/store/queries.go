package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/harshit3011/logicle/internal/content"
	"github.com/harshit3011/logicle/internal/stats"
)

var (
	ErrNotFound      = errors.New("not found")
	ErrAlreadyPlayed = errors.New("already played")
)

const dateFmt = time.DateOnly

// ---- topics & challenges ----

func (s *Store) ListTopics(ctx context.Context) ([]content.Topic, error) {
	rows, err := s.Pool.Query(ctx, `SELECT slug, name, emoji, color FROM topics ORDER BY sort_order, slug`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (content.Topic, error) {
		var t content.Topic
		err := r.Scan(&t.Slug, &t.Name, &t.Emoji, &t.Color)
		return t, err
	})
}

// StoredChallenge is a challenge row with its active flag.
type StoredChallenge struct {
	content.Challenge
	Active bool
}

// GetChallenge returns a challenge (active or retired) with all spoiler fields.
func (s *Store) GetChallenge(ctx context.Context, id string) (StoredChallenge, error) {
	var c StoredChallenge
	var hints, keyPoints, questions []byte
	err := s.Pool.QueryRow(ctx, `
		SELECT id, slug, title, topic, format, level, tags, estimated_minutes, prompt_md, reference_md,
		       hints, key_points, questions, source_path, content_hash, active
		FROM challenges WHERE id = $1`, id).Scan(
		&c.ID, &c.Slug, &c.Title, &c.Topic, &c.Format, &c.Level, &c.Tags, &c.EstimatedMinutes,
		&c.PromptMD, &c.ReferenceMD, &hints, &keyPoints, &questions, &c.SourcePath, &c.ContentHash, &c.Active)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, ErrNotFound
	}
	if err != nil {
		return c, err
	}
	for _, f := range []struct {
		raw []byte
		dst any
	}{{hints, &c.Hints}, {keyPoints, &c.KeyPoints}, {questions, &c.Questions}} {
		if err := json.Unmarshal(f.raw, f.dst); err != nil {
			return c, fmt.Errorf("decode challenge %s: %w", id, err)
		}
	}
	return c, nil
}

// practiceEligible is the spoiler rule shared by practice picks and direct access, as SQL over
// challenge alias c and a date parameter. A challenge may be practised only if:
//
//   - it is not scheduled as a daily today or later (today's daily, or a future pin or repeat), and
//   - it has already been a daily (on a date before today), or it can never be a daily at all:
//     marked practice_only, or its topic is on no weekday.
//
// Any rotation challenge that has never been a daily is a potential future first-time daily, so
// it stays hidden until the day after it runs.
const practiceEligible = `
	NOT EXISTS (SELECT 1 FROM daily_schedule ds WHERE ds.challenge_id = c.id AND ds.date >= %[1]s::date)
	AND (
		EXISTS (SELECT 1 FROM daily_schedule ds WHERE ds.challenge_id = c.id AND ds.date < %[1]s::date)
		OR c.practice_only
		OR NOT EXISTS (SELECT 1 FROM weekday_rotation wr WHERE wr.topic = c.topic)
	)`

// IsPlayable reports whether a client may see and interact with a challenge today: it is
// today's daily (on any track), or it passes the practice rule. Everything else 404s, so a
// guessed id can't reveal a future daily.
func (s *Store) IsPlayable(ctx context.Context, id string, today time.Time) (bool, error) {
	var ok bool
	err := s.Pool.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM daily_schedule WHERE challenge_id = $1 AND date = $2::date)
		    OR EXISTS (SELECT 1 FROM challenges c WHERE c.id = $1 AND `+fmt.Sprintf(practiceEligible, "$2")+`)`,
		id, today.Format(dateFmt)).Scan(&ok)
	return ok, err
}

// PracticeCombo is how many practice challenges share one topic, format and level today.
type PracticeCombo struct {
	Topic, Format, Level string
	Count                int
}

// PracticeAvailability lists, per (topic, format, level), how many active challenges practice
// can offer today. The handler turns it into per-filter counts.
func (s *Store) PracticeAvailability(ctx context.Context, today time.Time) ([]PracticeCombo, error) {
	rows, err := s.Pool.Query(ctx, `
		SELECT c.topic, c.format, c.level, count(*)::int FROM challenges c
		WHERE c.active AND `+fmt.Sprintf(practiceEligible, "$1")+`
		GROUP BY 1, 2, 3 ORDER BY 1, 2, 3`, today.Format(dateFmt))
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (PracticeCombo, error) {
		var c PracticeCombo
		err := r.Scan(&c.Topic, &c.Format, &c.Level, &c.Count)
		return c, err
	})
}

// PracticeFilter narrows a random practice pick. Empty fields match anything.
type PracticeFilter struct {
	Topic, Format, Level string
	Exclude              []string
}

// RandomPractice picks a random active challenge matching f that passes the practice rule
// (see practiceEligible): never today's daily, a future daily, or a never-run rotation challenge.
func (s *Store) RandomPractice(ctx context.Context, f PracticeFilter, today time.Time) (string, error) {
	exclude := f.Exclude
	if exclude == nil {
		exclude = []string{}
	}
	var id string
	err := s.Pool.QueryRow(ctx, `
		SELECT c.id FROM challenges c
		WHERE c.active
		  AND ($1 = '' OR c.topic = $1)
		  AND ($2 = '' OR c.format = $2)
		  AND ($3 = '' OR c.level = $3)
		  AND NOT (c.id = ANY($4))
		  AND `+fmt.Sprintf(practiceEligible, "$5")+`
		ORDER BY random() LIMIT 1`,
		f.Topic, f.Format, f.Level, exclude, today.Format(dateFmt)).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	return id, err
}

// ---- daily.Repo ----

func (s *Store) ScheduledChallenge(ctx context.Context, date time.Time, track string) (string, bool, error) {
	var id string
	err := s.Pool.QueryRow(ctx, `SELECT challenge_id FROM daily_schedule WHERE date = $1::date AND track = $2`,
		date.Format(dateFmt), track).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	return id, err == nil, err
}

func (s *Store) RotationTopics(ctx context.Context, track string, weekday time.Weekday) ([]string, error) {
	rows, err := s.Pool.Query(ctx, `SELECT topic FROM weekday_rotation WHERE track = $1 AND weekday = $2 ORDER BY topic`,
		track, int(weekday))
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

func (s *Store) ActiveChallengeIDs(ctx context.Context, topics []string) ([]string, error) {
	rows, err := s.Pool.Query(ctx, `
		SELECT id FROM challenges
		WHERE active AND NOT practice_only AND (cardinality($1::text[]) = 0 OR topic = ANY($1)) ORDER BY id`,
		append([]string{}, topics...))
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

func (s *Store) LastScheduled(ctx context.Context, track string, ids []string, exclude time.Time) (map[string]time.Time, error) {
	rows, err := s.Pool.Query(ctx, `
		SELECT challenge_id, max(date) FROM daily_schedule
		WHERE track = $1 AND date <> $2::date AND challenge_id = ANY($3)
		GROUP BY challenge_id`, track, exclude.Format(dateFmt), ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]time.Time{}
	for rows.Next() {
		var id string
		var d time.Time
		if err := rows.Scan(&id, &d); err != nil {
			return nil, err
		}
		out[id] = d
	}
	return out, rows.Err()
}

func (s *Store) InsertAutoSchedule(ctx context.Context, date time.Time, track, id string) (string, error) {
	var got string
	err := s.Pool.QueryRow(ctx, `
		WITH ins AS (
			INSERT INTO daily_schedule (date, track, challenge_id, source)
			VALUES ($1::date, $2, $3, 'auto')
			ON CONFLICT (date, track) DO NOTHING
			RETURNING challenge_id)
		SELECT challenge_id FROM ins
		UNION ALL
		SELECT challenge_id FROM daily_schedule WHERE date = $1::date AND track = $2
		LIMIT 1`, date.Format(dateFmt), track, id).Scan(&got)
	return got, err
}

// Tracks lists the tracks that have a rotation.
func (s *Store) Tracks(ctx context.Context) ([]string, error) {
	rows, err := s.Pool.Query(ctx, `SELECT DISTINCT track FROM weekday_rotation ORDER BY track`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// ---- results & stats ----

// Result is a row to insert into results.
type Result struct {
	DeviceID    string
	ChallengeID string
	Date        time.Time
	Track       string // "" for practice
	Mode        string
	Format      string
	TimeSeconds int
	HintsUsed   int
	Score       int
	MaxScore    int
	Detail      map[string]any
}

// InsertResult stores a result. A second daily result for the same device/date/track
// returns ErrAlreadyPlayed.
func (s *Store) InsertResult(ctx context.Context, r Result) (int64, error) {
	detail, err := json.Marshal(r.Detail)
	if err != nil {
		return 0, err
	}
	var track *string
	if r.Track != "" {
		track = &r.Track
	}
	var id int64
	err = s.Pool.QueryRow(ctx, `
		INSERT INTO results (anon_device_id, challenge_id, date, track, mode, format, time_seconds,
		                     hints_used, score, max_score, detail)
		VALUES ($1::uuid, $2, $3::date, $4, $5, $6, $7, $8, $9, $10, $11::jsonb)
		RETURNING id`,
		r.DeviceID, r.ChallengeID, r.Date.Format(dateFmt), track, r.Mode, r.Format, r.TimeSeconds,
		r.HintsUsed, r.Score, r.MaxScore, string(detail)).Scan(&id)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return 0, ErrAlreadyPlayed
	}
	return id, err
}

// DailyResultRows returns grouped daily results for one challenge on (date, track).
func (s *Store) DailyResultRows(ctx context.Context, date time.Time, track, challengeID string) ([]stats.Row, error) {
	rows, err := s.Pool.Query(ctx, `
		SELECT score, time_seconds, hints_used, count(*) FROM results
		WHERE mode = 'daily' AND date = $1::date AND track = $2 AND challenge_id = $3
		GROUP BY score, time_seconds, hints_used`, date.Format(dateFmt), track, challengeID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (stats.Row, error) {
		var row stats.Row
		err := r.Scan(&row.Score, &row.TimeSeconds, &row.Hints, &row.Count)
		return row, err
	})
}
