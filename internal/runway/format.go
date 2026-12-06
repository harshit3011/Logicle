package runway

import (
	"fmt"
	"io"
	"strings"
	"time"
)

var weekdaysMonFirst = []time.Weekday{time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday, time.Saturday, time.Sunday}

// Headline is a one-line summary.
func (r Report) Headline(warn int) string {
	from := r.From.Format("Mon 2006-01-02")
	var b strings.Builder
	switch {
	case r.Capped:
		fmt.Fprintf(&b, "Runway: %d+ days of new dailies from %s (no repeats within the %d days simulated)", r.Runway, from, len(r.Days))
	case r.FirstRepeat != nil:
		fr := r.FirstRepeat
		fmt.Fprintf(&b, "Runway: %d day(s) of new dailies from %s; first repeat %s%s: %s (%s), last daily %s",
			r.Runway, from, fr.Date.Format("Mon 2006-01-02"), number(fr.Number), fr.ID, fr.Topic, fr.LastUsed.Format("2006-01-02"))
	default:
		fmt.Fprintf(&b, "Runway: %d day(s) of new dailies from %s", r.Runway, from)
	}
	if len(r.Blank) > 0 {
		fmt.Fprintf(&b, "; %d day(s) with NO challenge to schedule (first %s)", len(r.Blank), r.Blank[0].Format("2006-01-02"))
	}
	if r.Low(warn) {
		fmt.Fprintf(&b, " — below the %d-day warning threshold", warn)
	}
	return b.String()
}

func number(n int) string {
	if n <= 0 {
		return ""
	}
	return fmt.Sprintf(" (#%d)", n)
}

// listDays is how many days of the schedule the detailed listing shows.
func (r Report) listDays() int {
	return min(len(r.Days), r.Runway+7)
}

// WriteText writes a terminal report.
func (r Report) WriteText(w io.Writer, warn int) {
	fmt.Fprintln(w, r.Headline(warn))
	fmt.Fprintln(w)
	fmt.Fprintln(w, "First repeat per weekday:")
	for _, wd := range weekdaysMonFirst {
		if d, ok := r.WeekdayRepeat[wd]; ok {
			fmt.Fprintf(w, "  %s  %s%-7s  %-20s %s\n", wd.String()[:3], d.Date.Format("2006-01-02"), number(d.Number), d.ID, d.Topic)
		} else {
			fmt.Fprintf(w, "  %s  none within %d days\n", wd.String()[:3], len(r.Days))
		}
	}
	fmt.Fprintln(w)
	fmt.Fprintf(w, "Upcoming (track %s):\n", r.Track)
	fmt.Fprintf(w, "  %-10s %-5s %-3s  %-20s %-16s %s\n", "date", "#", "day", "challenge", "topic", "status")
	for _, d := range r.Days[:r.listDays()] {
		fmt.Fprintf(w, "  %-10s %-5s %-3s  %-20s %-16s %s\n", d.Date.Format("2006-01-02"), num(d.Number), d.Date.Weekday().String()[:3], d.ID, d.Topic, status(d))
	}
}

// WriteMarkdown writes a GitHub-flavoured report (job summaries, issues).
func (r Report) WriteMarkdown(w io.Writer, warn int) {
	icon := "✅"
	if r.Low(warn) || len(r.Blank) > 0 {
		icon = "⚠️"
	}
	fmt.Fprintf(w, "### %s Daily runway (track `%s`)\n\n%s\n\n", icon, r.Track, r.Headline(warn))
	if r.Low(warn) {
		fmt.Fprintf(w, "> [!WARNING]\n> Fewer than %d days until a daily repeats. Add challenges for the weekdays below "+
			"(see README → Adding a challenge); repeats are the fallback, so nothing breaks, but players will notice.\n\n", warn)
	}
	fmt.Fprintln(w, "| Weekday | First repeat | Challenge | Topic |\n|---|---|---|---|")
	for _, wd := range weekdaysMonFirst {
		if d, ok := r.WeekdayRepeat[wd]; ok {
			fmt.Fprintf(w, "| %s | %s%s | `%s` | %s |\n", wd.String()[:3], d.Date.Format("2006-01-02"), number(d.Number), d.ID, d.Topic)
		} else {
			fmt.Fprintf(w, "| %s | none within %d days | | |\n", wd.String()[:3], len(r.Days))
		}
	}
	fmt.Fprintf(w, "\n<details><summary>Upcoming schedule (%d days)</summary>\n\n| Date | # | Day | Challenge | Topic | Status |\n|---|---|---|---|---|---|\n", r.listDays())
	for _, d := range r.Days[:r.listDays()] {
		fmt.Fprintf(w, "| %s | %s | %s | `%s` | %s | %s |\n", d.Date.Format("2006-01-02"), num(d.Number), d.Date.Weekday().String()[:3], d.ID, d.Topic, status(d))
	}
	fmt.Fprintln(w, "\n</details>")
}

func num(n int) string {
	if n <= 0 {
		return ""
	}
	return fmt.Sprint(n)
}

func status(d Day) string {
	s := "new"
	if !d.New() {
		s = fmt.Sprintf("REPEAT (last %s, %d days ago)", d.LastUsed.Format("2006-01-02"), int(d.Date.Sub(d.LastUsed).Hours()/24))
	}
	switch d.Source {
	case "manual":
		s += ", pinned"
	case "auto":
		s += ", already picked"
	}
	return s
}
