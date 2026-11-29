// Package daily decides which challenge is "today's" for a track.
//
// Resolution order for (date, track):
//  1. An existing daily_schedule row — a manual override from config/schedule.yaml, or an
//     auto pick persisted the first time the date was resolved.
//  2. Otherwise pick from the active challenges of that weekday's rotation topics, preferring
//     challenges never scheduled on any other date, then the least recently used. The pick is
//     deterministic (seeded by the date) and is persisted, so it never changes for that day.
//  3. If the rotation topics have no challenges (or the weekday has no rotation rows), fall back
//     to all active challenges, so the daily never breaks.
package daily

import (
	"context"
	"errors"
	"hash/fnv"
	"slices"
	"time"
)

// ErrNoChallenges means there is nothing at all to schedule.
var ErrNoChallenges = errors.New("daily: no active challenges to schedule")

// DateOf returns the UTC calendar date of t, as midnight UTC.
func DateOf(t time.Time) time.Time {
	y, m, d := t.UTC().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// Number is the 1-based challenge number for date, where launch is #1.
// Dates before launch return values < 1.
func Number(launch, date time.Time) int {
	days := DateOf(date).Sub(DateOf(launch)) / (24 * time.Hour) // UTC has no DST, so this is exact
	return int(days) + 1
}

// NextReset is the next 00:00 UTC after now.
func NextReset(now time.Time) time.Time {
	return DateOf(now).AddDate(0, 0, 1)
}

// Pick deterministically chooses one of candidates for date. Candidates absent from lastUsed
// (never scheduled on another date) are preferred; otherwise the least recently used ones form
// the pool. Within the pool, a hash of the date selects the winner. Returns "" if candidates is empty.
func Pick(date time.Time, candidates []string, lastUsed map[string]time.Time) string {
	if len(candidates) == 0 {
		return ""
	}
	sorted := slices.Clone(candidates)
	slices.Sort(sorted)
	sorted = slices.Compact(sorted)

	var pool []string
	for _, id := range sorted {
		if _, used := lastUsed[id]; !used {
			pool = append(pool, id)
		}
	}
	if len(pool) == 0 {
		var oldest time.Time
		for i, id := range sorted {
			if t := lastUsed[id]; i == 0 || t.Before(oldest) {
				oldest = t
			}
		}
		for _, id := range sorted {
			if lastUsed[id].Equal(oldest) {
				pool = append(pool, id)
			}
		}
	}
	h := fnv.New64a()
	h.Write([]byte(DateOf(date).Format(time.DateOnly)))
	return pool[h.Sum64()%uint64(len(pool))]
}

// Repo is the persistence the resolver needs. Implemented by store.Store.
type Repo interface {
	// ScheduledChallenge returns the daily_schedule row for (date, track), if any.
	ScheduledChallenge(ctx context.Context, date time.Time, track string) (id string, ok bool, err error)
	// RotationTopics returns the topics for a weekday on a track.
	RotationTopics(ctx context.Context, track string, weekday time.Weekday) ([]string, error)
	// ActiveChallengeIDs returns active challenge IDs in any of topics (all active if topics is empty).
	ActiveChallengeIDs(ctx context.Context, topics []string) ([]string, error)
	// LastScheduled returns, for each of ids scheduled on track on a date other than exclude,
	// the most recent such date.
	LastScheduled(ctx context.Context, track string, ids []string, exclude time.Time) (map[string]time.Time, error)
	// InsertAutoSchedule records an auto pick unless a row already exists, and returns the
	// challenge ID that is scheduled afterwards (the existing one if another request won the race).
	InsertAutoSchedule(ctx context.Context, date time.Time, track, id string) (string, error)
}

// Resolver resolves the daily challenge using a Repo.
type Resolver struct {
	Repo Repo
}

// Resolve returns the challenge ID for (date, track), creating the auto pick if needed.
func (r Resolver) Resolve(ctx context.Context, date time.Time, track string) (string, error) {
	date = DateOf(date)
	if id, ok, err := r.Repo.ScheduledChallenge(ctx, date, track); err != nil || ok {
		return id, err
	}
	topics, err := r.Repo.RotationTopics(ctx, track, date.Weekday())
	if err != nil {
		return "", err
	}
	var candidates []string
	if len(topics) > 0 {
		if candidates, err = r.Repo.ActiveChallengeIDs(ctx, topics); err != nil {
			return "", err
		}
	}
	if len(candidates) == 0 { // fallback: never break the daily
		if candidates, err = r.Repo.ActiveChallengeIDs(ctx, nil); err != nil {
			return "", err
		}
	}
	if len(candidates) == 0 {
		return "", ErrNoChallenges
	}
	used, err := r.Repo.LastScheduled(ctx, track, candidates, date)
	if err != nil {
		return "", err
	}
	return r.Repo.InsertAutoSchedule(ctx, date, track, Pick(date, candidates, used))
}

// TopicsFor previews which topics a date will draw from without scheduling anything: the
// scheduled challenge's topic if a row exists, else the rotation topics. Used for the
// "tomorrow: <topic>" teaser.
func (r Resolver) TopicsFor(ctx context.Context, date time.Time, track string, topicOf func(id string) (string, bool)) ([]string, error) {
	date = DateOf(date)
	id, ok, err := r.Repo.ScheduledChallenge(ctx, date, track)
	if err != nil {
		return nil, err
	}
	if ok {
		if t, found := topicOf(id); found {
			return []string{t}, nil
		}
	}
	return r.Repo.RotationTopics(ctx, track, date.Weekday())
}
