// Package settings reads the process configuration from environment variables. Nothing else in
// the binary reads os.Getenv, so this file is the full list of knobs.
//
// Required variables are checked up front and every problem is reported at once, so a
// misconfigured deploy fails at boot (or in the release step) instead of on the first request.
package settings

import (
	"fmt"
	"log/slog"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/harshit3011/logicle/internal/clock"
)

// Environments.
const (
	EnvProd = "prod"
	EnvDev  = "dev"
)

// Need says which variables a command requires.
type Need uint8

const (
	NeedDatabase Need = 1 << iota // DATABASE_URL
	NeedApp                       // APP_URL, LAUNCH_DATE (serving traffic)
)

// Settings is the validated configuration.
type Settings struct {
	Env            string    // APP_ENV: "prod" (default) or "dev"
	DatabaseURL    string    // DATABASE_URL
	AppURL         string    // APP_URL, without a trailing slash
	Launch         time.Time // LAUNCH_DATE as midnight UTC; that day is daily #1
	Port           string    // PORT, default 8080
	ClientIPHeader string    // CLIENT_IP_HEADER: trusted proxy header for the client IP
	WidgetOrigins  []string  // WIDGET_ALLOWED_ORIGINS: origins allowed to call GET /api/today
	LogJSON        bool      // LOG_FORMAT=json

	devNow string // DEV_NOW, honoured only when Env is dev
}

// Errors lists every configuration problem.
type Errors []string

func (e Errors) Error() string {
	return "invalid configuration:\n  - " + strings.Join(e, "\n  - ")
}

// Load reads the environment through getenv (os.Getenv in main, a map in tests).
func Load(getenv func(string) string, need Need) (Settings, error) {
	var errs Errors
	get := func(k string) string { return strings.TrimSpace(getenv(k)) }

	s := Settings{
		Env:            strings.ToLower(get("APP_ENV")),
		DatabaseURL:    get("DATABASE_URL"),
		Port:           get("PORT"),
		ClientIPHeader: get("CLIENT_IP_HEADER"),
		LogJSON:        strings.EqualFold(get("LOG_FORMAT"), "json"),
		devNow:         get("DEV_NOW"),
	}
	switch s.Env {
	case "":
		s.Env = EnvProd // the safe default: no dev clock
	case EnvProd, EnvDev:
	default:
		errs = append(errs, fmt.Sprintf("APP_ENV: want %q or %q, got %q", EnvProd, EnvDev, s.Env))
	}

	if need&NeedDatabase != 0 && s.DatabaseURL == "" {
		errs = append(errs, "DATABASE_URL: required (e.g. postgres://user:pass@host/logicle?sslmode=require)")
	}

	if need&NeedApp != 0 {
		if v := get("APP_URL"); v == "" {
			errs = append(errs, "APP_URL: required (the public site URL, e.g. https://logicle.example.com)")
		} else if u, err := url.Parse(v); err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" ||
			strings.Trim(u.Path, "/") != "" || u.RawQuery != "" {
			errs = append(errs, fmt.Sprintf("APP_URL: want an origin like https://logicle.example.com, got %q", v))
		} else {
			s.AppURL = u.Scheme + "://" + u.Host
		}

		if get("LAUNCH_DATE") == "" {
			errs = append(errs, "LAUNCH_DATE: required (YYYY-MM-DD, UTC; that day is challenge #1)")
		}
	}
	// Parsed whenever set: `logicle runway` uses it for puzzle numbers and to start at launch.
	if v := get("LAUNCH_DATE"); v != "" {
		if t, err := time.Parse(time.DateOnly, v); err != nil {
			errs = append(errs, fmt.Sprintf("LAUNCH_DATE: want YYYY-MM-DD, got %q", v))
		} else {
			s.Launch = t
		}
	}

	if s.Port == "" {
		s.Port = "8080"
	} else if n, err := strconv.Atoi(s.Port); err != nil || n < 1 || n > 65535 {
		errs = append(errs, fmt.Sprintf("PORT: want 1-65535, got %q", s.Port))
	}

	for o := range strings.SplitSeq(get("WIDGET_ALLOWED_ORIGINS"), ",") {
		if o = strings.TrimSpace(o); o == "" {
			continue
		}
		if norm, ok := origin(o); ok {
			s.WidgetOrigins = append(s.WidgetOrigins, norm)
		} else {
			errs = append(errs, fmt.Sprintf("WIDGET_ALLOWED_ORIGINS: %q is not an origin like https://example.com (no paths, no wildcards)", o))
		}
	}

	if s.Env == EnvDev && s.devNow != "" {
		if _, err := parseDevNow(s.devNow); err != nil {
			errs = append(errs, err.Error())
		}
	}

	if len(errs) > 0 {
		return s, errs
	}
	return s, nil
}

// origin validates and normalises "https://Example.com" → "https://example.com".
func origin(v string) (string, bool) {
	u, err := url.Parse(v)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || strings.Contains(u.Host, "*") ||
		strings.Trim(u.Path, "/") != "" || u.RawQuery != "" || u.User != nil {
		return "", false
	}
	return u.Scheme + "://" + strings.ToLower(u.Host), true
}

// HTTPS reports whether the site is served over TLS (enables HSTS).
func (s Settings) HTTPS() bool { return strings.HasPrefix(s.AppURL, "https://") }

// Clock returns the wall clock, or in dev only, a clock shifted to DEV_NOW. In production DEV_NOW
// is ignored (with a warning), so "today" is always the real UTC date there.
func (s Settings) Clock(log *slog.Logger) clock.Clock {
	if s.devNow == "" {
		return clock.Real{}
	}
	if s.Env != EnvDev {
		log.Warn("DEV_NOW is set but ignored because APP_ENV is not dev; using the real clock", "dev_now", s.devNow)
		return clock.Real{}
	}
	t, _ := parseDevNow(s.devNow) // validated in Load
	log.Warn("DEV_NOW is set: using a shifted clock (dev only)", "now", t.Format(time.RFC3339))
	return clock.Offset{D: time.Until(t)}
}

// parseDevNow accepts RFC 3339 or YYYY-MM-DD (midday UTC).
func parseDevNow(v string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, v); err == nil {
		return t.UTC(), nil
	}
	t, err := time.Parse(time.DateOnly, v)
	if err != nil {
		return time.Time{}, fmt.Errorf("DEV_NOW: want RFC 3339 or YYYY-MM-DD, got %q", v)
	}
	return t.Add(12 * time.Hour), nil
}
