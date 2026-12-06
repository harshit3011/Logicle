package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/harshit3011/logicle/internal/clock"
	"github.com/harshit3011/logicle/internal/content"
	"github.com/harshit3011/logicle/internal/ratelimit"
	"github.com/harshit3011/logicle/internal/store"
	"github.com/harshit3011/logicle/migrations"
)

var launch = time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC)

const (
	dev1 = "11111111-1111-4111-8111-111111111111"
	dev2 = "22222222-2222-4222-8222-222222222222"
	dev3 = "33333333-3333-4333-8333-333333333333"
)

type env struct {
	t      *testing.T
	h      http.Handler
	clk    *clock.Fake
	bundle *content.Bundle
	st     *store.Store
}

// pastDaily records id as the daily on date (before "today"), which makes it practiceable.
func (e *env) pastDaily(id, date string) {
	e.t.Helper()
	if _, err := e.st.Pool.Exec(context.Background(),
		`INSERT INTO daily_schedule (date, track, challenge_id, source) VALUES ($1::date, 'mix', $2, 'manual')`, date, id); err != nil {
		e.t.Fatal(err)
	}
}

// setup migrates a fresh TEST_DATABASE_URL and seeds the repo content, plus an override pinning
// frontend-002 to Tuesday 2026-12-08. Skips when TEST_DATABASE_URL is unset.
func setup(t *testing.T, now time.Time, limits *RateLimits) *env {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping API integration test")
	}
	ctx := context.Background()
	st, err := store.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	if _, err := st.Pool.Exec(ctx, `DROP TABLE IF EXISTS results, daily_schedule, weekday_rotation, challenges, topics, schema_migrations CASCADE`); err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	if _, err := st.Migrate(ctx, migrations.FS, log); err != nil {
		t.Fatal(err)
	}
	b, err := content.LoadBundle(os.DirFS("../../config"), os.DirFS("../../content"))
	if err != nil {
		t.Fatal(err)
	}
	b.Schedule = []content.ScheduleEntry{{Date: "2026-12-08", Track: "mix", ChallengeID: "frontend-002"}}
	if _, err := st.Sync(ctx, b, launch); err != nil {
		t.Fatal(err)
	}
	clk := clock.NewFake(now)
	h := NewRouter(Deps{
		Log: log, Store: st, Clock: clk,
		Config: Config{
			DefaultTrack: "mix", Launch: launch, LateSubmitGrace: 2 * time.Hour,
			AppURL:        "https://logicle.example.com",
			WidgetOrigins: []string{"https://vidya-bodha.com", "https://www.vidya-bodha.com"},
		},
	}, limits)
	return &env{t: t, h: h, clk: clk, bundle: b, st: st}
}

type resp struct {
	code int
	hdr  http.Header
	body map[string]any
	raw  string
}

func (e *env) do(method, path, body string, hdr ...string) resp {
	e.t.Helper()
	var rd io.Reader
	if body != "" {
		rd = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, rd)
	req.RemoteAddr = "203.0.113.7:5555"
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for i := 0; i+1 < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	r := resp{code: rec.Code, hdr: rec.Header(), raw: rec.Body.String()}
	_ = json.Unmarshal(rec.Body.Bytes(), &r.body)
	return r
}

func (r resp) errCode() string {
	if e, ok := r.body["error"].(map[string]any); ok {
		s, _ := e["code"].(string)
		return s
	}
	return ""
}

func (r resp) field(name string) string {
	e, _ := r.body["error"].(map[string]any)
	f, _ := e["fields"].(map[string]any)
	s, _ := f[name].(string)
	return s
}

func (e *env) challenge(id string) content.Challenge {
	for _, c := range e.bundle.Challenges {
		if c.ID == id {
			return c
		}
	}
	e.t.Fatalf("no challenge %s", id)
	return content.Challenge{}
}

func expect(t *testing.T, r resp, code int, what string) {
	t.Helper()
	if r.code != code {
		t.Fatalf("%s: status %d, want %d; body: %s", what, r.code, code, r.raw)
	}
}

