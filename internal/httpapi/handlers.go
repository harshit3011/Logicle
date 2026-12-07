package httpapi

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/harshit3011/logicle/internal/content"
	"github.com/harshit3011/logicle/internal/daily"
	"github.com/harshit3011/logicle/internal/game"
	"github.com/harshit3011/logicle/internal/stats"
	"github.com/harshit3011/logicle/internal/store"
)

// GET /api/topics
func (a *api) getTopics(w http.ResponseWriter, r *http.Request) {
	ts, err := a.listTopics(r.Context())
	if err != nil {
		a.internalError(w, r, err)
		return
	}
	out := make([]game.TopicView, len(ts))
	for i, t := range ts {
		out[i] = game.NewTopicView(t)
	}
	publicCache(w, 5*time.Minute, 5*time.Minute)
	writeJSON(w, http.StatusOK, map[string]any{"topics": out})
}

// trackParam validates ?track= (default track when absent). Writes the error on failure.
func (a *api) trackParam(w http.ResponseWriter, r *http.Request) (string, bool) {
	track := r.URL.Query().Get("track")
	if track == "" {
		return a.Config.DefaultTrack, true
	}
	ok, err := a.knownTrack(r.Context(), track)
	if err != nil {
		a.internalError(w, r, err)
		return "", false
	}
	if !game.ValidID(track) || !ok {
		writeFieldErrors(w, map[string]string{"track": "unknown track"})
		return "", false
	}
	return track, true
}

// notLaunched writes the pre-launch response if date is before challenge #1.
func (a *api) notLaunched(w http.ResponseWriter, date time.Time) bool {
	if daily.Number(a.Config.Launch, date) >= 1 {
		return false
	}
	writeErrorBody(w, http.StatusNotFound, errorBody{
		Code: codeNotLaunched, Message: "the first daily challenge hasn't started yet",
		Details: map[string]any{
			"launch_date":       a.Config.Launch.Format(time.DateOnly),
			"starts_in_seconds": int(a.Config.Launch.Sub(a.now()).Seconds()),
		},
	})
	return true
}

type dayView struct {
	Date   string           `json:"date"`
	Number int              `json:"number"`
	Topics []game.TopicView `json:"topics"`
}

// GET /api/daily
func (a *api) getDaily(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	now := a.now()
	today := daily.DateOf(now)
	track, ok := a.trackParam(w, r)
	if !ok || a.notLaunched(w, today) {
		return
	}
	id, err := a.dailyID(ctx, today, track)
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

	tomorrow := today.AddDate(0, 0, 1)
	slugs, err := a.resolver.TopicsFor(ctx, tomorrow, track, func(id string) (string, bool) {
		c, err := a.challenge(ctx, id)
		return c.Topic, err == nil
	})
	if err != nil {
		a.internalError(w, r, err)
		return
	}
	next := dayView{Date: tomorrow.Format(time.DateOnly), Number: daily.Number(a.Config.Launch, tomorrow), Topics: []game.TopicView{}}
	for _, s := range slugs {
		t, _, err := a.topic(ctx, s)
		if err != nil {
			a.internalError(w, r, err)
			return
		}
		next.Topics = append(next.Topics, game.NewTopicView(t))
	}

	reset := daily.NextReset(now)
	body := map[string]any{
		"number":    daily.Number(a.Config.Launch, today),
		"date":      today.Format(time.DateOnly),
		"track":     track,
		"resets_at": reset.Format(time.RFC3339),
		"challenge": game.PublicView(c.Challenge, topic),
		"tomorrow":  next,
	}
	etagOf := maps.Clone(body)
	// server_time is kept for older clients; the web app now derives clock skew from the Date and
	// Age headers, which stay correct through CDN hits and 304 revalidations.
	body["server_time"] = now.Format(time.RFC3339)

	// CDN-friendly, and never served past the reset by any cache.
	dayCache(w, now, time.Minute, 5*time.Minute, 5*time.Minute)
	writeJSONETag(w, r, body, etagOf)
}

// GET /api/challenges/{id}
func (a *api) getChallenge(w http.ResponseWriter, r *http.Request) {
	c, ok := a.playable(w, r, chi.URLParam(r, "id"))
	if !ok {
		return
	}
	topic, _, err := a.topic(r.Context(), c.Topic)
	if err != nil {
		a.internalError(w, r, err)
		return
	}
	publicCache(w, time.Minute, time.Minute)
	writeJSON(w, http.StatusOK, map[string]any{"challenge": game.PublicView(c.Challenge, topic)})
}

