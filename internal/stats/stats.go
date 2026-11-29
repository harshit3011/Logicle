// Package stats aggregates daily results into the distributions shown after playing.
// The store returns pre-grouped rows (score, time, hints → count), so aggregation here is
// cheap and exact, and percentiles can be computed for any (score, time) from a cached Summary.
package stats

import (
	"math"
	"sort"
)

// Row is a group of identical results.
type Row struct {
	Score       int
	TimeSeconds int
	Hints       int
	Count       int
}

// Bucket is one bar of a distribution.
type Bucket struct {
	Value int `json:"value"`
	Count int `json:"count"`
}

// Summary is the aggregate for one daily challenge.
type Summary struct {
	Plays             int      `json:"plays"`
	MaxScore          int      `json:"max_score"`
	AvgScore          float64  `json:"avg_score"`
	AvgTimeSeconds    int      `json:"avg_time_seconds"`
	MedianTimeSeconds int      `json:"median_time_seconds"`
	ScoreDistribution []Bucket `json:"score_distribution"` // one bucket per score 0..max_score
	HintDistribution  []Bucket `json:"hint_distribution"`  // one bucket per hint count 0..maxHints

	rows []Row // sorted best-first (score desc, time asc), for percentiles
}

// Aggregate builds a Summary. Rows with a score above maxScore are clamped into the top bucket
// (they can't happen through the API, but stats must never panic on odd data).
func Aggregate(rows []Row, maxScore, maxHints int) Summary {
	s := Summary{
		MaxScore:          maxScore,
		ScoreDistribution: make([]Bucket, maxScore+1),
		HintDistribution:  make([]Bucket, maxHints+1),
	}
	for i := range s.ScoreDistribution {
		s.ScoreDistribution[i].Value = i
	}
	for i := range s.HintDistribution {
		s.HintDistribution[i].Value = i
	}
	var totalTime, totalScore int64
	for _, r := range rows {
		if r.Count <= 0 {
			continue
		}
		s.Plays += r.Count
		totalTime += int64(r.TimeSeconds) * int64(r.Count)
		totalScore += int64(r.Score) * int64(r.Count)
		s.ScoreDistribution[clamp(r.Score, 0, maxScore)].Count += r.Count
		s.HintDistribution[clamp(r.Hints, 0, maxHints)].Count += r.Count
		s.rows = append(s.rows, r)
	}
	if s.Plays == 0 {
		return s
	}
	s.AvgTimeSeconds = int(math.Round(float64(totalTime) / float64(s.Plays)))
	s.AvgScore = math.Round(float64(totalScore)/float64(s.Plays)*100) / 100

	byTime := append([]Row(nil), s.rows...)
	sort.Slice(byTime, func(i, j int) bool { return byTime[i].TimeSeconds < byTime[j].TimeSeconds })
	mid, seen := (s.Plays+1)/2, 0 // lower median
	for _, r := range byTime {
		seen += r.Count
		if seen >= mid {
			s.MedianTimeSeconds = r.TimeSeconds
			break
		}
	}
	sort.Slice(s.rows, func(i, j int) bool {
		return better(s.rows[i].Score, s.rows[i].TimeSeconds, s.rows[j].Score, s.rows[j].TimeSeconds)
	})
	return s
}

// better reports whether (s1, t1) ranks above (s2, t2): higher score wins, then faster time.
func better(s1, t1, s2, t2 int) bool {
	if s1 != s2 {
		return s1 > s2
	}
	return t1 < t2
}

// BetterThan returns the percentage (0-100, one decimal) of plays that the given result
// strictly beats — lower score, or same score with a slower time. ok is false with no plays.
func (s Summary) BetterThan(score, timeSeconds int) (pct float64, ok bool) {
	if s.Plays == 0 {
		return 0, false
	}
	worse := 0
	for _, r := range s.rows {
		if better(score, timeSeconds, r.Score, r.TimeSeconds) {
			worse += r.Count
		}
	}
	return math.Round(float64(worse)/float64(s.Plays)*1000) / 10, true
}

func clamp(v, lo, hi int) int {
	return max(lo, min(v, hi))
}
