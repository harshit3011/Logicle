package game

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/harshit3011/logicle/internal/content"
)

func TestCheckAnswer(t *testing.T) {
	mcq := content.Question{Kind: content.KindMCQ, Options: []string{"A D C B", "A B C D"}, Answer: "A D C B"}
	short := content.Question{Kind: content.KindShort, Answer: "TIME_WAIT", Accept: []string{"TIME-WAIT", "time wait"}}
	bigO := content.Question{Kind: content.KindShort, Answer: "O(n^2)", Accept: []string{"O(n²)"}}
	cases := []struct {
		name  string
		q     content.Question
		given string
		want  bool
	}{
		{"mcq exact", mcq, "A D C B", true},
		{"mcq surrounding space", mcq, "  A D C B ", true},
		{"mcq wrong option", mcq, "A B C D", false},
		{"mcq is not fuzzy", mcq, "a d c b", false},
		{"mcq empty", mcq, "", false},
		{"short exact", short, "TIME_WAIT", true},
		{"short case-insensitive", short, "time_wait", true},
		{"short accepted alt", short, "Time-Wait", true},
		{"short alt with spaces", short, "TIMEWAIT", true}, // "time wait" normalizes to "timewait"
		{"short trailing period + quotes", short, `"time_wait."`, true},
		{"short wrong", short, "CLOSE_WAIT", false},
		{"short whitespace only", short, "   ", false},
		{"short spaces inside", bigO, "O(n ^ 2)", true},
		{"short unicode alt", bigO, "o(n²)", true},
		{"short too long", short, strings.Repeat("x", MaxAnswerLen+1), false},
		{"unknown kind", content.Question{Kind: "essay", Answer: "x"}, "x", false},
	}
	for _, c := range cases {
		if got := CheckAnswer(c.q, c.given); got != c.want {
			t.Errorf("%s: CheckAnswer(%q) = %v, want %v", c.name, c.given, got, c.want)
		}
	}
}

func TestShuffledOptionsDeterministicPermutation(t *testing.T) {
	opts := []string{"right", "w1", "w2", "w3"}
	a := ShuffledOptions("dsa-001", 0, opts)
	b := ShuffledOptions("dsa-001", 0, opts)
	if !slices.Equal(a, b) {
		t.Fatalf("not deterministic: %v vs %v", a, b)
	}
	sorted := slices.Clone(a)
	slices.Sort(sorted)
	want := slices.Clone(opts)
	slices.Sort(want)
	if !slices.Equal(sorted, want) {
		t.Fatalf("not a permutation: %v", a)
	}
	if !slices.Equal(opts, []string{"right", "w1", "w2", "w3"}) {
		t.Fatal("input mutated")
	}
	// The correct answer (listed first by authors) should not stay first everywhere.
	first := 0
	for i := range 40 {
		if ShuffledOptions("quiz-x", i, opts)[0] == "right" {
			first++
		}
	}
	if first > 25 {
		t.Errorf("answer stayed first in %d/40 questions — shuffle looks broken", first)
	}
}

func quiz() content.Challenge {
	qs := make([]content.Question, 5)
	for i := range qs {
		qs[i] = content.Question{Prompt: "p", Kind: content.KindMCQ, Options: []string{"yes", "no"}, Answer: "yes", Explanation: "secret-explanation"}
	}
	qs[4] = content.Question{Prompt: "p", Kind: content.KindShort, Answer: "443", Explanation: "secret-explanation"}
	return content.Challenge{ID: "net-1", Format: content.FormatQuiz, Questions: qs, PromptMD: "intro"}
}

func design() content.Challenge {
	return content.Challenge{
		ID: "sd-1", Format: content.FormatDesign, PromptMD: "prompt",
		Hints: []string{"secret-hint-1", "secret-hint-2", "secret-hint-3"}, ReferenceMD: "secret-reference",
		KeyPoints: []string{"secret-kp", "k2", "k3", "k4", "k5", "k6"},
	}
}

func TestPublicViewHasNoSpoilers(t *testing.T) {
	for _, c := range []content.Challenge{quiz(), design()} {
		b, _ := json.Marshal(PublicView(c, content.Topic{Slug: "t"}))
		s := string(b)
		for _, secret := range []string{"secret", `"answer"`, "explanation", "accept"} {
			if strings.Contains(s, secret) {
				t.Errorf("%s public view leaks %q: %s", c.Format, secret, s)
			}
		}
	}
	v := PublicView(design(), content.Topic{})
	if v.HintCount != 3 || v.KeyPointCount != 6 || v.MaxScore != 6 {
		t.Errorf("design view counts wrong: %+v", v)
	}
	q := PublicView(quiz(), content.Topic{})
	if len(q.Questions) != 5 || q.Questions[0].N != 1 || len(q.Questions[4].Options) != 0 || q.MaxScore != 5 {
		t.Errorf("quiz view wrong: %+v", q.Questions)
	}
}

