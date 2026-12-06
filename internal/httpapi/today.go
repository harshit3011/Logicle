package httpapi

import (
	"errors"
	"net/http"
	"time"

	"github.com/harshit3011/logicle/internal/daily"
)

// todayView is the public "Question of the Day" widget contract, version 1. It is read by other
// sites (vidya-bodha.com), so treat it as a public API: add fields freely, but never rename or
// remove one without bumping Version.
//
// It deliberately carries no prompt, options, hints, key points, answers or explanations; the
// type has no field that could hold them. TestTodayNeverLeaksAnswers enforces this.
type todayView struct {
	Version    int    `json:"version"`
	ID         string `json:"id"`
	Date       string `json:"date"`       // YYYY-MM-DD, UTC
	Number     int    `json:"number"`     // days since LAUNCH_DATE + 1
	Title      string `json:"title"`      // e.g. "Design a URL shortener"
	Topic      string `json:"topic"`      // display name, e.g. "System Design"
	Difficulty string `json:"difficulty"` // easy | medium | hard
	PlayURL    string `json:"playUrl"`
	ResetsAt   string `json:"resetsAt"` // next 00:00 UTC, RFC 3339
}

const todayVersion = 1

// difficulty maps content levels to the widget's vocabulary.
var difficulty = map[string]string{"junior": "easy", "mid": "medium", "senior": "hard"}

// GET /api/today: answer-free summary of today's daily (default track) for external widgets.
func (a *api) getToday(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	now := a.now()
	today := daily.DateOf(now)
	if a.notLaunched(w, today) {
		return
	}
	id, err := a.dailyID(ctx, today, a.Config.DefaultTrack)
	if errors.Is(err, daily.ErrNoChallenges) {
		writeError(w, http.StatusServiceUnavailable, codeNoChallenges, "no challenges have been seeded yet")
		return
	}
	if err != nil {
		a.internalError(w, r, err)
		return
	}
	c, err := a.challenge(ctx, id)
	if err != nil {
		a.internalError(w, r, err)
		return
	}
	topic, _, err := a.topic(ctx, c.Topic)
	if err != nil {
		a.internalError(w, r, err)
		return
	}
	diff, ok := difficulty[c.Level]
	if !ok {
		diff = "medium"
	}
	v := todayView{
		Version:    todayVersion,
		ID:         c.ID,
		Date:       today.Format(time.DateOnly),
		Number:     daily.Number(a.Config.Launch, today),
		Title:      c.Title,
		Topic:      topic.Name,
		Difficulty: diff,
		PlayURL:    a.Config.AppURL + widgetQuery,
		ResetsAt:   daily.NextReset(now).Format(time.RFC3339),
	}
	dayCache(w, now, time.Minute, 5*time.Minute, 5*time.Minute)
	writeJSONETag(w, r, v, v)
}

// widgetQuery tags clicks from the vidya-bodha.com card for analytics.
const widgetQuery = "/?utm_source=vidya-bodha&utm_medium=widget&utm_campaign=qotd"
