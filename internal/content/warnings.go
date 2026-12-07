package content

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

const (
	// MinWeekdayPool is the smallest number of challenges a weekday should draw from: the
	// daily for that weekday repeats every <pool size> weeks.
	MinWeekdayPool = 5
	// MinRepeatGap is the shortest acceptable gap between two dailies of the same challenge.
	MinRepeatGap = 5 * 7 * 24 * time.Hour
)

// warnings finds problems that don't make the content invalid but will hurt the daily.
func warnings(b *Bundle) []string {
	var out []string

	perTopic := map[string]int{} // challenges that can be dailies (practice-only ones can't)
	for _, c := range b.Challenges {
		if !c.PracticeOnly {
			perTopic[c.Topic]++
		}
	}
	scheduled := map[string]bool{}
	for _, r := range b.Rotation {
		scheduled[r.Topic] = true
	}
	practiceOnly := map[string]bool{}
	for _, t := range b.PracticeOnly {
		practiceOnly[t] = true
	}

	// 1. Topics with challenges but no weekday (and not deliberately practice-only).
	for _, t := range b.Topics {
		if n := perTopic[t.Slug]; n > 0 && !scheduled[t.Slug] && !practiceOnly[t.Slug] {
			out = append(out, fmt.Sprintf(
				"config/rotation.yaml: topic %q has %d challenge(s) but no weekday, so they never become dailies; "+
					"add it to a weekday, or list it under practice_only if that's intended", t.Slug, n))
		}
	}

	// 2. Weekdays drawing from fewer than MinWeekdayPool challenges.
	type key struct {
		track string
		day   int
	}
	dayTopics := map[key][]string{}
	for _, r := range b.Rotation {
		k := key{r.Track, r.Weekday}
		dayTopics[k] = append(dayTopics[k], r.Topic)
	}
	keys := make([]key, 0, len(dayTopics))
	for k := range dayTopics {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].track != keys[j].track {
			return keys[i].track < keys[j].track
		}
		return (keys[i].day+6)%7 < (keys[j].day+6)%7 // Monday first
	})
	for _, k := range keys {
		n := 0
		for _, t := range dayTopics[k] {
			n += perTopic[t]
		}
		day := weekdayOrder[(k.day+6)%7]
		switch {
		case n == 0:
			out = append(out, fmt.Sprintf(
				"config/rotation.yaml: tracks.%s.%s draws from [%s], which has no challenges: that day falls back to any topic",
				k.track, day, strings.Join(dayTopics[k], ", ")))
		case n < MinWeekdayPool:
			out = append(out, fmt.Sprintf(
				"config/rotation.yaml: tracks.%s.%s draws from [%s] with only %d challenge(s): its daily repeats every %d week(s); add %d more for %d weeks",
				k.track, day, strings.Join(dayTopics[k], ", "), n, n, MinWeekdayPool-n, MinWeekdayPool))
		}
	}

	// 3. Pins that put the same challenge on two dates less than MinRepeatGap apart.
	// (Pins close to an automatic pick are checked by `logicle seed`, which can see the database.)
	type pin struct {
		date time.Time
		raw  string
	}
	pins := map[string][]pin{} // track/challenge → dates
	for _, s := range b.Schedule {
		d, err := time.Parse(time.DateOnly, s.Date)
		if err != nil {
			continue // already an error
		}
		k := s.Track + "/" + s.ChallengeID
		pins[k] = append(pins[k], pin{d, s.Date})
	}
	pinKeys := make([]string, 0, len(pins))
	for k := range pins {
		pinKeys = append(pinKeys, k)
	}
	sort.Strings(pinKeys)
	for _, k := range pinKeys {
		ps := pins[k]
		sort.Slice(ps, func(i, j int) bool { return ps[i].date.Before(ps[j].date) })
		for i := 1; i < len(ps); i++ {
			if gap := ps[i].date.Sub(ps[i-1].date); gap < MinRepeatGap {
				track, id, _ := strings.Cut(k, "/")
				out = append(out, fmt.Sprintf(
					"config/schedule.yaml: %s is pinned on %s and %s (track %s), %d days apart; repeats should be at least %d days apart",
					id, ps[i-1].raw, ps[i].raw, track, int(gap.Hours()/24), int(MinRepeatGap.Hours()/24)))
			}
		}
	}
	return out
}
