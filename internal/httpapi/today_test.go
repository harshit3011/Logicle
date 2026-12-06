package httpapi

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http/httptest"
	"slices"
	"sort"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/harshit3011/logicle/internal/content"
	"github.com/harshit3011/logicle/internal/webui"
)

const (
	widgetOrigin = "https://www.vidya-bodha.com"
	evilOrigin   = "https://evil.example"
)

// The exact v1 contract: these keys, no more.
var todayKeys = []string{"date", "difficulty", "id", "number", "playUrl", "resetsAt", "title", "topic", "version"}

func TestTodayContract(t *testing.T) {
	e := setup(t, time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC), nil) // Monday, #3
	r := e.do("GET", "/api/today", "")
	expect(t, r, 200, "today")

	keys := make([]string, 0, len(r.body))
	for k := range r.body {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	if !slices.Equal(keys, todayKeys) {
		t.Fatalf("keys = %v, want exactly %v", keys, todayKeys)
	}
	c := e.challenge(r.body["id"].(string))
	want := map[string]any{
		"version": 1.0, "date": "2026-12-07", "number": 3.0, "title": c.Title, "topic": "System Design",
		"playUrl":  "https://logicle.example.com/?utm_source=vidya-bodha&utm_medium=widget&utm_campaign=qotd",
		"resetsAt": "2026-12-08T00:00:00Z",
	}
	for k, v := range want {
		if r.body[k] != v {
			t.Errorf("%s = %v, want %v", k, r.body[k], v)
		}
	}
	if d := r.body["difficulty"]; difficulty[c.Level] != d || !slices.Contains([]any{"easy", "medium", "hard"}, d) {
		t.Errorf("difficulty = %v for level %s", d, c.Level)
	}
	// Same pick as the daily page.
	if d := e.do("GET", "/api/daily", ""); d.body["challenge"].(map[string]any)["id"] != r.body["id"] {
		t.Fatal("/api/today and /api/daily disagree")
	}
}

// TestTodayNeverLeaksAnswers marshals the widget response for every day of a week (both formats,
// every rotation topic) and fails if any answer-related field or value appears.
func TestTodayNeverLeaksAnswers(t *testing.T) {
	e := setup(t, time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC), nil)
	forbiddenKeys := []string{"answer", "accept", "option", "hint", "explanation", "key_point", "keypoint",
		"reference", "solution", "question", "prompt", "correct"}
	formats := map[string]bool{}

	for day := range 7 {
		e.clk.Set(time.Date(2026, 12, 7+day, 10, 0, 0, 0, time.UTC))
		r := e.do("GET", "/api/today", "")
		expect(t, r, 200, "today")

		// Field names: walk the whole JSON document.
		var doc any
		if err := json.Unmarshal([]byte(r.raw), &doc); err != nil {
			t.Fatal(err)
		}
		walkKeys(doc, func(k string) {
			lk := strings.ToLower(k)
			for _, f := range forbiddenKeys {
				if strings.Contains(lk, f) {
					t.Fatalf("day %d: response has answer-related field %q: %s", day, k, r.raw)
				}
			}
		})

		// Values: nothing secret from the served challenge may appear anywhere in the body.
		c := e.challenge(r.body["id"].(string))
		formats[c.Format] = true
		for _, secret := range secretsOf(c) {
			if len(secret) < 4 || strings.Contains(c.Title, secret) {
				continue // too short to be meaningful, or already public in the title
			}
			if strings.Contains(r.raw, jsonText(secret)) {
				t.Fatalf("day %d: %s leaks %q:\n%s", day, c.ID, secret, r.raw)
			}
		}
	}
	if !formats[content.FormatDesign] || !formats[content.FormatQuiz] {
		t.Fatalf("the week should cover both formats, got %v", formats)
	}
}

func walkKeys(v any, f func(string)) {
	switch x := v.(type) {
	case map[string]any:
		for k, vv := range x {
			f(k)
			walkKeys(vv, f)
		}
	case []any:
		for _, vv := range x {
			walkKeys(vv, f)
		}
	}
}

// secretsOf lists everything about c that only a player who has played should see.
func secretsOf(c content.Challenge) []string {
	out := append([]string{}, c.Hints...)
	out = append(out, c.KeyPoints...)
	if c.ReferenceMD != "" {
		out = append(out, c.ReferenceMD[:min(40, len(c.ReferenceMD))])
	}
	if c.PromptMD != "" {
		out = append(out, c.PromptMD[:min(40, len(c.PromptMD))])
	}
	for _, q := range c.Questions {
		out = append(out, q.Prompt, q.Answer, q.Explanation)
		out = append(out, q.Accept...)
		out = append(out, q.Options...)
	}
	return out
}

