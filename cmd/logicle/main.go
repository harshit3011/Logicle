// Command logicle is the single Logicle binary:
//
//	logicle serve      run the HTTP API
//	logicle migrate    apply database migrations
//	logicle seed       validate content + config and sync them into Postgres (idempotent)
//	logicle validate   validate content + config without touching the database
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/harshit3011/logicle/config"
	"github.com/harshit3011/logicle/internal/clock"
	"github.com/harshit3011/logicle/internal/content"
	"github.com/harshit3011/logicle/internal/httpapi"
	"github.com/harshit3011/logicle/internal/store"
	"github.com/harshit3011/logicle/migrations"
)

const defaultDatabaseURL = "postgres://logicle:logicle@localhost:5433/logicle?sslmode=disable"

func main() {
	log := newLogger()
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cmd, args := os.Args[1], os.Args[2:]
	var err error
	switch cmd {
	case "serve":
		err = runServe(ctx, log)
	case "migrate":
		err = runMigrate(ctx, log)
	case "seed":
		err = runSeed(ctx, log, args)
	case "validate":
		err = runValidate(log, args)
	case "-h", "--help", "help":
		usage()
		return
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n", cmd)
		usage()
		os.Exit(2)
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
	fmt.Fprintf(os.Stderr, `%s — daily interview prep

usage: logicle <command> [flags]

commands:
  serve      run the HTTP API (env: PORT, DATABASE_URL, AUTO_MIGRATE, AUTO_SEED,
             CORS_ORIGINS, CLIENT_IP_HEADER, LOG_FORMAT, LOGICLE_NOW)
  migrate    apply database migrations
  seed       validate content/config and sync into Postgres  [-config dir] [-content dir]
  validate   validate content/config only                    [-config dir] [-content dir]
`, config.App.Name)
}

func newLogger() *slog.Logger {
	opts := &slog.HandlerOptions{Level: slog.LevelInfo}
	var h slog.Handler = slog.NewTextHandler(os.Stderr, opts)
	if os.Getenv("LOG_FORMAT") == "json" {
		h = slog.NewJSONHandler(os.Stderr, opts)
	}
	return slog.New(h).With("app", config.App.Name)
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func openStore(ctx context.Context) (*store.Store, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return store.Open(ctx, env("DATABASE_URL", defaultDatabaseURL))
}

func runServe(ctx context.Context, log *slog.Logger) error {
	st, err := openStore(ctx)
	if err != nil {
		return err
	}
	defer st.Close()

	if auto, _ := strconv.ParseBool(os.Getenv("AUTO_MIGRATE")); auto {
		if _, err := st.Migrate(ctx, migrations.FS, log); err != nil {
			return err
		}
	}
	// AUTO_SEED syncs the content baked into the image on boot, so a deploy ships new challenges
	// without a separate release step. The sync is idempotent and skips unchanged rows.
	if auto, _ := strconv.ParseBool(os.Getenv("AUTO_SEED")); auto {
		b, err := loadBundle(nil, "seed")
		if err != nil {
			return err
		}
		report, err := st.Sync(ctx, b, time.Now().UTC())
		if err != nil {
			return err
		}
		log.Info("seed complete", "report", report.String())
	}

	clk, err := devClock(log)
	if err != nil {
		return err
	}
	srv := &http.Server{
		Addr:              ":" + env("PORT", "8080"),
		Handler:           httpapi.NewRouter(httpapi.Deps{Log: log, Store: st, Clock: clk, Config: apiConfig()}, nil),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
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
	log.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

func apiConfig() httpapi.Config {
	var origins []string
	for _, o := range strings.Split(env("CORS_ORIGINS", "http://localhost:5173"), ",") {
		if o = strings.TrimSpace(o); o != "" {
			origins = append(origins, o)
		}
	}
	return httpapi.Config{
		DefaultTrack:    config.App.DefaultTrack,
		Launch:          config.App.Launch(),
		CORSOrigins:     origins,
		ClientIPHeader:  os.Getenv("CLIENT_IP_HEADER"),
		LateSubmitGrace: 2 * time.Hour,
		Brand:           config.App.Name,
		SiteURL:         config.App.SiteURL,
	}
}

// devClock honours LOGICLE_NOW (RFC 3339 or YYYY-MM-DD) to pretend it's another moment, so you
// can play any day's daily locally. Time keeps moving forward from there. Never set it in prod.
func devClock(log *slog.Logger) (clock.Clock, error) {
	v := os.Getenv("LOGICLE_NOW")
	if v == "" {
		return clock.Real{}, nil
	}
	t, err := time.Parse(time.RFC3339, v)
	if err != nil {
		if t, err = time.Parse(time.DateOnly, v); err != nil {
			return nil, fmt.Errorf("LOGICLE_NOW: want RFC 3339 or YYYY-MM-DD, got %q", v)
		}
		t = t.Add(12 * time.Hour) // midday UTC
	}
	log.Warn("LOGICLE_NOW is set: using a shifted clock (dev only)", "now", t.UTC().Format(time.RFC3339))
	return clock.Offset{D: time.Until(t)}, nil
}

func runMigrate(ctx context.Context, log *slog.Logger) error {
	st, err := openStore(ctx)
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

func loadBundle(args []string, name string) (*content.Bundle, error) {
	fs := flag.NewFlagSet(name, flag.ExitOnError)
	configDir := fs.String("config", env("CONFIG_DIR", "config"), "directory with topics.yaml, rotation.yaml, schedule.yaml")
	contentDir := fs.String("content", env("CONTENT_DIR", "content"), "directory with <topic>/*.md challenges")
	_ = fs.Parse(args)
	return content.LoadBundle(os.DirFS(*configDir), os.DirFS(*contentDir))
}

func runValidate(log *slog.Logger, args []string) error {
	b, err := loadBundle(args, "validate")
	if err != nil {
		return err
	}
	log.Info("content valid", "summary", b.Summary())
	return nil
}

func runSeed(ctx context.Context, log *slog.Logger, args []string) error {
	b, err := loadBundle(args, "seed")
	if err != nil {
		return err
	}
	log.Info("content valid", "summary", b.Summary())

	st, err := openStore(ctx)
	if err != nil {
		return err
	}
	defer st.Close()
	report, err := st.Sync(ctx, b, time.Now().UTC())
	if err != nil {
		return err
	}
	log.Info("seed complete", "report", report.String())
	return nil
}
