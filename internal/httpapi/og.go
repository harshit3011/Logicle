package httpapi

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/harshit3011/logicle/internal/daily"
	"github.com/harshit3011/logicle/internal/og"
)

// GET /og/daily.png — social preview for today's daily (or a teaser before launch).
// Only shows what the daily page shows before playing (title, topic, format, level).
func (a *api) getDailyImage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	now := a.now()
	today := daily.DateOf(now)
	track, ok := a.trackParam(w, r)
	if !ok {
		return
	}
	renderer, err := a.ogRenderer()
	if err != nil {
		a.internalError(w, r, err)
		return
	}
	untilReset := daily.NextReset(now).Sub(now).Truncate(time.Second)
	site := siteHost(a.Config.SiteURL)

	key := today.Format(time.DateOnly) + "/" + track
	img, err := a.ogImages.load(key, now, func() ([]byte, error) {
		if daily.Number(a.Config.Launch, today) < 1 {
			return renderer.PreLaunch(a.Config.Brand, site, a.Config.Launch)
		}
		id, err := a.dailyID(ctx, today, track)
		if err != nil {
			return nil, err
		}
		c, err := a.challenge(ctx, id)
		if err != nil {
			return nil, err
		}
		t, _, err := a.topic(ctx, c.Topic)
		if err != nil {
			return nil, err
		}
		return renderer.Daily(og.Card{
			Brand: a.Config.Brand, Site: site, Number: daily.Number(a.Config.Launch, today), Date: today,
			Title: c.Title, Topic: og.Topic{Name: t.Name, Emoji: t.Emoji, Color: t.Color},
			Format: c.Format, Level: c.Level,
		})
	})
	if errors.Is(err, daily.ErrNoChallenges) {
		writeError(w, http.StatusServiceUnavailable, codeNoChallenges, "no challenges have been seeded yet")
		return
	}
	if err != nil {
		a.internalError(w, r, err)
		return
	}
	// Crawlers cache aggressively; never let a cached card outlive the day.
	publicCache(w, min(time.Hour, untilReset), min(time.Hour, untilReset))
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Content-Length", strconv.Itoa(len(img)))
	_, _ = w.Write(img)
}

// siteHost turns "https://logicle.example.com/" into "logicle.example.com".
func siteHost(siteURL string) string {
	if u, err := url.Parse(siteURL); err == nil && u.Host != "" {
		return u.Host
	}
	return siteURL
}