func TestDailyDesignFlow(t *testing.T) {
	e := setup(t, time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC), nil) // Monday, #3

	r := e.do("GET", "/api/topics", "")
	expect(t, r, 200, "topics")
	if n := len(r.body["topics"].([]any)); n != 10 {
		t.Fatalf("want 10 topics, got %d", n)
	}
	if cc := r.hdr.Get("Cache-Control"); !strings.HasPrefix(cc, "public") {
		t.Errorf("topics Cache-Control = %q", cc)
	}

	r = e.do("GET", "/api/daily", "")
	expect(t, r, 200, "daily")
	if r.body["number"].(float64) != 3 || r.body["date"] != "2026-12-07" {
		t.Fatalf("daily number/date wrong: %v %v", r.body["number"], r.body["date"])
	}
	ch := r.body["challenge"].(map[string]any)
	id := ch["id"].(string)
	full := e.challenge(id)
	if full.Topic != "system-design" {
		t.Fatalf("Monday should be system design, got %s", full.Topic)
	}
	for _, secret := range append(append([]string{full.ReferenceMD[:40]}, full.Hints...), full.KeyPoints...) {
		if strings.Contains(r.raw, secret) {
			t.Fatalf("daily payload leaks spoiler %q", secret)
		}
	}
	tomorrow := r.body["tomorrow"].(map[string]any)
	if tt := tomorrow["topics"].([]any); len(tt) != 1 || tt[0].(map[string]any)["slug"] != "frontend" {
		t.Fatalf("tomorrow teaser should reflect the override (frontend): %v", tomorrow)
	}
	if cc := r.hdr.Get("Cache-Control"); cc != "public, max-age=60, s-maxage=300, stale-while-revalidate=300" {
		t.Errorf("daily Cache-Control = %q", cc)
	}
	// The pick is stable.
	if again := e.do("GET", "/api/daily", ""); again.body["challenge"].(map[string]any)["id"] != id {
		t.Fatal("daily changed between requests")
	}

	for n := 1; n <= 3; n++ {
		r = e.do("GET", fmt.Sprintf("/api/challenges/%s/hint/%d", id, n), "")
		expect(t, r, 200, "hint")
		if r.body["hint"] != full.Hints[n-1] {
			t.Fatalf("hint %d = %v", n, r.body["hint"])
		}
	}
	expect(t, e.do("GET", "/api/challenges/"+id+"/hint/4", ""), 422, "hint 4")
	expect(t, e.do("GET", "/api/challenges/"+id+"/hint/x", ""), 422, "hint x")

	r = e.do("POST", "/api/challenges/"+id+"/reveal", "")
	expect(t, r, 200, "reveal")
	if len(r.body["key_points"].([]any)) != len(full.KeyPoints) || r.body["reference_md"] != full.ReferenceMD {
		t.Fatal("reveal payload wrong")
	}
	if r.hdr.Get("Cache-Control") != "no-store" {
		t.Error("reveal must not be cached")
	}

	sub := fmt.Sprintf(`{"device_id":%q,"challenge_id":%q,"mode":"daily","time_seconds":600,"hints_used":1,"covered_key_points":[0,1]}`, dev1, id)
	r = e.do("POST", "/api/results", sub)
	expect(t, r, 201, "submit")
	if r.body["score"].(float64) != 2 || r.body["number"].(float64) != 3 {
		t.Fatalf("submit response wrong: %v", r.body)
	}
	r = e.do("POST", "/api/results", sub)
	expect(t, r, 409, "resubmit")
	if r.errCode() != "already_played" {
		t.Fatalf("code = %s", r.errCode())
	}
	r = e.do("POST", "/api/results", strings.Replace(sub, dev1, dev2, 1)) // second player
	expect(t, r, 201, "second player")
	// A design result can't claim more key points than exist.
	r = e.do("POST", "/api/results", fmt.Sprintf(`{"device_id":%q,"challenge_id":%q,"mode":"daily","time_seconds":60,"covered_key_points":[0,1,2,3,4,5,6,7]}`, dev3, id))
	expect(t, r, 422, "too many key points")

	r = e.do("GET", "/api/daily/stats?score=6&time=300", "")
	expect(t, r, 200, "stats")
	s := r.body["stats"].(map[string]any)
	if s["plays"].(float64) != 2 || s["avg_time_seconds"].(float64) != 600 {
		t.Fatalf("stats wrong: %v", s)
	}
	if p := r.body["percentile"].(map[string]any); p["better_than"].(float64) != 100 {
		t.Fatalf("percentile wrong: %v", p)
	}
	if cc := r.hdr.Get("Cache-Control"); cc != "public, max-age=30, s-maxage=30" {
		t.Errorf("stats Cache-Control = %q", cc)
	}
	expect(t, e.do("GET", "/api/daily/stats?score=3", ""), 422, "score without time")
	expect(t, e.do("GET", "/api/daily/stats?date=2026-12-09", ""), 422, "future stats date")

	// Practice never serves today's daily (nor any other never-run system design challenge).
	expect(t, e.do("GET", "/api/practice?topic=system-design", ""), 404, "no system design has been a daily yet")
	for range 8 {
		r = e.do("GET", "/api/practice", "")
		expect(t, r, 200, "practice")
		if r.body["challenge"].(map[string]any)["id"] == id {
			t.Fatal("practice served today's daily")
		}
	}

	// Grace window: a player who started before midnight can still submit yesterday's daily.
	e.clk.Set(time.Date(2026, 12, 8, 0, 30, 0, 0, time.UTC))
	r = e.do("POST", "/api/results", strings.Replace(sub, dev1, dev3, 1))
	expect(t, r, 201, "late submit")
	if r.body["date"] != "2026-12-07" {
		t.Fatalf("late submit should count for 2026-12-07, got %v", r.body["date"])
	}
	e.clk.Set(time.Date(2026, 12, 8, 3, 0, 0, 0, time.UTC))
	r = e.do("POST", "/api/results", strings.Replace(sub, dev1, "44444444-4444-4444-8444-444444444444", 1))
	expect(t, r, 422, "submit after grace")
	// Past stats still work.
	r = e.do("GET", "/api/daily/stats?date=2026-12-07", "")
	expect(t, r, 200, "past stats")
	if r.body["stats"].(map[string]any)["plays"].(float64) != 3 {
		t.Fatalf("past stats: %v", r.body["stats"])
	}
}