// indexParam parses a 1-based path index in [1, n].
func indexParam(w http.ResponseWriter, r *http.Request, name string, n int) (int, bool) {
	v, err := strconv.Atoi(chi.URLParam(r, name))
	if err != nil || v < 1 || v > n {
		writeFieldErrors(w, map[string]string{name: fmt.Sprintf("must be an integer between 1 and %d", n)})
		return 0, false
	}
	return v, true
}

func requireFormat(w http.ResponseWriter, c store.StoredChallenge, format string) bool {
	if c.Format != format {
		writeError(w, http.StatusBadRequest, codeWrongFormat, fmt.Sprintf("this endpoint is for %s challenges; %s is a %s", format, c.ID, c.Format))
		return false
	}
	return true
}

// GET /api/challenges/{id}/hint/{n}
func (a *api) getHint(w http.ResponseWriter, r *http.Request) {
	c, ok := a.playable(w, r, chi.URLParam(r, "id"))
	if !ok || !requireFormat(w, c, content.FormatDesign) {
		return
	}
	n, ok := indexParam(w, r, "n", len(c.Hints))
	if !ok {
		return
	}
	publicCache(w, 5*time.Minute, 5*time.Minute)
	writeJSON(w, http.StatusOK, map[string]any{"n": n, "hint": c.Hints[n-1], "hint_count": len(c.Hints)})
}

// POST /api/challenges/{id}/reveal
func (a *api) postReveal(w http.ResponseWriter, r *http.Request) {
	c, ok := a.playable(w, r, chi.URLParam(r, "id"))
	if !ok || !requireFormat(w, c, content.FormatDesign) {
		return
	}
	var body struct{}
	if !decodeJSON(w, r, &body, true) {
		return
	}
	w.Header().Set(headerCacheControl, cacheNoStore)
	writeJSON(w, http.StatusOK, map[string]any{"reference_md": c.ReferenceMD, "key_points": c.KeyPoints})
}

// POST /api/challenges/{id}/quiz/{q}/answer
func (a *api) postAnswer(w http.ResponseWriter, r *http.Request) {
	c, ok := a.playable(w, r, chi.URLParam(r, "id"))
	if !ok || !requireFormat(w, c, content.FormatQuiz) {
		return
	}
	n, ok := indexParam(w, r, "q", len(c.Questions))
	if !ok {
		return
	}
	var body struct {
		Answer *string `json:"answer"`
	}
	if !decodeJSON(w, r, &body, false) {
		return
	}
	if body.Answer == nil {
		writeFieldErrors(w, map[string]string{"answer": `required (use "" for a timed-out question)`})
		return
	}
	if len(*body.Answer) > game.MaxAnswerLen {
		writeFieldErrors(w, map[string]string{"answer": fmt.Sprintf("at most %d characters", game.MaxAnswerLen)})
		return
	}
	q := c.Questions[n-1]
	w.Header().Set(headerCacheControl, cacheNoStore)
	writeJSON(w, http.StatusOK, map[string]any{
		"n":           n,
		"correct":     game.CheckAnswer(q, *body.Answer),
		"answer":      q.Answer,
		"explanation": q.Explanation,
	})
}

// practiceDay returns today's date after making sure today's daily is resolved, so the practice
// rule can see (and exclude) it.
func (a *api) practiceDay(ctx context.Context) (time.Time, error) {
	today := daily.DateOf(a.now())
	if daily.Number(a.Config.Launch, today) >= 1 {
		if _, err := a.dailyID(ctx, today, a.Config.DefaultTrack); err != nil && !errors.Is(err, daily.ErrNoChallenges) {
			return today, err
		}
	}
	return today, nil
}

// GET /api/practice/availability: how many challenges practice offers today per
// (topic, format, level), so the client can show counts on every filter and offer fallbacks
// without a request per combination. Contains no challenge ids.
func (a *api) getPracticeAvailability(w http.ResponseWriter, r *http.Request) {
	today, err := a.practiceDay(r.Context())
	if err != nil {
		a.internalError(w, r, err)
		return
	}
	combos, err := a.Store.PracticeAvailability(r.Context(), today)
	if err != nil {
		a.internalError(w, r, err)
		return
	}
	type combo struct {
		Topic  string `json:"topic"`
		Format string `json:"format"`
		Level  string `json:"level"`
		Count  int    `json:"count"`
	}
	out := make([]combo, 0, len(combos))
	for _, c := range combos {
		out = append(out, combo(c))
	}
	// Changes only at the daily reset and on deploys: a short shared cache, capped at the reset.
	dayCache(w, a.now(), 5*time.Minute, 5*time.Minute, time.Minute)
	writeJSON(w, http.StatusOK, map[string]any{"date": today.Format(time.DateOnly), "combos": out})
}

