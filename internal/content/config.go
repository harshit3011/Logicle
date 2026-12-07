package content

import (
	"bytes"
	"fmt"
	"io/fs"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

var weekdays = map[string]time.Weekday{
	"sun": time.Sunday, "mon": time.Monday, "tue": time.Tuesday, "wed": time.Wednesday,
	"thu": time.Thursday, "fri": time.Friday, "sat": time.Saturday,
}

var weekdayOrder = []string{"mon", "tue", "wed", "thu", "fri", "sat", "sun"}

func decodeStrict(fsys fs.FS, name string, out any, errs *Errors) bool {
	display := "config/" + name
	b, err := fs.ReadFile(fsys, name)
	if err != nil {
		errs.add(display, "", "cannot read: %v", err)
		return false
	}
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	if err := dec.Decode(out); err != nil {
		errs.add(display, "", "invalid YAML: %v", err)
		return false
	}
	return true
}

func loadTopics(fsys fs.FS, errs *Errors) []Topic {
	const file = "config/topics.yaml"
	var doc struct {
		Topics []Topic `yaml:"topics"`
	}
	if !decodeStrict(fsys, "topics.yaml", &doc, errs) {
		return nil
	}
	if len(doc.Topics) == 0 {
		errs.add(file, "topics", "at least one topic is required")
	}
	seen := map[string]bool{}
	for i, t := range doc.Topics {
		f := func(n string) string { return fmt.Sprintf("topics[%d].%s", i, n) }
		if !idPattern.MatchString(t.Slug) {
			errs.add(file, f("slug"), "lowercase letters, digits and dashes (got %q)", t.Slug)
		} else if seen[t.Slug] {
			errs.add(file, f("slug"), "duplicate slug %q", t.Slug)
		}
		seen[t.Slug] = true
		if strings.TrimSpace(t.Name) == "" {
			errs.add(file, f("name"), "required")
		}
		if strings.TrimSpace(t.Emoji) == "" {
			errs.add(file, f("emoji"), "required")
		}
		if !colorPattern.MatchString(t.Color) {
			errs.add(file, f("color"), "must be a #rrggbb hex color (got %q)", t.Color)
		}
	}
	return doc.Topics
}

func loadRotation(fsys fs.FS, topics map[string]bool, errs *Errors) ([]RotationEntry, []string) {
	const file = "config/rotation.yaml"
	var doc struct {
		Tracks       map[string]map[string][]string `yaml:"tracks"`
		PracticeOnly []string                       `yaml:"practice_only"`
	}
	if !decodeStrict(fsys, "rotation.yaml", &doc, errs) {
		return nil, nil
	}
	if _, ok := doc.Tracks[DefaultTrack]; !ok {
		errs.add(file, "tracks", "the %q track is required", DefaultTrack)
	}
	tracks := make([]string, 0, len(doc.Tracks))
	for t := range doc.Tracks {
		tracks = append(tracks, t)
	}
	sort.Strings(tracks) // deterministic error order

	var out []RotationEntry
	for _, track := range tracks {
		days := doc.Tracks[track]
		if !idPattern.MatchString(track) {
			errs.add(file, "tracks."+track, "track names are lowercase letters, digits and dashes")
		}
		for _, day := range weekdayOrder {
			if _, ok := days[day]; !ok {
				errs.add(file, fmt.Sprintf("tracks.%s.%s", track, day), "missing weekday (all 7 are required)")
			}
		}
		for day, ts := range days {
			field := fmt.Sprintf("tracks.%s.%s", track, day)
			wd, ok := weekdays[day]
			if !ok {
				errs.add(file, field, "unknown weekday; use mon tue wed thu fri sat sun")
				continue
			}
			if len(ts) == 0 {
				errs.add(file, field, "needs at least one topic")
			}
			dup := map[string]bool{}
			for _, t := range ts {
				if !topics[t] {
					errs.add(file, field, "unknown topic %q", t)
				}
				if dup[t] {
					errs.add(file, field, "duplicate topic %q", t)
				}
				dup[t] = true
				out = append(out, RotationEntry{Track: track, Weekday: int(wd), Topic: t})
			}
		}
	}

	// practice_only: topics deliberately kept out of dailies (their challenges are practice-only).
	inRotation := map[string]bool{}
	for _, r := range out {
		inRotation[r.Topic] = true
	}
	seen := map[string]bool{}
	for i, t := range doc.PracticeOnly {
		field := fmt.Sprintf("practice_only[%d]", i)
		switch {
		case !topics[t]:
			errs.add(file, field, "unknown topic %q", t)
		case inRotation[t]:
			errs.add(file, field, "topic %q is also on a weekday; a topic is either in the rotation or practice-only", t)
		case seen[t]:
			errs.add(file, field, "duplicate topic %q", t)
		}
		seen[t] = true
	}
	return out, doc.PracticeOnly
}

// challengeIDs maps every challenge id to whether it is practice-only (which can't be pinned).
func loadSchedule(fsys fs.FS, challengeIDs map[string]bool, errs *Errors) []ScheduleEntry {
	const file = "config/schedule.yaml"
	var doc struct {
		Overrides []struct {
			Date      string `yaml:"date"`
			Track     string `yaml:"track"`
			Challenge string `yaml:"challenge"`
		} `yaml:"overrides"`
	}
	if !decodeStrict(fsys, "schedule.yaml", &doc, errs) {
		return nil
	}
	seen := map[string]int{}
	out := make([]ScheduleEntry, 0, len(doc.Overrides))
	for i, o := range doc.Overrides {
		f := func(n string) string { return fmt.Sprintf("overrides[%d].%s", i, n) }
		if o.Track == "" {
			o.Track = DefaultTrack
		}
		if _, err := time.Parse(time.DateOnly, o.Date); err != nil {
			errs.add(file, f("date"), "want YYYY-MM-DD (got %q)", o.Date)
		}
		if practiceOnly, ok := challengeIDs[o.Challenge]; !ok {
			errs.add(file, f("challenge"), "unknown challenge id %q", o.Challenge)
		} else if practiceOnly {
			errs.add(file, f("challenge"), "%q is practice_only, so it can't be a daily; remove the pin or the flag", o.Challenge)
		}
		key := o.Date + "/" + o.Track
		if j, dup := seen[key]; dup {
			errs.add(file, f("date"), "duplicate override for %s on track %s (also overrides[%d])", o.Date, o.Track, j)
		}
		seen[key] = i
		out = append(out, ScheduleEntry{Date: o.Date, Track: o.Track, ChallengeID: o.Challenge})
	}
	return out
}
