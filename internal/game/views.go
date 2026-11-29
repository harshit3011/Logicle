package game

import "github.com/harshit3011/logicle/internal/content"

// TopicView is a topic as sent to clients.
type TopicView struct {
	Slug  string `json:"slug"`
	Name  string `json:"name"`
	Emoji string `json:"emoji"`
	Color string `json:"color"`
}

func NewTopicView(t content.Topic) TopicView {
	return TopicView{Slug: t.Slug, Name: t.Name, Emoji: t.Emoji, Color: t.Color}
}

// QuestionView is a quiz question without its answer or explanation.
type QuestionView struct {
	N       int      `json:"n"` // 1-based, as used in /quiz/:q/answer
	Prompt  string   `json:"prompt"`
	Kind    string   `json:"kind"`
	Options []string `json:"options,omitempty"`
}

// ChallengeView is the spoiler-free challenge payload: no hints, key points, reference answer,
// quiz answers or explanations. It's the only challenge shape initial payloads may contain.
type ChallengeView struct {
	ID               string         `json:"id"`
	Slug             string         `json:"slug"`
	Title            string         `json:"title"`
	Topic            TopicView      `json:"topic"`
	Format           string         `json:"format"`
	Level            string         `json:"level"`
	Tags             []string       `json:"tags"`
	EstimatedMinutes int            `json:"estimated_minutes"`
	PromptMD         string         `json:"prompt_md"`
	HintCount        int            `json:"hint_count,omitempty"`      // design
	KeyPointCount    int            `json:"key_point_count,omitempty"` // design; max score
	Questions        []QuestionView `json:"questions,omitempty"`       // quiz
	MaxScore         int            `json:"max_score"`
}

// PublicView redacts c for clients.
func PublicView(c content.Challenge, t content.Topic) ChallengeView {
	v := ChallengeView{
		ID: c.ID, Slug: c.Slug, Title: c.Title, Topic: NewTopicView(t), Format: c.Format,
		Level: c.Level, Tags: c.Tags, EstimatedMinutes: c.EstimatedMinutes, PromptMD: c.PromptMD,
		MaxScore: MaxScore(c),
	}
	if v.Tags == nil {
		v.Tags = []string{}
	}
	switch c.Format {
	case content.FormatDesign:
		v.HintCount, v.KeyPointCount = len(c.Hints), len(c.KeyPoints)
	case content.FormatQuiz:
		v.Questions = make([]QuestionView, len(c.Questions))
		for i, q := range c.Questions {
			qv := QuestionView{N: i + 1, Prompt: q.Prompt, Kind: q.Kind}
			if q.Kind == content.KindMCQ {
				qv.Options = ShuffledOptions(c.ID, i, q.Options)
			}
			v.Questions[i] = qv
		}
	}
	return v
}

// MaxScore is the best possible score for c.
func MaxScore(c content.Challenge) int {
	if c.Format == content.FormatQuiz {
		return len(c.Questions)
	}
	return len(c.KeyPoints)
}