func ptr(s string) *string { return &s }

func TestValidateEnvelope(t *testing.T) {
	ok := Submission{DeviceID: "3f2b8c1e-9a4d-4e2b-8f7a-1c2d3e4f5a6b", ChallengeID: "net-1", Mode: ModeDaily, TimeSeconds: 90}
	s := ok
	if fe := ValidateEnvelope(&s, "mix"); fe != nil || s.Track != "mix" {
		t.Fatalf("valid submission rejected: %v (track=%q)", fe, s.Track)
	}
	cases := []struct {
		name  string
		mut   func(*Submission)
		field string
	}{
		{"bad device", func(s *Submission) { s.DeviceID = "not-a-uuid" }, "device_id"},
		{"bad challenge id", func(s *Submission) { s.ChallengeID = "../etc" }, "challenge_id"},
		{"bad mode", func(s *Submission) { s.Mode = "ranked" }, "mode"},
		{"practice with track", func(s *Submission) { s.Mode = ModePractice; s.Track = "mix" }, "track"},
		{"bad track", func(s *Submission) { s.Track = "Mix!" }, "track"},
		{"zero time", func(s *Submission) { s.TimeSeconds = 0 }, "time_seconds"},
		{"huge time", func(s *Submission) { s.TimeSeconds = MaxTimeSeconds + 1 }, "time_seconds"},
	}
	for _, c := range cases {
		s := ok
		c.mut(&s)
		fe := ValidateEnvelope(&s, "mix")
		if _, has := fe[c.field]; !has {
			t.Errorf("%s: want error on %s, got %v", c.name, c.field, fe)
		}
	}
}

func TestScoreQuizIsServerSide(t *testing.T) {
	s := Submission{Answers: []*string{ptr("yes"), ptr("no"), nil, ptr(" yes "), ptr("443")}}
	got, fe := Score(context.Background(), quiz(), s, SelfAssessed{})
	if fe != nil {
		t.Fatal(fe)
	}
	if got.Score != 3 || got.MaxScore != 5 {
		t.Fatalf("score = %d/%d, want 3/5", got.Score, got.MaxScore)
	}
	if c := got.Detail["correct"].([]bool); !slices.Equal(c, []bool{true, false, false, true, true}) {
		t.Fatalf("correct = %v", c)
	}
}

func TestScoreQuizValidation(t *testing.T) {
	cases := []struct {
		name  string
		s     Submission
		field string
	}{
		{"too few answers", Submission{Answers: []*string{ptr("yes")}}, "answers"},
		{"hints on quiz", Submission{HintsUsed: 1, Answers: make([]*string, 5)}, "hints_used"},
		{"key points on quiz", Submission{CoveredKeyPoints: []int{0}, Answers: make([]*string, 5)}, "covered_key_points"},
		{"answer too long", Submission{Answers: []*string{ptr(strings.Repeat("x", 201)), nil, nil, nil, nil}}, "answers[0]"},
	}
	for _, c := range cases {
		if _, fe := Score(context.Background(), quiz(), c.s, SelfAssessed{}); fe[c.field] == "" {
			t.Errorf("%s: want error on %s, got %v", c.name, c.field, fe)
		}
	}
}

func TestScoreDesign(t *testing.T) {
	got, fe := Score(context.Background(), design(), Submission{HintsUsed: 1, CoveredKeyPoints: []int{5, 0, 2, 3}}, SelfAssessed{})
	if fe != nil || got.Score != 4 || got.MaxScore != 6 || got.Hints != 1 {
		t.Fatalf("got %+v, %v", got, fe)
	}
	if c := got.Detail["covered_key_points"].([]int); !slices.Equal(c, []int{0, 2, 3, 5}) {
		t.Fatalf("covered not normalized: %v", c)
	}
	cases := []struct {
		name  string
		s     Submission
		field string
	}{
		{"index out of range", Submission{CoveredKeyPoints: []int{6}}, "covered_key_points"},
		{"negative index", Submission{CoveredKeyPoints: []int{-1}}, "covered_key_points"},
		{"duplicate index", Submission{CoveredKeyPoints: []int{1, 1}}, "covered_key_points"},
		{"too many hints", Submission{HintsUsed: 4}, "hints_used"},
		{"negative hints", Submission{HintsUsed: -1}, "hints_used"},
		{"answers on design", Submission{Answers: []*string{ptr("x")}}, "answers"},
	}
	for _, c := range cases {
		if _, fe := Score(context.Background(), design(), c.s, SelfAssessed{}); fe[c.field] == "" {
			t.Errorf("%s: want error on %s, got %v", c.name, c.field, fe)
		}
	}
}
