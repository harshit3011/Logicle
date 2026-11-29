package stats

import "testing"

func TestAggregateEmpty(t *testing.T) {
	s := Aggregate(nil, 5, 3)
	if s.Plays != 0 || len(s.ScoreDistribution) != 6 || len(s.HintDistribution) != 4 {
		t.Fatalf("empty summary wrong: %+v", s)
	}
	if _, ok := s.BetterThan(5, 10); ok {
		t.Fatal("percentile with no plays should be !ok")
	}
}

func TestAggregate(t *testing.T) {
	rows := []Row{
		{Score: 5, TimeSeconds: 60, Hints: 0, Count: 2},
		{Score: 4, TimeSeconds: 120, Hints: 1, Count: 3},
		{Score: 2, TimeSeconds: 300, Hints: 3, Count: 1},
		{Score: 0, TimeSeconds: 30, Hints: 0, Count: 0}, // empty group ignored
		{Score: 9, TimeSeconds: 90, Hints: 7, Count: 1}, // out of range: clamped, not panicking
	}
	s := Aggregate(rows, 5, 3)
	if s.Plays != 7 {
		t.Fatalf("plays = %d", s.Plays)
	}
	// avg time = (120 + 360 + 300 + 90) / 7 = 124.3 → 124
	if s.AvgTimeSeconds != 124 {
		t.Errorf("avg time = %d, want 124", s.AvgTimeSeconds)
	}
	// times sorted: 60,60,90,120,120,120,300 → lower median (4th) = 120
	if s.MedianTimeSeconds != 120 {
		t.Errorf("median = %d, want 120", s.MedianTimeSeconds)
	}
	wantScores := []int{0, 0, 1, 0, 3, 3} // the 9 clamps into 5
	for i, b := range s.ScoreDistribution {
		if b.Value != i || b.Count != wantScores[i] {
			t.Errorf("score bucket %d = %+v, want count %d", i, b, wantScores[i])
		}
	}
	wantHints := []int{2, 3, 0, 2}
	for i, b := range s.HintDistribution {
		if b.Count != wantHints[i] {
			t.Errorf("hint bucket %d = %+v, want %d", i, b, wantHints[i])
		}
	}
}

func TestBetterThan(t *testing.T) {
	s := Aggregate([]Row{
		{Score: 5, TimeSeconds: 60, Count: 1},
		{Score: 4, TimeSeconds: 100, Count: 2},
		{Score: 4, TimeSeconds: 200, Count: 1},
		{Score: 1, TimeSeconds: 10, Count: 6},
	}, 5, 3)
	cases := []struct {
		score, time int
		want        float64
	}{
		{5, 30, 100}, // beats everyone
		{5, 60, 90},  // ties the 5/60 (not strictly better), beats the other 9
		{4, 150, 70}, // beats 4/200 and the six 1s
		{4, 100, 70}, // ties 4/100s
		{1, 5, 60},   // same score as the six 1/10s but faster: beats them
		{0, 1, 0},    // worst
	}
	for _, c := range cases {
		got, ok := s.BetterThan(c.score, c.time)
		if !ok || got != c.want {
			t.Errorf("BetterThan(%d, %d) = %v, want %v", c.score, c.time, got, c.want)
		}
	}
}
