package game

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/harshit3011/logicle/internal/content"
)

const (
	ModeDaily    = "daily"
	ModePractice = "practice"

	MaxTimeSeconds = 4 * 60 * 60 // anything longer is a tab left open; reject rather than skew stats
	MaxHints       = 3
)

var (
	uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	idPattern   = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)
)

// ValidID reports whether s looks like a challenge/topic/track identifier.
func ValidID(s string) bool { return idPattern.MatchString(s) }

// ValidDeviceID reports whether s is a UUID.
func ValidDeviceID(s string) bool { return uuidPattern.MatchString(s) }

// Submission is the POST /api/results body.
type Submission struct {
	DeviceID    string `json:"device_id"`
	ChallengeID string `json:"challenge_id"`
	Mode        string `json:"mode"`
	Track       string `json:"track,omitempty"` // daily only; defaults to the app's default track
	TimeSeconds int    `json:"time_seconds"`

	// Design.
	HintsUsed        int   `json:"hints_used"`
	CoveredKeyPoints []int `json:"covered_key_points,omitempty"` // 0-based indices into key_points

	// Quiz: one entry per question, in order. null or "" means unanswered (timed out).
	Answers []*string `json:"answers,omitempty"`
}

// FieldErrors maps a JSON field to what's wrong with it.
type FieldErrors map[string]string

func (fe FieldErrors) Error() string {
	keys := make([]string, 0, len(fe))
	for k := range fe {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = k + ": " + fe[k]
	}
	return strings.Join(parts, "; ")
}

// ValidateEnvelope checks the parts of a submission that don't need the challenge.
func ValidateEnvelope(s *Submission, defaultTrack string) FieldErrors {
	fe := FieldErrors{}
	if !ValidDeviceID(s.DeviceID) {
		fe["device_id"] = "must be a UUID"
	}
	if !ValidID(s.ChallengeID) {
		fe["challenge_id"] = "invalid challenge id"
	}
	switch s.Mode {
	case ModeDaily:
		if s.Track == "" {
			s.Track = defaultTrack
		}
		if !ValidID(s.Track) {
			fe["track"] = "invalid track"
		}
	case ModePractice:
		if s.Track != "" {
			fe["track"] = "only allowed for daily mode"
		}
	default:
		fe["mode"] = `must be "daily" or "practice"`
	}
	if s.TimeSeconds < 1 || s.TimeSeconds > MaxTimeSeconds {
		fe["time_seconds"] = fmt.Sprintf("must be between 1 and %d", MaxTimeSeconds)
	}
	if len(fe) == 0 {
		return nil
	}
	return fe
}

// Scored is the server-computed outcome of a submission.
type Scored struct {
	Score    int
	MaxScore int
	Hints    int
	Detail   map[string]any // stored in results.detail
}

// DesignGrader scores a design submission. v1 trusts the player's self-assessment
// (SelfAssessed); this is the seam for an AI grader that reads a written answer later.
type DesignGrader interface {
	GradeDesign(ctx context.Context, c content.Challenge, s Submission) (Scored, FieldErrors)
}

// SelfAssessed scores a design challenge by the key points the player ticked.
type SelfAssessed struct{}

func (SelfAssessed) GradeDesign(_ context.Context, c content.Challenge, s Submission) (Scored, FieldErrors) {
	fe := FieldErrors{}
	if s.HintsUsed < 0 || s.HintsUsed > len(c.Hints) {
		fe["hints_used"] = fmt.Sprintf("must be between 0 and %d", len(c.Hints))
	}
	if len(s.Answers) > 0 {
		fe["answers"] = "not allowed for design challenges"
	}
	seen := map[int]bool{}
	covered := []int{}
	for _, i := range s.CoveredKeyPoints {
		switch {
		case i < 0 || i >= len(c.KeyPoints):
			fe["covered_key_points"] = fmt.Sprintf("indices must be between 0 and %d", len(c.KeyPoints)-1)
		case seen[i]:
			fe["covered_key_points"] = fmt.Sprintf("duplicate index %d", i)
		default:
			seen[i] = true
			covered = append(covered, i)
		}
	}
	if len(fe) > 0 {
		return Scored{}, fe
	}
	sort.Ints(covered)
	return Scored{
		Score: len(covered), MaxScore: len(c.KeyPoints), Hints: s.HintsUsed,
		Detail: map[string]any{"covered_key_points": covered},
	}, nil
}

// Score validates s against challenge c and computes the score server-side.
// Quiz answers are re-checked here; the client's own idea of its score is never trusted.
func Score(ctx context.Context, c content.Challenge, s Submission, grader DesignGrader) (Scored, FieldErrors) {
	switch c.Format {
	case content.FormatDesign:
		return grader.GradeDesign(ctx, c, s)
	case content.FormatQuiz:
		fe := FieldErrors{}
		if s.HintsUsed != 0 {
			fe["hints_used"] = "must be 0 for quizzes"
		}
		if len(s.CoveredKeyPoints) > 0 {
			fe["covered_key_points"] = "not allowed for quizzes"
		}
		if len(s.Answers) != len(c.Questions) {
			fe["answers"] = fmt.Sprintf("need exactly %d entries (null for unanswered)", len(c.Questions))
		}
		for i, a := range s.Answers {
			if a != nil && len(*a) > MaxAnswerLen {
				fe[fmt.Sprintf("answers[%d]", i)] = fmt.Sprintf("at most %d characters", MaxAnswerLen)
			}
		}
		if len(fe) > 0 {
			return Scored{}, fe
		}
		correct := make([]bool, len(c.Questions))
		answers := make([]string, len(c.Questions))
		score := 0
		for i, q := range c.Questions {
			if s.Answers[i] != nil {
				answers[i] = strings.TrimSpace(*s.Answers[i])
			}
			if CheckAnswer(q, answers[i]) {
				correct[i] = true
				score++
			}
		}
		return Scored{
			Score: score, MaxScore: len(c.Questions),
			Detail: map[string]any{"answers": answers, "correct": correct},
		}, nil
	}
	return Scored{}, FieldErrors{"challenge_id": "challenge has an unknown format"}
}
