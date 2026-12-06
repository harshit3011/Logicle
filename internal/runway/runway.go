// Package runway predicts the upcoming daily schedule and how long it runs before a challenge
// repeats. It drives the real daily.Resolver against an in-memory copy of the database, so the
// prediction is exactly what production will pick (as long as content and pins don't change).
package runway

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/harshit3011/logicle/internal/daily"
)

// Snapshot is the scheduler's view of the database for one track.
type Snapshot struct {
	Track      string
	Rotation   map[time.Weekday][]string // weekday → topics
	Challenges map[string]Challenge      // every challenge, active or not
	Schedule   map[string]ScheduleRow    // YYYY-MM-DD → row (this track)
}

// Challenge is what the simulation needs to know about one challenge.
type Challenge struct {
	Topic  string
	Active bool
}

// ScheduleRow is an existing daily_schedule row.
type ScheduleRow struct {
	ID     string
	Source string // manual | auto
}

// Day is one predicted daily.
type Day struct {
	Date     time.Time
	Number   int // 0 when the launch date is unknown
	ID       string
	Topic    string
	Source   string    // "manual" (pin), "auto" (already picked), "predicted"
	LastUsed time.Time // previous daily of the same challenge; zero if it's new
}

// New reports whether this is the challenge's first daily.
func (d Day) New() bool { return d.LastUsed.IsZero() }

// Report is the result of a simulation.
type Report struct {
	Track string
	From  time.Time
	Days  []Day
	// Runway is the number of consecutive new dailies starting at From. If every simulated
	// day is new, it equals len(Days) and Capped is true ("at least").
	Runway int
	Capped bool
	// FirstRepeat is the first day that repeats a challenge, if any within the horizon.
	FirstRepeat *Day
	// WeekdayRepeat is each weekday's first repeat within the horizon.
	WeekdayRepeat map[time.Weekday]Day
	// Blank lists days with nothing to schedule (no active challenges at all).
	Blank []time.Time
}

// Low reports whether the runway is shorter than warn days.
func (r Report) Low(warn int) bool { return !r.Capped && r.Runway < warn }

// Simulate predicts horizon days starting at from (a UTC date). launch may be zero.
func Simulate(s Snapshot, from, launch time.Time, horizon int) (Report, error) {
	from = daily.DateOf(from)
	m := &memRepo{s: s, sched: map[string]string{}}
	for d, row := range s.Schedule {
		m.sched[d] = row.ID
	}
	res := daily.Resolver{Repo: m}
	rep := Report{Track: s.Track, From: from, WeekdayRepeat: map[time.Weekday]Day{}}
	ctx := context.Background()
	runwayOpen := true

	for i := range horizon {
		date := from.AddDate(0, 0, i)
		key := date.Format(time.DateOnly)
		source := "predicted"
		if row, ok := s.Schedule[key]; ok {
			source = row.Source
		}
		id, err := res.Resolve(ctx, date, s.Track)
		if errors.Is(err, daily.ErrNoChallenges) {
			rep.Blank = append(rep.Blank, date)
			runwayOpen = false
			continue
		}
		if err != nil {
			return rep, err
		}
		day := Day{Date: date, ID: id, Topic: s.Challenges[id].Topic, Source: source, LastUsed: m.lastBefore(id, date)}
		if !launch.IsZero() {
			day.Number = daily.Number(launch, date)
		}
		rep.Days = append(rep.Days, day)

		if day.New() {
			if runwayOpen {
				rep.Runway++
			}
			continue
		}
		if runwayOpen {
			runwayOpen = false
			d := day
			rep.FirstRepeat = &d
		}
		if _, seen := rep.WeekdayRepeat[date.Weekday()]; !seen {
			rep.WeekdayRepeat[date.Weekday()] = day
		}
	}
	rep.Capped = runwayOpen && len(rep.Blank) == 0
	return rep, nil
}

// memRepo implements daily.Repo over a Snapshot, recording predicted picks as it goes.
type memRepo struct {
	s     Snapshot
	sched map[string]string // YYYY-MM-DD → id
}

func (m *memRepo) ScheduledChallenge(_ context.Context, date time.Time, _ string) (string, bool, error) {
	id, ok := m.sched[date.Format(time.DateOnly)]
	return id, ok, nil
}

func (m *memRepo) RotationTopics(_ context.Context, _ string, wd time.Weekday) ([]string, error) {
	t := slices.Clone(m.s.Rotation[wd])
	slices.Sort(t)
	return t, nil
}

func (m *memRepo) ActiveChallengeIDs(_ context.Context, topics []string) ([]string, error) {
	var out []string
	for id, c := range m.s.Challenges {
		if c.Active && (len(topics) == 0 || slices.Contains(topics, c.Topic)) {
			out = append(out, id)
		}
	}
	slices.Sort(out)
	return out, nil
}

func (m *memRepo) LastScheduled(_ context.Context, _ string, ids []string, exclude time.Time) (map[string]time.Time, error) {
	ex := exclude.Format(time.DateOnly)
	out := map[string]time.Time{}
	for d, id := range m.sched {
		if d == ex || !slices.Contains(ids, id) {
			continue
		}
		t, _ := time.Parse(time.DateOnly, d)
		if t.After(out[id]) {
			out[id] = t
		}
	}
	return out, nil
}

func (m *memRepo) InsertAutoSchedule(_ context.Context, date time.Time, _ string, id string) (string, error) {
	k := date.Format(time.DateOnly)
	if got, ok := m.sched[k]; ok {
		return got, nil
	}
	m.sched[k] = id
	return id, nil
}

// lastBefore is the latest date before date on which id was the daily.
func (m *memRepo) lastBefore(id string, date time.Time) time.Time {
	var last time.Time
	for d, got := range m.sched {
		if got != id {
			continue
		}
		t, _ := time.Parse(time.DateOnly, d)
		if t.Before(date) && t.After(last) {
			last = t
		}
	}
	return last
}
