// Package httpapi is the JSON HTTP API.
package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/harshit3011/logicle/internal/clock"
	"github.com/harshit3011/logicle/internal/content"
	"github.com/harshit3011/logicle/internal/daily"
	"github.com/harshit3011/logicle/internal/game"
	"github.com/harshit3011/logicle/internal/og"
	"github.com/harshit3011/logicle/internal/ratelimit"
	"github.com/harshit3011/logicle/internal/stats"
	"github.com/harshit3011/logicle/internal/store"
	"github.com/harshit3011/logicle/internal/webui"
)

// Config is the API's runtime configuration.
type Config struct {
	DefaultTrack   string
	Launch         time.Time // date of challenge #1 (UTC midnight)
	ClientIPHeader string    // trusted proxy header for the client IP; "" = use the socket address
	// WidgetOrigins may read GET /api/today cross-origin. Every other route is same-origin only.
	WidgetOrigins []string
	// LateSubmitGrace lets a daily started before 00:00 UTC still be submitted for its own day.
	LateSubmitGrace time.Duration
	Brand           string // app name drawn on preview images
	AppURL          string // public site URL (no trailing slash): preview images, widget links
	HSTS            bool   // send Strict-Transport-Security (the site is served over HTTPS)
	CSP             string // Content-Security-Policy; empty = the default policy
	// Static serves the embedded web app for every path that isn't /api, /og or /healthz.
	// nil = API only (tests, and `go run` builds without the embedweb tag).
	Static http.Handler
	// Version is the build's git SHA, reported by /healthz so deploys can be verified.
	Version string
	// RequestTimeout bounds each /api and /og request's context (default 10s).
	RequestTimeout time.Duration
}

// Deps are the API's collaborators.
type Deps struct {
	Log    *slog.Logger
	Store  *store.Store
	Clock  clock.Clock
	Grader game.DesignGrader // nil = self-assessed
	Config Config
}

// RateLimits groups the limiters so tests can tighten them.
type RateLimits struct {
	PerIP           *ratelimit.Limiter // every /api request
	Interactions    *ratelimit.Limiter // hint / reveal / answer, per IP
	ResultsByDevice *ratelimit.Limiter
	ResultsByIP     *ratelimit.Limiter
	Widget          *ratelimit.Limiter // GET /api/today, per IP; mostly served by the CDN
}

// DefaultRateLimits are generous for humans and tight for scripts. A full play is ~10 requests.
func DefaultRateLimits(c clock.Clock) RateLimits {
	return RateLimits{
		PerIP:           ratelimit.New(240, 120, c),
		Interactions:    ratelimit.New(60, 40, c),
		ResultsByDevice: ratelimit.New(6, 5, c),
		ResultsByIP:     ratelimit.New(30, 20, c),
		// Generous: behind a CDN only cache misses reach us, but a shared office or campus NAT
		// can still put many widget viewers behind one IP.
		Widget: ratelimit.New(600, 300, c),
	}
}

type api struct {
	Deps
	limits   RateLimits
	resolver daily.Resolver

	topics     *ttlCache[struct{}, []content.Topic]
	tracks     *ttlCache[struct{}, []string]
	challenges *ttlCache[string, store.StoredChallenge]
	playableC  *ttlCache[string, bool]   // "id/date" → passes the spoiler rule
	dailyIDs   *ttlCache[string, string] // "date/track" → challenge id
	summaries  *ttlCache[string, stats.Summary]
	ogImages   *ttlCache[string, []byte] // "date/track" → PNG
	ogRenderer func() (*og.Renderer, error)
}

// NewRouter builds the root handler. limits may be nil for defaults.
func NewRouter(d Deps, limits *RateLimits) http.Handler {
	if d.Clock == nil {
		d.Clock = clock.Real{}
	}
	if d.Grader == nil {
		d.Grader = game.SelfAssessed{}
	}
	if d.Config.DefaultTrack == "" {
		d.Config.DefaultTrack = content.DefaultTrack
	}
	if limits == nil {
		l := DefaultRateLimits(d.Clock)
		limits = &l
	}
	a := &api{
		Deps:       d,
		limits:     *limits,
		resolver:   daily.Resolver{Repo: d.Store},
		topics:     newTTL[struct{}, []content.Topic](time.Minute),
		tracks:     newTTL[struct{}, []string](time.Minute),
		challenges: newTTL[string, store.StoredChallenge](time.Minute),
		playableC:  newTTL[string, bool](time.Minute),
		dailyIDs:   newTTL[string, string](time.Minute),
		summaries:  newTTL[string, stats.Summary](30 * time.Second),
		ogImages:   newTTL[string, []byte](10 * time.Minute),
		ogRenderer: sync.OnceValues(og.New),
	}
	if a.Config.Brand == "" {
		a.Config.Brand = "Logicle"
	}
	if a.Config.CSP == "" {
		a.Config.CSP = webui.CSP(nil)
	}
	if a.Config.RequestTimeout == 0 {
		a.Config.RequestTimeout = 10 * time.Second
	}
	ipHeader := d.Config.ClientIPHeader

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(requestLogger(d.Log))
	r.Use(recoverer(d.Log))
	r.Use(securityHeaders(a.Config.CSP, a.Config.HSTS))
	// gzip text responses (HTML, JS, CSS, JSON, SVG). PNGs are already compressed.
	r.Use(middleware.Compress(5, "text/html", "text/css", "text/plain", "text/javascript",
		"application/javascript", "application/json", "image/svg+xml"))
	notFound := func(w http.ResponseWriter, r *http.Request) {
		if a.Config.Static != nil && !isAPIPath(r.URL.Path) {
			a.Config.Static.ServeHTTP(w, r) // the SPA, with index.html for client routes
			return
		}
		writeError(w, http.StatusNotFound, codeNotFound, "no such endpoint")
	}
	r.NotFound(notFound)
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		if a.Config.Static != nil && !isAPIPath(r.URL.Path) {
			a.Config.Static.ServeHTTP(w, r)
			return
		}
		writeError(w, http.StatusMethodNotAllowed, codeMethod, "method not allowed")
	})

	r.Get("/healthz", a.health)
	r.With(middleware.Timeout(a.Config.RequestTimeout), limitByIP(a.limits.PerIP, ipHeader)).
		Get("/og/daily.png", a.getDailyImage)
	r.Route("/api", func(r chi.Router) {
		r.Use(middleware.Timeout(a.Config.RequestTimeout))

		// Public widget endpoint: the only route with CORS. CORS runs before the limiter so a
		// 429 is still readable by the widget.
		r.Group(func(r chi.Router) {
			r.Use(widgetCORS(a.Config.WidgetOrigins), limitByIP(a.limits.Widget, ipHeader))
			r.Get("/today", a.getToday)
			r.Options("/today", func(http.ResponseWriter, *http.Request) {}) // answered by widgetCORS
		})

		r.Group(func(r chi.Router) {
			r.Use(limitByIP(a.limits.PerIP, ipHeader))
			r.Get("/topics", a.getTopics)
			r.Get("/daily", a.getDaily)
			r.Get("/daily/stats", a.getDailyStats)
			r.Get("/practice", a.getPractice)
			r.Get("/practice/availability", a.getPracticeAvailability)
			r.Get("/challenges/{id}", a.getChallenge)
			r.Group(func(r chi.Router) {
				r.Use(limitByIP(a.limits.Interactions, ipHeader))
				r.Get("/challenges/{id}/hint/{n}", a.getHint)
				r.Post("/challenges/{id}/reveal", a.postReveal)
				r.Post("/challenges/{id}/quiz/{q}/answer", a.postAnswer)
			})
			r.Post("/results", a.postResult)
			// Seams for later: /auth/github/* (accounts), /challenges/{id}/grade (AI grading).
		})
	})
	return r
}

