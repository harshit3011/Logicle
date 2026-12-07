package content

import (
	"fmt"
	"io/fs"
	"path"
	"slices"
	"sort"
	"strings"
)

// LoadBundle reads config (topics.yaml, rotation.yaml, schedule.yaml) and content/<topic>/*.md,
// validating everything. It returns every problem at once as Errors.
//
// Files and directories starting with "_" or "." are skipped (e.g. content/_templates/).
func LoadBundle(configFS, contentFS fs.FS) (*Bundle, error) {
	var errs Errors
	b := &Bundle{}

	b.Topics = loadTopics(configFS, &errs)
	topics := map[string]bool{}
	for _, t := range b.Topics {
		topics[t.Slug] = true
	}
	b.Rotation, b.PracticeOnly = loadRotation(configFS, topics, &errs)
	b.Challenges = loadChallenges(contentFS, topics, &errs)

	ids := map[string]bool{}
	for _, c := range b.Challenges {
		ids[c.ID] = c.PracticeOnly
	}
	b.Schedule = loadSchedule(configFS, ids, &errs)

	sort.Slice(b.Rotation, func(i, j int) bool {
		x, y := b.Rotation[i], b.Rotation[j]
		if x.Track != y.Track {
			return x.Track < y.Track
		}
		if x.Weekday != y.Weekday {
			return x.Weekday < y.Weekday
		}
		return x.Topic < y.Topic
	})
	if err := errs.orNil(); err != nil {
		return nil, err
	}
	b.Warnings = warnings(b)
	return b, nil
}

func skip(name string) bool { return strings.HasPrefix(name, "_") || strings.HasPrefix(name, ".") }

func loadChallenges(fsys fs.FS, topics map[string]bool, errs *Errors) []Challenge {
	dirs, err := fs.ReadDir(fsys, ".")
	if err != nil {
		errs.add("content", "", "cannot read content directory: %v", err)
		return nil
	}
	var out []Challenge
	idFile, slugFile := map[string]string{}, map[string]string{}
	for _, d := range dirs {
		if skip(d.Name()) || !d.IsDir() {
			continue
		}
		dir := d.Name()
		if !topics[dir] {
			errs.add("content/"+dir, "", "directory does not match any topic in config/topics.yaml")
			continue
		}
		files, err := fs.ReadDir(fsys, dir)
		if err != nil {
			errs.add("content/"+dir, "", "cannot read: %v", err)
			continue
		}
		for _, f := range files {
			if f.IsDir() || skip(f.Name()) || path.Ext(f.Name()) != ".md" {
				continue
			}
			rel := path.Join(dir, f.Name())
			display := "content/" + rel
			src, err := fs.ReadFile(fsys, rel)
			if err != nil {
				errs.add(display, "", "cannot read: %v", err)
				continue
			}
			c, cerrs := parseChallenge(display, dir, src, topics)
			*errs = append(*errs, cerrs...)
			if len(cerrs) > 0 {
				continue
			}
			if other, dup := idFile[c.ID]; dup {
				errs.add(display, "id", "duplicate id %q (also in %s)", c.ID, other)
				continue
			}
			if other, dup := slugFile[c.Slug]; dup {
				errs.add(display, "slug", "duplicate slug %q (also in %s)", c.Slug, other)
				continue
			}
			idFile[c.ID], slugFile[c.Slug] = display, display
			out = append(out, c)
		}
	}
	slices.SortFunc(out, func(a, b Challenge) int { return strings.Compare(a.ID, b.ID) })
	return out
}

// Summary is a one-line description printed by `logicle validate` and `logicle seed`.
func (b *Bundle) Summary() string {
	byFormat := map[string]int{}
	practiceOnly := 0
	for _, c := range b.Challenges {
		byFormat[c.Format]++
		if c.PracticeOnly {
			practiceOnly++
		}
	}
	return fmt.Sprintf("%d topics, %d rotation rows, %d schedule overrides, %d challenges (%d design, %d quiz; %d practice-only)",
		len(b.Topics), len(b.Rotation), len(b.Schedule), len(b.Challenges), byFormat[FormatDesign], byFormat[FormatQuiz], practiceOnly)
}