// GET /api/practice?topic=&format=&level=&exclude=id1,id2
func (a *api) getPractice(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	q := r.URL.Query()
	f := store.PracticeFilter{Topic: q.Get("topic"), Format: q.Get("format"), Level: q.Get("level")}
	fields := map[string]string{}
	if f.Topic != "" {
		if _, ok, err := a.topic(ctx, f.Topic); err != nil {
			a.internalError(w, r, err)
			return
		} else if !ok {
			fields["topic"] = "unknown topic"
		}
	}
	if f.Format != "" && !slices.Contains(content.Formats, f.Format) {
		fields["format"] = "must be design or quiz"
	}
	if f.Level != "" && !slices.Contains(content.Levels, f.Level) {
		fields["level"] = "must be junior, mid or senior"
	}
	if ex := q.Get("exclude"); ex != "" {
		f.Exclude = strings.Split(ex, ",")
		if len(f.Exclude) > 50 {
			fields["exclude"] = "at most 50 ids"
		}
		for _, id := range f.Exclude {
			if !game.ValidID(id) {
				fields["exclude"] = "comma-separated challenge ids"
			}
		}
	}
	if len(fields) > 0 {
		writeFieldErrors(w, fields)
		return
	}

	today, err := a.practiceDay(ctx)
	if err != nil {
		a.internalError(w, r, err)
		return
	}
	id, err := a.Store.RandomPractice(ctx, f, today)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, codeNotFound,
			"nothing to practise for those filters yet: challenges from daily topics unlock the day after they've been the daily")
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
	w.Header().Set(headerCacheControl, cacheNoStore)
	writeJSON(w, http.StatusOK, map[string]any{"challenge": game.PublicView(c.Challenge, topic)})
}

// POST /api/results
func (a *api) postResult(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if ok, retry := a.limits.ResultsByIP.Allow(clientIP(r, a.Config.ClientIPHeader)); !ok {
		tooMany(w, retry)
		return
	}
	var s game.Submission
	if !decodeJSON(w, r, &s, false) {
		return
	}
	if fe := game.ValidateEnvelope(&s, a.Config.DefaultTrack); fe != nil {
		writeFieldErrors(w, fe)
		return
	}
	if ok, retry := a.limits.ResultsByDevice.Allow(strings.ToLower(s.DeviceID)); !ok {
		tooMany(w, retry)
		return
	}
	c, ok := a.playable(w, r, s.ChallengeID)
	if !ok {
		return
	}

	now := a.now()
	date := daily.DateOf(now)
	number := 0
	if s.Mode == game.ModeDaily {
		known, err := a.knownTrack(ctx, s.Track)
		if err != nil {
			a.internalError(w, r, err)
			return
		}
		if !known {
			writeFieldErrors(w, map[string]string{"track": "unknown track"})
			return
		}
		date, ok = a.dailyDateFor(w, r, s.ChallengeID, s.Track, now)
		if !ok {
			return
		}
		number = daily.Number(a.Config.Launch, date)
	}

	scored, fe := game.Score(ctx, c.Challenge, s, a.Grader)
	if fe != nil {
		writeFieldErrors(w, fe)
		return
	}
	track := ""
	if s.Mode == game.ModeDaily {
		track = s.Track
	}
	id, err := a.Store.InsertResult(ctx, store.Result{
		DeviceID: strings.ToLower(s.DeviceID), ChallengeID: c.ID, Date: date, Track: track, Mode: s.Mode,
		Format: c.Format, TimeSeconds: s.TimeSeconds, HintsUsed: scored.Hints,
		Score: scored.Score, MaxScore: scored.MaxScore, Detail: scored.Detail,
	})
	if errors.Is(err, store.ErrAlreadyPlayed) {
		writeError(w, http.StatusConflict, codeAlreadyPlayed, "this device already submitted today's daily")
		return
	}
	if err != nil {
		a.internalError(w, r, err)
		return
	}
	resp := map[string]any{
		"id": id, "mode": s.Mode, "date": date.Format(time.DateOnly),
		"score": scored.Score, "max_score": scored.MaxScore, "hints_used": scored.Hints,
		"time_seconds": s.TimeSeconds,
	}
	if s.Mode == game.ModeDaily {
		resp["number"], resp["track"] = number, track
	}
	if c.Format == content.FormatQuiz {
		resp["correct"] = scored.Detail["correct"]
	}
	w.Header().Set(headerCacheControl, cacheNoStore)
	writeJSON(w, http.StatusCreated, resp)
}

