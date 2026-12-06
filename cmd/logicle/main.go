// Command logicle is the single Logicle binary:
//
//	logicle serve      run the web app + API
//	logicle migrate    apply database migrations
//	logicle seed       validate content + config and sync them into Postgres (idempotent)
//	logicle release    migrate, then seed: the deploy-time release step
//	logicle validate   validate content + config without touching the database
//	logicle runway     predict the upcoming dailies and days until the first repeat (read-only)
//
// All configuration comes from environment variables; see internal/settings.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/harshit3011/logicle/config"
	contentfiles "github.com/harshit3011/logicle/content"
	"github.com/harshit3011/logicle/internal/content"
	"github.com/harshit3011/logicle/internal/daily"
	"github.com/harshit3011/logicle/internal/httpapi"
	"github.com/harshit3011/logicle/internal/runway"
	"github.com/harshit3011/logicle/internal/settings"
	"github.com/harshit3011/logicle/internal/store"
	"github.com/harshit3011/logicle/internal/webui"
	"github.com/harshit3011/logicle/migrations"
)

// version is the git SHA, set at build time: -ldflags "-X main.version=<sha>".
var version = "dev"

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	cmd, args := os.Args[1], os.Args[2:]
	need := map[string]settings.Need{
		"serve":    settings.NeedDatabase | settings.NeedApp,
		"migrate":  settings.NeedDatabase,
		"seed":     settings.NeedDatabase,
		"release":  settings.NeedDatabase,
		"validate": 0,
		"runway":   settings.NeedDatabase,
	}
	switch cmd {
	case "-h", "--help", "help":
		usage()
		return
	}
	n, ok := need[cmd]
	if !ok {
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n", cmd)
		usage()
		os.Exit(2)
	}

	// Fail fast: every missing or malformed variable is reported before anything starts.
	s, err := settings.Load(os.Getenv, n)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	log := newLogger(s.LogJSON)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	switch cmd {
	case "serve":
		err = runServe(ctx, log, s)
	case "migrate":
		err = runMigrate(ctx, log, s)
	case "seed":
		err = runSeed(ctx, log, s, args)
	case "release":
		if err = runMigrate(ctx, log, s); err == nil {
			err = runSeed(ctx, log, s, args)
		}
	case "validate":
		err = runValidate(log, args)
	case "runway":
		var low bool
		if low, err = runRunway(ctx, log, s, args); err == nil && low {
			os.Exit(exitRunwayLow)
		}
	}
	if err != nil {
		var verrs content.Errors
		if errors.As(err, &verrs) {
			fmt.Fprintln(os.Stderr, verrs.Error())
		} else {
			log.Error(cmd+" failed", "err", err)
		}
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, `%s: daily interview prep

usage: logicle <command> [flags]

commands:
  serve      run the web app + API
  migrate    apply database migrations
  seed       validate content/config and sync into Postgres  [-config dir] [-content dir]
  release    migrate, then seed (run on every deploy; safe to repeat)
  validate   validate content/config only                    [-config dir] [-content dir] [-github]
  runway     upcoming dailies + days until the first repeat  [-warn-days 14] [-days 120]
             (read-only; exit 3 when below -warn-days)         [-format text|markdown] [-track mix]

environment:
  DATABASE_URL            Postgres URL (serve, migrate, seed, release)
  APP_URL                 public site URL, e.g. https://logicle.example.com (serve)
  LAUNCH_DATE             YYYY-MM-DD, UTC; that day is challenge #1 (serve; optional for runway)
  PORT                    listen port (default 8080)
  APP_ENV                 prod (default) or dev
  DEV_NOW                 dev only: pretend it's this date/time (RFC 3339 or YYYY-MM-DD)
  CLIENT_IP_HEADER        trusted proxy header for client IPs (Fly-Client-IP on Fly)
  WIDGET_ALLOWED_ORIGINS  comma-separated origins allowed to call GET /api/today
  LOG_FORMAT              text (default) or json

Content and config are embedded in the binary; -config/-content read from disk instead.
`, config.App.Name)
}

func newLogger(json bool) *slog.Logger {
	opts := &slog.HandlerOptions{Level: slog.LevelInfo}
	var h slog.Handler = slog.NewTextHandler(os.Stderr, opts)
	if json {
		h = slog.NewJSONHandler(os.Stderr, opts)
	}
	return slog.New(h).With("app", config.App.Name)
}

func openStore(ctx context.Context, s settings.Settings) (*store.Store, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second) // Neon may need a moment to wake up
	defer cancel()
	return store.Open(ctx, s.DatabaseURL)
}