func TestQuizFlowAndEmbargo(t *testing.T) {
	e := setup(t, time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC), nil)

	// frontend-002 is pinned for tomorrow: it must not be reachable today.
	for _, p := range []string{"/api/challenges/frontend-002", "/api/challenges/frontend-002/quiz/1/answer"} {
		method, body := "GET", ""
		if strings.HasSuffix(p, "answer") {
			method, body = "POST", `{"answer":"x"}`
		}
		r := e.do(method, p, body)
		expect(t, r, 404, "embargoed "+p)
	}
	for range 30 {
		r := e.do("GET", "/api/practice?topic=frontend&format=quiz", "")
		expect(t, r, 200, "practice with other frontend quizzes available")
		if id := r.body["challenge"].(map[string]any)["id"]; id == "frontend-002" {
			t.Fatal("practice offered the embargoed challenge")
		}
	}

	expect(t, e.do("GET", "/api/challenges/networking-002", ""), 404, "never-run rotation quiz is hidden")
	e.pastDaily("networking-001", "2026-12-03") // once it has been a daily, it's practiceable
	e.pastDaily("system-design-001", "2026-11-30")

	r := e.do("GET", "/api/challenges/networking-001", "")
	expect(t, r, 200, "get quiz")
	full := e.challenge("networking-001")
	qs := r.body["challenge"].(map[string]any)["questions"].([]any)
	if len(qs) != 5 || strings.Contains(r.raw, full.Questions[0].Explanation[:30]) {
		t.Fatal("quiz view wrong or leaks explanations")
	}
	opts := qs[0].(map[string]any)["options"].([]any)
	if len(opts) != len(full.Questions[0].Options) {
		t.Fatal("options missing")
	}

	r = e.do("POST", "/api/challenges/networking-001/quiz/1/answer", fmt.Sprintf(`{"answer":%q}`, full.Questions[0].Answer))
	expect(t, r, 200, "answer")
	if r.body["correct"] != true || r.body["explanation"] != full.Questions[0].Explanation {
		t.Fatalf("answer response: %v", r.body)
	}
	r = e.do("POST", "/api/challenges/networking-001/quiz/2/answer", `{"answer":" port 443 "}`) // short + accept + normalization
	if r.body["correct"] != true {
		t.Fatalf("short answer normalization: %v", r.body)
	}
	r = e.do("POST", "/api/challenges/networking-001/quiz/3/answer", `{"answer":"nope"}`)
	if r.body["correct"] != false || r.body["answer"] != full.Questions[2].Answer {
		t.Fatalf("wrong answer response: %v", r.body)
	}
	expect(t, e.do("POST", "/api/challenges/networking-001/quiz/6/answer", `{"answer":"x"}`), 422, "q out of range")
	expect(t, e.do("POST", "/api/challenges/networking-001/quiz/1/answer", `{}`), 422, "missing answer")
	expect(t, e.do("POST", "/api/challenges/networking-001/reveal", ``), 400, "reveal on quiz")
	expect(t, e.do("GET", "/api/challenges/system-design-001/hint/1", ""), 200, "hint on design")
	expect(t, e.do("POST", "/api/challenges/system-design-001/quiz/1/answer", `{"answer":"x"}`), 400, "answer on design")

	// Practice result: server re-grades, ignoring anything the client might think.
	answers := []string{full.Questions[0].Answer, "443", "wrong", "wrong", full.Questions[4].Answer}
	ab, _ := json.Marshal(answers)
	r = e.do("POST", "/api/results", fmt.Sprintf(`{"device_id":%q,"challenge_id":"networking-001","mode":"practice","time_seconds":107,"answers":%s}`, dev1, ab))
	expect(t, r, 201, "practice result")
	if r.body["score"].(float64) != 3 || r.body["max_score"].(float64) != 5 {
		t.Fatalf("quiz score = %v/%v, want 3/5", r.body["score"], r.body["max_score"])
	}
	// Practice can be submitted repeatedly.
	r = e.do("POST", "/api/results", fmt.Sprintf(`{"device_id":%q,"challenge_id":"networking-001","mode":"practice","time_seconds":90,"answers":[null,null,null,null,null]}`, dev1))
	expect(t, r, 201, "practice again")
	// But a non-daily can't be submitted as the daily.
	r = e.do("POST", "/api/results", fmt.Sprintf(`{"device_id":%q,"challenge_id":"networking-001","mode":"daily","time_seconds":90,"answers":[null,null,null,null,null]}`, dev2))
	expect(t, r, 422, "wrong daily")
	if r.field("challenge_id") == "" {
		t.Fatalf("want challenge_id field error: %s", r.raw)
	}
}

