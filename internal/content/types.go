// Package content loads and validates everything `logicle seed` syncs into Postgres:
// topics, the weekday rotation, schedule overrides, and the markdown challenges.
package content

// Formats and levels. These are content-schema values (not topics), so constants are fine.
const (
	FormatDesign = "design"
	FormatQuiz   = "quiz"

	KindMCQ   = "mcq"
	KindShort = "short"

	DefaultTrack = "mix"
)

var (
	Levels  = []string{"junior", "mid", "senior"}
	Formats = []string{FormatDesign, FormatQuiz}
)

// Topic is a row of the topics table.
type Topic struct {
	Slug  string `yaml:"slug"  json:"slug"`
	Name  string `yaml:"name"  json:"name"`
	Emoji string `yaml:"emoji" json:"emoji"`
	Color string `yaml:"color" json:"color"`
}

// RotationEntry is one row of weekday_rotation. Weekday uses time.Weekday numbering (0 = Sunday).
type RotationEntry struct {
	Track   string
	Weekday int
	Topic   string
}

// ScheduleEntry is an explicit (manual) row of daily_schedule.
type ScheduleEntry struct {
	Date        string // YYYY-MM-DD
	Track       string
	ChallengeID string
}

// Question is one quiz question. Answer for mcq must equal one of Options exactly.
// For short answers, Accept lists extra accepted spellings (matching is case/whitespace-insensitive).
type Question struct {
	Prompt      string   `yaml:"prompt"      json:"prompt"`
	Kind        string   `yaml:"kind"        json:"kind"`
	Options     []string `yaml:"options"     json:"options,omitempty"`
	Answer      string   `yaml:"answer"      json:"answer"`
	Accept      []string `yaml:"accept"      json:"accept,omitempty"`
	Explanation string   `yaml:"explanation" json:"explanation"`
}

// Challenge is a fully parsed challenge, including spoilers. Never serialize it to clients directly.
type Challenge struct {
	ID               string
	Slug             string
	Title            string
	Topic            string
	Format           string
	Level            string
	Tags             []string
	EstimatedMinutes int
	// PracticeOnly challenges (frontmatter `practice_only: true`) are never scheduled as a daily
	// and are always available in practice.
	PracticeOnly bool
	PromptMD     string // body before "## Reference answer"
	ReferenceMD  string // design only
	Hints        []string
	KeyPoints    []string
	Questions    []Question
	SourcePath   string
	ContentHash  string
}

// Bundle is everything seed needs.
type Bundle struct {
	Topics       []Topic
	Rotation     []RotationEntry
	PracticeOnly []string // topics deliberately kept out of dailies (rotation.yaml practice_only)
	Schedule     []ScheduleEntry
	Challenges   []Challenge
	// Warnings are problems that don't block a seed but will hurt the daily: idle topics,
	// small weekday pools, pins that repeat a challenge too soon. See warnings.go.
	Warnings []string
}