// isAPIPath reports whether path belongs to the API, which never falls back to the SPA: an
// unknown API path is a JSON 404, not index.html.
func isAPIPath(path string) bool {
	for _, p := range []string{"/api", "/og", "/healthz"} {
		if path == p || strings.HasPrefix(path, p+"/") {
			return true
		}
	}
	return false
}

func (a *api) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	w.Header().Set(headerCacheControl, cacheNoStore)
	if err := a.Store.Ping(ctx); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "db unavailable", "version": a.Config.Version})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "version": a.Config.Version})
}

// internalError logs err and writes a generic 500.
func (a *api) internalError(w http.ResponseWriter, r *http.Request, err error) {
	a.Log.Error("request failed", "err", err, "path", r.URL.Path, "req_id", middleware.GetReqID(r.Context()))
	writeError(w, http.StatusInternalServerError, codeInternal, "internal error")
}

// ---- cached lookups ----

func (a *api) now() time.Time { return a.Clock.Now().UTC() }

func (a *api) listTopics(ctx context.Context) ([]content.Topic, error) {
	return a.topics.load(struct{}{}, a.now(), func() ([]content.Topic, error) { return a.Store.ListTopics(ctx) })
}

func (a *api) topic(ctx context.Context, slug string) (content.Topic, bool, error) {
	ts, err := a.listTopics(ctx)
	if err != nil {
		return content.Topic{}, false, err
	}
	i := slices.IndexFunc(ts, func(t content.Topic) bool { return t.Slug == slug })
	if i < 0 {
		return content.Topic{Slug: slug, Name: slug, Emoji: "❔", Color: "#7d8590"}, false, nil
	}
	return ts[i], true, nil
}

func (a *api) knownTrack(ctx context.Context, track string) (bool, error) {
	ts, err := a.tracks.load(struct{}{}, a.now(), func() ([]string, error) { return a.Store.Tracks(ctx) })
	return slices.Contains(ts, track), err
}

func (a *api) challenge(ctx context.Context, id string) (store.StoredChallenge, error) {
	return a.challenges.load(id, a.now(), func() (store.StoredChallenge, error) { return a.Store.GetChallenge(ctx, id) })
}

func (a *api) dailyID(ctx context.Context, date time.Time, track string) (string, error) {
	key := date.Format(time.DateOnly) + "/" + track
	return a.dailyIDs.load(key, a.now(), func() (string, error) { return a.resolver.Resolve(ctx, date, track) })
}

// playable loads a challenge that a client may interact with: it must exist and be today's
// daily or pass the practice rule (see store.IsPlayable). Missing and hidden challenges both
// 404, so a guessed id leaks nothing about future dailies.
// It writes the error response and returns ok=false on failure.
func (a *api) playable(w http.ResponseWriter, r *http.Request, id string) (store.StoredChallenge, bool) {
	if !game.ValidID(id) {
		writeError(w, http.StatusNotFound, codeNotFound, "challenge not found")
		return store.StoredChallenge{}, false
	}
	ctx := r.Context()
	c, err := a.challenge(ctx, id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, codeNotFound, "challenge not found")
		return c, false
	}
	if err != nil {
		a.internalError(w, r, err)
		return c, false
	}
	today := daily.DateOf(a.now())
	ok, err := a.playableC.load(id+"/"+today.Format(time.DateOnly), a.now(), func() (bool, error) {
		return a.Store.IsPlayable(ctx, id, today)
	})
	if err != nil {
		a.internalError(w, r, err)
		return c, false
	}
	if !ok {
		writeError(w, http.StatusNotFound, codeNotFound, "challenge not found")
		return c, false
	}
	return c, true
}