func TestValidationAndErrors(t *testing.T) {
	e := setup(t, time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC), nil)
	cases := []struct {
		name, method, path, body string
		code                     int
		errCode, field           string
	}{
		{"unknown route", "GET", "/api/nope", "", 404, "not_found", ""},
		{"wrong method", "DELETE", "/api/daily", "", 405, "method_not_allowed", ""},
		{"bad challenge id", "GET", "/api/challenges/..%2Fetc", "", 404, "not_found", ""},
		{"missing challenge", "GET", "/api/challenges/does-not-exist", "", 404, "not_found", ""},
		{"unknown track", "GET", "/api/daily?track=nope", "", 422, "validation_failed", "track"},
		{"bad practice format", "GET", "/api/practice?format=essay", "", 422, "validation_failed", "format"},
		{"bad practice topic", "GET", "/api/practice?topic=cooking", "", 422, "validation_failed", "topic"},
		{"bad practice level", "GET", "/api/practice?level=staff", "", 422, "validation_failed", "level"},
		{"bad exclude", "GET", "/api/practice?exclude=a,B!", "", 422, "validation_failed", "exclude"},
		{"empty result body", "POST", "/api/results", "", 400, "invalid_json", ""},
		{"malformed json", "POST", "/api/results", `{"device_id":`, 400, "invalid_json", ""},
		{"unknown field", "POST", "/api/results", `{"score":5}`, 400, "invalid_json", ""},
		{"wrong type", "POST", "/api/results", `{"time_seconds":"fast"}`, 422, "validation_failed", "time_seconds"},
		{"trailing data", "POST", "/api/results", `{} {}`, 400, "invalid_json", ""},
		{"bad device id", "POST", "/api/results", `{"device_id":"x","challenge_id":"backend-apis-002","mode":"practice","time_seconds":5,"answers":[null,null,null,null,null]}`, 422, "validation_failed", "device_id"},
		{"bad mode", "POST", "/api/results", fmt.Sprintf(`{"device_id":%q,"challenge_id":"backend-apis-002","mode":"ranked","time_seconds":5}`, dev1), 422, "validation_failed", "mode"},
		{"unknown challenge", "POST", "/api/results", fmt.Sprintf(`{"device_id":%q,"challenge_id":"nope-001","mode":"practice","time_seconds":5}`, dev1), 404, "not_found", ""},
		{"quiz wrong answer count", "POST", "/api/results", fmt.Sprintf(`{"device_id":%q,"challenge_id":"backend-apis-002","mode":"practice","time_seconds":5,"answers":["x"]}`, dev1), 422, "validation_failed", "answers"},
		{"stats bad date", "GET", "/api/daily/stats?date=yesterday", "", 422, "validation_failed", "date"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := e.do(c.method, c.path, c.body)
			expect(t, r, c.code, c.name)
			if r.errCode() != c.errCode {
				t.Fatalf("error code = %q, want %q (%s)", r.errCode(), c.errCode, r.raw)
			}
			if c.field != "" && r.field(c.field) == "" {
				t.Fatalf("want a %s field error: %s", c.field, r.raw)
			}
			if r.hdr.Get("Content-Type") != "application/json; charset=utf-8" {
				t.Fatalf("error not JSON: %q", r.hdr.Get("Content-Type"))
			}
		})
	}

	r := e.do("POST", "/api/challenges/backend-apis-002/quiz/1/answer", "answer=x", "Content-Type", "application/x-www-form-urlencoded")
	expect(t, r, 415, "form body")
}