// jsonText is s as it appears inside a JSON string (quotes and escapes, without the outer quotes).
func jsonText(s string) string {
	b, _ := json.Marshal(s)
	return strings.Trim(string(b), `"`)
}

func TestTodayCORS(t *testing.T) {
	e := setup(t, time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC), nil)

	r := e.do("GET", "/api/today", "", "Origin", widgetOrigin)
	expect(t, r, 200, "allowed origin")
	if r.hdr.Get("Access-Control-Allow-Origin") != widgetOrigin {
		t.Fatalf("ACAO = %q, want the echoed origin", r.hdr.Get("Access-Control-Allow-Origin"))
	}
	if !slices.Contains(r.hdr.Values("Vary"), "Origin") {
		t.Fatalf("missing Vary: Origin: %v", r.hdr)
	}

	r = e.do("GET", "/api/today", "", "Origin", evilOrigin)
	expect(t, r, 200, "disallowed origin still gets the (public) body")
	if r.hdr.Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("disallowed origin got ACAO %q", r.hdr.Get("Access-Control-Allow-Origin"))
	}
	if !slices.Contains(r.hdr.Values("Vary"), "Origin") {
		t.Fatal("Vary: Origin must be sent for every origin, so caches don't mix them")
	}

	r = e.do("OPTIONS", "/api/today", "", "Origin", widgetOrigin, "Access-Control-Request-Method", "GET")
	expect(t, r, 204, "preflight")
	if r.hdr.Get("Access-Control-Allow-Origin") != widgetOrigin || !strings.Contains(r.hdr.Get("Access-Control-Allow-Methods"), "GET") {
		t.Fatalf("preflight headers: %v", r.hdr)
	}
	r = e.do("OPTIONS", "/api/today", "", "Origin", evilOrigin, "Access-Control-Request-Method", "GET")
	if r.hdr.Get("Access-Control-Allow-Origin") != "" || r.hdr.Get("Access-Control-Allow-Methods") != "" {
		t.Fatalf("disallowed preflight got CORS headers: %v", r.hdr)
	}
	for _, h := range r.hdr.Values("Access-Control-Allow-Origin") {
		if h == "*" {
			t.Fatal("never *")
		}
	}
}

func TestTodayCachingAndETag(t *testing.T) {
	e := setup(t, time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC), nil)
	r := e.do("GET", "/api/today", "")
	if cc := r.hdr.Get("Cache-Control"); cc != "public, max-age=60, s-maxage=300, stale-while-revalidate=300" {
		t.Fatalf("Cache-Control = %q", cc)
	}
	etag := r.hdr.Get("ETag")
	if !strings.HasPrefix(etag, `W/"`) {
		t.Fatalf("want a weak ETag, got %q", etag)
	}
	nm := e.do("GET", "/api/today", "", "If-None-Match", etag)
	expect(t, nm, 304, "revalidation")
	if nm.raw != "" {
		t.Fatalf("304 must have no body, got %q", nm.raw)
	}

	// Near midnight every lifetime shrinks so nothing outlives the day: 4 minutes left.
	e.clk.Set(time.Date(2026, 12, 7, 23, 56, 0, 0, time.UTC))
	if cc := e.do("GET", "/api/today", "").hdr.Get("Cache-Control"); cc != "public, max-age=60, s-maxage=240" {
		t.Fatalf("near reset Cache-Control = %q", cc)
	}
	// 6 minutes left: s-maxage 300 leaves 60s of stale-while-revalidate.
	e.clk.Set(time.Date(2026, 12, 7, 23, 54, 0, 0, time.UTC))
	if cc := e.do("GET", "/api/today", "").hdr.Get("Cache-Control"); cc != "public, max-age=60, s-maxage=300, stale-while-revalidate=60" {
		t.Fatalf("Cache-Control = %q", cc)
	}

	// A new day is a new ETag.
	e.clk.Set(time.Date(2026, 12, 8, 0, 0, 1, 0, time.UTC))
	if e.do("GET", "/api/today", "", "If-None-Match", etag).code != 200 {
		t.Fatal("yesterday's ETag must not match")
	}
}

func TestDailyETagIgnoresServerTime(t *testing.T) {
	e := setup(t, time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC), nil)
	first := e.do("GET", "/api/daily", "")
	e.clk.Advance(30 * time.Second) // server_time changes, the daily doesn't
	r := e.do("GET", "/api/daily", "", "If-None-Match", first.hdr.Get("ETag"))
	expect(t, r, 304, "daily revalidation")
}

