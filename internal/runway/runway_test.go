package runway

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"
)

func date(s string) time.Time {
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		panic(err)
	}
	return t
}

// snapshot: Mon draws from "a" (n challenges), every other day from "b" (10 challenges).
func snapshot(nA int) Snapshot {
	s := Snapshot{Track: "mix", Rotation: map[time.Weekday][]string{}, Challenges: map[string]Challenge{}, Schedule: map[string]ScheduleRow{}}
	for wd := time.Sunday; wd <= time.Saturday; wd++ {
		s.Rotation[wd] = []string{"b"}
	}
	s.Rotation[time.Monday] = []string{"a"}
	for i := 1; i <= nA; i++ {
		s.Challenges[fmt.Sprintf("a-%03d", i)] = Challenge{Topic: "a", Active: true}
	}
	for i := 1; i <= 60; i++ { // plenty: other days never repeat in these tests
		s.Challenges[fmt.Sprintf("b-%03d", i)] = Challenge{Topic: "b", Active: true}
	}
	return s
}

func TestRunwayUntilTheSmallestWeekdayRepeats(t *testing.T) {
	launch := date("2026-12-14") // a Monday
	r, err := Simulate(snapshot(3), launch, launch, 60)
	if err != nil {
		t.Fatal(err)
	}
	// Mondays 12-14, 12-21, 12-28 are new; Mon 2027-01-04 (day 22) is the first repeat.
	if r.Runway != 21 || r.Capped || r.FirstRepeat == nil || r.FirstRepeat.Date != date("2027-01-04") {
		t.Fatalf("runway=%d capped=%v first=%+v", r.Runway, r.Capped, r.FirstRepeat)
	}
	if r.FirstRepeat.Number != 22 || r.FirstRepeat.LastUsed.IsZero() {
		t.Fatalf("first repeat details: %+v", *r.FirstRepeat)
	}
	// The repeat is the least recently used Monday challenge: the one from 2026-12-14.
	if got := r.FirstRepeat.LastUsed; got != date("2026-12-14") {
		t.Fatalf("repeat should be of the 2026-12-14 challenge, last used %v", got)
	}
	if _, ok := r.WeekdayRepeat[time.Tuesday]; ok {
		t.Fatal("Tuesday has 60 challenges and must not repeat within 60 days")
	}
	if !r.Low(30) || r.Low(14) {
		t.Fatalf("Low(30)=%v Low(14)=%v with runway %d", r.Low(30), r.Low(14), r.Runway)
	}
}

func TestRunwayRespectsExistingRows(t *testing.T) {
	s := snapshot(3)
	// a-001 already ran on Mon 2026-12-07 (before the simulation starts).
	s.Schedule["2026-12-07"] = ScheduleRow{ID: "a-001", Source: "auto"}
	// And a pin on Mon 2026-12-21 repeats it two weeks later.
	s.Schedule["2026-12-21"] = ScheduleRow{ID: "a-001", Source: "manual"}
	r, err := Simulate(s, date("2026-12-14"), time.Time{}, 30)
	if err != nil {
		t.Fatal(err)
	}
	if r.Runway != 7 || r.FirstRepeat.Date != date("2026-12-21") || r.FirstRepeat.Source != "manual" {
		t.Fatalf("runway=%d first=%+v", r.Runway, r.FirstRepeat)
	}
	if r.Days[0].ID == "a-001" {
		t.Fatal("the simulation must prefer a never-used challenge over one used last week")
	}
	if r.FirstRepeat.Number != 0 {
		t.Fatal("no launch date: no numbers")
	}
}

func TestRunwayCappedAndBlank(t *testing.T) {
	r, err := Simulate(snapshot(10), date("2026-12-14"), time.Time{}, 20)
	if err != nil {
		t.Fatal(err)
	}
	if !r.Capped || r.Runway != 20 || r.Low(14) {
		t.Fatalf("want capped 20: %+v", r)
	}

	empty := Snapshot{Track: "mix", Rotation: map[time.Weekday][]string{}, Challenges: map[string]Challenge{}, Schedule: map[string]ScheduleRow{}}
	r, err = Simulate(empty, date("2026-12-14"), time.Time{}, 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Blank) != 3 || r.Capped || r.Runway != 0 || !r.Low(14) {
		t.Fatalf("empty content should report blank days: %+v", r)
	}
}

func TestReports(t *testing.T) {
	launch := date("2026-12-14")
	r, _ := Simulate(snapshot(3), launch, launch, 60)
	var text, md bytes.Buffer
	r.WriteText(&text, 30)
	r.WriteMarkdown(&md, 30)
	for _, want := range []string{"Runway: 21 day(s)", "first repeat Mon 2027-01-04 (#22)", "below the 30-day warning threshold", "REPEAT (last 2026-12-14, 21 days ago)"} {
		if !strings.Contains(text.String(), want) {
			t.Errorf("text report missing %q:\n%s", want, text.String())
		}
	}
	if !strings.Contains(md.String(), "> [!WARNING]") || !strings.Contains(md.String(), "| Mon | 2027-01-04 (#22) |") {
		t.Errorf("markdown report:\n%s", md.String())
	}
}