// dailyDateFor returns which daily date a submission counts for: today, or — within the grace
// window just after the reset — yesterday, for players who started before midnight.
func (a *api) dailyDateFor(w http.ResponseWriter, r *http.Request, challengeID, track string, now time.Time) (time.Time, bool) {
	today := daily.DateOf(now)
	candidates := []time.Time{today}
	if now.Sub(today) < a.Config.LateSubmitGrace {
		candidates = append(candidates, today.AddDate(0, 0, -1))
	}
	for _, d := range candidates {
		if daily.Number(a.Config.Launch, d) < 1 {
			continue
		}
		id, err := a.dailyID(r.Context(), d, track)
		if err != nil && !errors.Is(err, daily.ErrNoChallenges) {
			a.internalError(w, r, err)
			return time.Time{}, false
		}
		if id == challengeID {
			return d, true
		}
	}
	writeFieldErrors(w, map[string]string{"challenge_id": "is not the current daily challenge (submit it with mode \"practice\")"})
	return time.Time{}, false
}

// GET /api/daily/stats?date=&track=&score=&time=
func (a *api) getDailyStats(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	q := r.URL.Query()
	today := daily.DateOf(a.now())
	track, ok := a.trackParam(w, r)
	if !ok {
		return
	}
	date := today
	if v := q.Get("date"); v != "" {
		d, err := time.Parse(time.DateOnly, v)
		if err != nil || d.After(today) || daily.Number(a.Config.Launch, d) < 1 {
			writeFieldErrors(w, map[string]string{"date": fmt.Sprintf("must be YYYY-MM-DD between %s and today", a.Config.Launch.Format(time.DateOnly))})
			return
		}
		date = d
	}
	if a.notLaunched(w, date) {
		return
	}

	var id string
	var err error
	if date.Equal(today) {
		id, err = a.dailyID(ctx, date, track)
	} else {
		var found bool
		id, found, err = a.Store.ScheduledChallenge(ctx, date, track)
		if err == nil && !found {
			writeError(w, http.StatusNotFound, codeNotFound, "no daily challenge was played on that date")
			return
		}
	}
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
	maxScore := game.MaxScore(c.Challenge)

	// Optional percentile query: both score and time, or neither.
	scoreStr, timeStr := q.Get("score"), q.Get("time")
	var score, secs int
	wantPct := scoreStr != "" || timeStr != ""
	if wantPct {
		fields := map[string]string{}
		var e1, e2 error
		score, e1 = strconv.Atoi(scoreStr)
		secs, e2 = strconv.Atoi(timeStr)
		if e1 != nil || score < 0 || score > maxScore {
			fields["score"] = fmt.Sprintf("must be an integer between 0 and %d (with time)", maxScore)
		}
		if e2 != nil || secs < 1 || secs > game.MaxTimeSeconds {
			fields["time"] = fmt.Sprintf("must be seconds between 1 and %d (with score)", game.MaxTimeSeconds)
		}
		if len(fields) > 0 {
			writeFieldErrors(w, fields)
			return
		}
	}

	key := date.Format(time.DateOnly) + "/" + track
	sum, err := a.summaries.load(key, a.now(), func() (stats.Summary, error) {
		rows, err := a.Store.DailyResultRows(ctx, date, track, id)
		if err != nil {
			return stats.Summary{}, err
		}
		return stats.Aggregate(rows, maxScore, game.MaxHints), nil
	})
	if err != nil {
		a.internalError(w, r, err)
		return
	}

	var pct any
	if wantPct {
		if v, ok := sum.BetterThan(score, secs); ok {
			pct = map[string]any{"score": score, "time_seconds": secs, "better_than": v}
		}
	}
	ttl := 30 * time.Second
	if !date.Equal(today) {
		ttl = 10 * time.Minute // past days change rarely (only late grace-window submissions)
	}
	publicCache(w, ttl, ttl)
	writeJSON(w, http.StatusOK, map[string]any{
		"date":         date.Format(time.DateOnly),
		"number":       daily.Number(a.Config.Launch, date),
		"track":        track,
		"challenge_id": id,
		"format":       c.Format,
		"stats":        sum,
		"percentile":   pct,
	})
}