func TestNotLaunchedAndCORS(t *testing.T) {
	e := setup(t, time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC), nil)
	r := e.do("GET", "/api/daily", "")
	expect(t, r, 404, "pre-launch daily")
	if r.errCode() != "not_launched" {
		t.Fatalf("code = %s", r.errCode())
	}
	expect(t, e.do("GET", "/api/practice", ""), 200, "practice works before launch")

	// The app is same-origin: no route but /api/today answers CORS, not even for widget origins.
	r = e.do("OPTIONS", "/api/results", "", "Origin", "https://www.vidya-bodha.com", "Access-Control-Request-Method", "POST")
	if r.code == 204 || r.hdr.Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("preflight on /api/results must not be answered: %d %v", r.code, r.hdr)
	}
	for _, path := range []string{"/api/topics", "/api/practice", "/healthz"} {
		r = e.do("GET", path, "", "Origin", "https://www.vidya-bodha.com")
		if r.hdr.Get("Access-Control-Allow-Origin") != "" || slices.Contains(r.hdr.Values("Vary"), "Origin") {
			t.Fatalf("%s must not send CORS headers or Vary: Origin: %v", path, r.hdr)
		}
	}
}

func TestResultsRateLimited(t *testing.T) {
	now := time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)
	clk := clock.NewFake(now) // limiters get their own clock; refills don't matter here
	limits := DefaultRateLimits(clk)
	limits.ResultsByDevice = ratelimit.New(1, 2, clk)
	e := setup(t, now, &limits)
	body := fmt.Sprintf(`{"device_id":%q,"challenge_id":"backend-apis-002","mode":"practice","time_seconds":5,"answers":[null,null,null,null,null]}`, dev1)
	var codes []int
	for range 3 {
		codes = append(codes, e.do("POST", "/api/results", body).code)
	}
	if !slices.Equal(codes, []int{201, 201, 429}) {
		t.Fatalf("codes = %v, want [201 201 429]", codes)
	}
	r := e.do("POST", "/api/results", body)
	if r.errCode() != "rate_limited" || r.hdr.Get("Retry-After") == "" {
		t.Fatalf("429 response missing code/Retry-After: %v %s", r.hdr, r.raw)
	}
	// Another device isn't affected.
	expect(t, e.do("POST", "/api/results", strings.Replace(body, dev1, dev2, 1)), 201, "other device")
}