func TestTodayPreLaunch(t *testing.T) {
	e := setup(t, time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC), nil)
	r := e.do("GET", "/api/today", "", "Origin", widgetOrigin)
	expect(t, r, 404, "pre-launch")
	if r.errCode() != "not_launched" || r.hdr.Get("Access-Control-Allow-Origin") != widgetOrigin {
		t.Fatalf("pre-launch error must be readable by the widget: %v %s", r.hdr, r.raw)
	}
}

func TestTodayHasItsOwnGenerousLimit(t *testing.T) {
	now := time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)
	limits := DefaultRateLimits(nil)
	e := setup(t, now, &limits)
	// More widget hits than the general per-IP burst allows: they use their own bucket.
	for i := range 150 {
		if r := e.do("GET", "/api/today", ""); r.code != 200 {
			t.Fatalf("request %d: %d", i, r.code)
		}
	}
	expect(t, e.do("GET", "/api/topics", ""), 200, "the general bucket is untouched")
}

func TestStaticFallbackAndHeaders(t *testing.T) {
	ui, err := webui.New(fstest.MapFS{"index.html": {Data: []byte(`<html><script>x()</script><div id="root"></div></html>`)}},
		"https://logicle.example.com")
	if err != nil {
		t.Fatal(err)
	}
	h := NewRouter(Deps{Log: quietLog(), Config: Config{Static: ui, CSP: ui.CSP(), HSTS: true, AppURL: "https://logicle.example.com"}}, nil)
	do := func(method, path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(method, path, nil)
		req.Header.Set("Accept-Encoding", "gzip")
		h.ServeHTTP(rec, req)
		return rec
	}
	for _, p := range []string{"/", "/practice", "/profile"} {
		rec := do("GET", p)
		if rec.Code != 200 || rec.Header().Get("Content-Type") != "text/html; charset=utf-8" {
			t.Fatalf("%s: %d %s", p, rec.Code, rec.Header().Get("Content-Type"))
		}
		if rec.Header().Get("Content-Encoding") != "gzip" {
			t.Errorf("%s: HTML should be gzipped", p)
		}
	}
	// API paths never fall back to the SPA.
	for _, p := range []string{"/api/nope", "/og/nope.png", "/api"} {
		rec := do("GET", p)
		if rec.Code != 404 || !strings.Contains(rec.Header().Get("Content-Type"), "application/json") {
			t.Fatalf("%s: %d %s, want a JSON 404", p, rec.Code, rec.Header().Get("Content-Type"))
		}
	}
	rec := do("GET", "/")
	for k, want := range map[string]string{
		"X-Content-Type-Options":    "nosniff",
		"X-Frame-Options":           "DENY",
		"Referrer-Policy":           "strict-origin-when-cross-origin",
		"Strict-Transport-Security": "max-age=63072000",
	} {
		if got := rec.Header().Get(k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
	if csp := rec.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "'sha256-") || strings.Contains(csp, "script-src 'self' 'unsafe-inline'") {
		t.Errorf("CSP = %q", csp)
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Error("the SPA must not send CORS headers")
	}
}

func quietLog() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

// LAUNCH_DATE is the public launch day: the first puzzle anyone can see is #1, and until then
// every public surface shows the pre-launch state.
func TestLaunchDayIsPuzzleOne(t *testing.T) {
	e := setup(t, launch.Add(-time.Second), nil) // 23:59:59 UTC the evening before
	for _, p := range []string{"/api/daily", "/api/today"} {
		r := e.do("GET", p, "")
		if r.code != 404 || r.errCode() != "not_launched" {
			t.Fatalf("%s before launch: %d %s", p, r.code, r.raw)
		}
		details, _ := r.body["error"].(map[string]any)["details"].(map[string]any)
		if details["launch_date"] != "2026-12-05" || details["starts_in_seconds"].(float64) != 1 {
			t.Fatalf("%s countdown details: %v", p, details)
		}
	}

	e.clk.Set(launch) // 00:00:00 UTC on launch day
	for _, p := range []string{"/api/daily", "/api/today"} {
		r := e.do("GET", p, "")
		expect(t, r, 200, p+" on launch day")
		if r.body["number"].(float64) != 1 || r.body["date"] != "2026-12-05" {
			t.Fatalf("%s on launch day: number=%v date=%v, want #1 on 2026-12-05", p, r.body["number"], r.body["date"])
		}
	}
	if r := e.do("GET", "/api/daily", ""); r.body["tomorrow"].(map[string]any)["number"].(float64) != 2 {
		t.Fatalf("tomorrow should be #2: %v", r.body["tomorrow"])
	}
}