func runServe(ctx context.Context, log *slog.Logger, s settings.Settings) error {
	st, err := openStore(ctx, s)
	if err != nil {
		return err
	}
	defer st.Close()

	clk := s.Clock(log)
	now := clk.Now().UTC()
	log.Info("starting", "version", version, "env", s.Env, "today", daily.DateOf(now).Format(time.DateOnly),
		"clock", map[bool]string{true: "real", false: "shifted (DEV_NOW)"}[now.Sub(time.Now()).Abs() < time.Second],
		"daily_number", daily.Number(s.Launch, now))

	cfg := httpapi.Config{
		DefaultTrack:    config.App.DefaultTrack,
		Launch:          s.Launch,
		ClientIPHeader:  s.ClientIPHeader,
		WidgetOrigins:   s.WidgetOrigins,
		LateSubmitGrace: 2 * time.Hour,
		Brand:           config.App.Name,
		AppURL:          s.AppURL,
		HSTS:            s.HTTPS(),
		Version:         version,
	}
	if dist, ok := webui.Dist(); ok {
		ui, err := webui.New(dist, s.AppURL)
		if err != nil {
			return err
		}
		cfg.Static, cfg.CSP = ui, ui.CSP()
	} else {
		log.Info("no embedded web app (built without -tags embedweb): serving the API only; run the frontend with Vite")
	}

	srv := &http.Server{
		Addr:              ":" + s.Port,
		Handler:           httpapi.NewRouter(httpapi.Deps{Log: log, Store: st, Clock: clk, Config: cfg}, nil),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      20 * time.Second, // above the 10s per-request context deadline
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    32 << 10,
	}
	errc := make(chan error, 1)
	go func() {
		log.Info("listening", "addr", srv.Addr)
		errc <- srv.ListenAndServe()
	}()
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	// Graceful shutdown: stop accepting, let in-flight requests finish (Fly waits kill_timeout).
	log.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

func runMigrate(ctx context.Context, log *slog.Logger, s settings.Settings) error {
	st, err := openStore(ctx, s)
	if err != nil {
		return err
	}
	defer st.Close()
	n, err := st.Migrate(ctx, migrations.FS, log)
	if err != nil {
		return err
	}
	log.Info("migrations complete", "applied", n)
	return nil
}

// exitRunwayLow is `logicle runway`'s exit code when the runway is below -warn-days (1 is an error).
const exitRunwayLow = 3

// loadBundle loads the embedded content and config, or directories given with -config/-content.
// -github prints warnings as GitHub Actions annotations as well.
func loadBundle(args []string, name string) (*content.Bundle, bool, error) {
	fset := flag.NewFlagSet(name, flag.ExitOnError)
	configDir := fset.String("config", "", "read topics.yaml, rotation.yaml, schedule.yaml from this directory instead of the embedded copy")
	contentDir := fset.String("content", "", "read <topic>/*.md challenges from this directory instead of the embedded copy")
	github := fset.Bool("github", false, "also print warnings as GitHub Actions ::warning:: annotations")
	_ = fset.Parse(args)
	var cfg, cnt fs.FS = config.SeedFS, contentfiles.FS
	if *configDir != "" {
		cfg = os.DirFS(*configDir)
	}
	if *contentDir != "" {
		cnt = os.DirFS(*contentDir)
	}
	b, err := content.LoadBundle(cfg, cnt)
	return b, *github, err
}

// warn logs content warnings; they never fail a command.
func warn(log *slog.Logger, github bool, warnings []string) {
	for _, w := range warnings {
		log.Warn("content warning: " + w)
		if github {
			fmt.Println("::warning::" + w)
		}
	}
}

func runValidate(log *slog.Logger, args []string) error {
	b, github, err := loadBundle(args, "validate")
	if err != nil {
		return err
	}
	log.Info("content valid", "summary", b.Summary(), "warnings", len(b.Warnings))
	warn(log, github, b.Warnings)
	return nil
}

func runSeed(ctx context.Context, log *slog.Logger, s settings.Settings, args []string) error {
	b, github, err := loadBundle(args, "seed")
	if err != nil {
		return err
	}
	log.Info("content valid", "summary", b.Summary(), "warnings", len(b.Warnings))
	warn(log, github, b.Warnings)

	st, err := openStore(ctx, s)
	if err != nil {
		return err
	}
	defer st.Close()
	// The seed always uses the real date: "has this day been played yet?" must never be
	// answered with a shifted clock.
	report, err := st.Sync(ctx, b, time.Now().UTC())
	if err != nil {
		return err
	}
	log.Info("seed complete", "report", report.String())
	warn(log, github, report.Warnings)
	return nil
}

// runRunway prints the predicted schedule and reports whether the runway is below -warn-days.
// It only reads (inside a READ ONLY transaction), so a read-only database role is enough.
func runRunway(ctx context.Context, log *slog.Logger, s settings.Settings, args []string) (low bool, err error) {
	fset := flag.NewFlagSet("runway", flag.ExitOnError)
	warnDays := fset.Int("warn-days", 14, "exit 3 when fewer than this many days of new dailies remain")
	days := fset.Int("days", 120, "how many days ahead to simulate")
	format := fset.String("format", "text", "text or markdown")
	track := fset.String("track", config.App.DefaultTrack, "daily track")
	_ = fset.Parse(args)
	if *format != "text" && *format != "markdown" {
		return false, fmt.Errorf("-format: want text or markdown, got %q", *format)
	}

	st, err := openStore(ctx, s)
	if err != nil {
		return false, err
	}
	defer st.Close()
	snap, err := st.RunwaySnapshot(ctx, *track)
	if err != nil {
		return false, err
	}
	from := daily.DateOf(s.Clock(log).Now())
	if !s.Launch.IsZero() && from.Before(s.Launch) {
		from = s.Launch // before launch, count from day #1
	}
	rep, err := runway.Simulate(snap, from, s.Launch, *days)
	if err != nil {
		return false, err
	}
	if *format == "markdown" {
		rep.WriteMarkdown(os.Stdout, *warnDays)
	} else {
		rep.WriteText(os.Stdout, *warnDays)
	}
	return rep.Low(*warnDays) || len(rep.Blank) > 0, nil
}