func TestClientIP(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "10.0.0.1:1234"
	r.Header.Set("X-Forwarded-For", "6.6.6.6, 198.51.100.9")
	if got := clientIP(r, ""); got != "10.0.0.1" {
		t.Errorf("untrusted header must be ignored, got %s", got)
	}
	if got := clientIP(r, "X-Forwarded-For"); got != "198.51.100.9" {
		t.Errorf("want rightmost XFF entry, got %s", got)
	}
	r.Header.Set("Fly-Client-IP", "garbage")
	if got := clientIP(r, "Fly-Client-IP"); got != "10.0.0.1" {
		t.Errorf("invalid header value should fall back to socket, got %s", got)
	}

	// Behind Cloudflare the peer is a Cloudflare edge; CF-Connecting-IP names the visitor.
	r.Header.Set("CF-Connecting-IP", "198.51.100.77")
	r.Header.Set("Fly-Client-IP", "172.70.1.2") // in 172.64.0.0/13
	if got := clientIP(r, "Fly-Client-IP"); got != "198.51.100.77" {
		t.Errorf("via Cloudflare: want CF-Connecting-IP, got %s", got)
	}
	r.Header.Set("Fly-Client-IP", "2606:4700::1")
	if got := clientIP(r, "Fly-Client-IP"); got != "198.51.100.77" {
		t.Errorf("via Cloudflare (IPv6): want CF-Connecting-IP, got %s", got)
	}
	// Someone hitting the origin directly can't forge it.
	r.Header.Set("Fly-Client-IP", "203.0.113.50")
	if got := clientIP(r, "Fly-Client-IP"); got != "203.0.113.50" {
		t.Errorf("forged CF-Connecting-IP from a non-Cloudflare peer must be ignored, got %s", got)
	}
}

func TestDailyImage(t *testing.T) {
	e := setup(t, time.Date(2026, 12, 1, 23, 30, 0, 0, time.UTC), nil)
	check := func(what string, maxAge string) {
		t.Helper()
		r := e.do("GET", "/og/daily.png", "")
		expect(t, r, 200, what)
		if r.hdr.Get("Content-Type") != "image/png" || !strings.HasPrefix(r.raw, "\x89PNG\r\n\x1a\n") {
			t.Fatalf("%s: not a PNG (%s)", what, r.hdr.Get("Content-Type"))
		}
		if cc := r.hdr.Get("Cache-Control"); !strings.Contains(cc, "max-age="+maxAge+",") {
			t.Fatalf("%s: Cache-Control %q, want max-age=%s", what, cc, maxAge)
		}
	}
	check("pre-launch teaser", "1800") // capped at the 30 minutes left before the reset

	e.clk.Set(time.Date(2026, 12, 8, 6, 0, 0, 0, time.UTC)) // the pinned frontend-002 day
	check("daily card", "3600")
	expect(t, e.do("GET", "/og/daily.png?track=nope", ""), 422, "unknown track")
}
