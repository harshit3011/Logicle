package settings

import (
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/harshit3011/logicle/internal/clock"
)

func envOf(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

var quiet = slog.New(slog.NewTextHandler(io.Discard, nil))

func valid() map[string]string {
	return map[string]string{
		"DATABASE_URL": "postgres://u:p@db.example/logicle?sslmode=require",
		"APP_URL":      "https://logicle.example.com/",
		"LAUNCH_DATE":  "2026-12-05",
	}
}

func TestLoadValid(t *testing.T) {
	m := valid()
	m["WIDGET_ALLOWED_ORIGINS"] = "https://vidya-bodha.com, https://WWW.vidya-bodha.com"
	s, err := Load(envOf(m), NeedDatabase|NeedApp)
	if err != nil {
		t.Fatal(err)
	}
	if s.Env != EnvProd || s.AppURL != "https://logicle.example.com" || s.Port != "8080" ||
		!s.Launch.Equal(time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC)) || !s.HTTPS() {
		t.Fatalf("unexpected settings: %+v", s)
	}
	if strings.Join(s.WidgetOrigins, ",") != "https://vidya-bodha.com,https://www.vidya-bodha.com" {
		t.Fatalf("widget origins = %v", s.WidgetOrigins)
	}
}

func TestLoadReportsEveryProblemAtOnce(t *testing.T) {
	_, err := Load(envOf(map[string]string{
		"APP_ENV": "production", "LAUNCH_DATE": "05/12/2026", "PORT": "http",
		"WIDGET_ALLOWED_ORIGINS": "*,https://ok.example,https://x.example/path",
	}), NeedDatabase|NeedApp)
	var errs Errors
	if !errors.As(err, &errs) {
		t.Fatalf("want Errors, got %v", err)
	}
	for _, want := range []string{"APP_ENV", "DATABASE_URL", "APP_URL", "LAUNCH_DATE", "PORT", `"*"`, "/path"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error should mention %s:\n%s", want, err)
		}
	}
	if len(errs) != 7 {
		t.Errorf("want 7 problems, got %d:\n%s", len(errs), err)
	}
}

func TestNeedsAreScopedToTheCommand(t *testing.T) {
	// `logicle migrate` needs only the database; `logicle validate` needs nothing.
	if _, err := Load(envOf(map[string]string{"DATABASE_URL": "postgres://x"}), NeedDatabase); err != nil {
		t.Fatalf("migrate settings: %v", err)
	}
	if _, err := Load(envOf(nil), 0); err != nil {
		t.Fatalf("validate settings: %v", err)
	}
}

func TestDevNowIgnoredOutsideDev(t *testing.T) {
	for _, env := range []string{"", "prod"} {
		m := valid()
		m["APP_ENV"], m["DEV_NOW"] = env, "2030-01-01"
		s, err := Load(envOf(m), NeedApp)
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := s.Clock(quiet).(clock.Real); !ok {
			t.Fatalf("APP_ENV=%q: DEV_NOW must be ignored, got %T", env, s.Clock(quiet))
		}
	}
}

func TestDevNowShiftsClockInDev(t *testing.T) {
	m := valid()
	m["APP_ENV"], m["DEV_NOW"] = "dev", "2030-01-01"
	s, err := Load(envOf(m), NeedApp)
	if err != nil {
		t.Fatal(err)
	}
	if got := s.Clock(quiet).Now().UTC(); got.Format(time.DateOnly) != "2030-01-01" {
		t.Fatalf("dev clock now = %v", got)
	}

	m["DEV_NOW"] = "next tuesday"
	if _, err := Load(envOf(m), NeedApp); err == nil || !strings.Contains(err.Error(), "DEV_NOW") {
		t.Fatalf("bad DEV_NOW in dev should fail, got %v", err)
	}
}
