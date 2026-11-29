// Package config holds the app-wide brand constants (shared with the frontend via app.json)
// and the seedable YAML config (topics, weekday rotation, schedule overrides).
//
// To rename the app, edit app.json — both the Go binary and the web client read it.
package config

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"time"
)

//go:embed app.json
var appJSON []byte

// AppConfig mirrors app.json.
type AppConfig struct {
	Name         string `json:"name"`
	Tagline      string `json:"tagline"`
	SiteURL      string `json:"siteUrl"`
	LaunchDate   string `json:"launchDate"` // YYYY-MM-DD, UTC; that day is challenge #1
	DefaultTrack string `json:"defaultTrack"`
}

// App is the parsed, validated app config. It panics at init if app.json is invalid:
// a broken brand file should never reach production.
var App = mustParse(appJSON)

// Launch returns the launch date as midnight UTC.
func (a AppConfig) Launch() time.Time {
	t, _ := time.Parse(time.DateOnly, a.LaunchDate) // validated in parse
	return t
}

func parse(b []byte) (AppConfig, error) {
	var a AppConfig
	if err := json.Unmarshal(b, &a); err != nil {
		return a, fmt.Errorf("config/app.json: %w", err)
	}
	if a.Name == "" {
		return a, fmt.Errorf("config/app.json: name: required")
	}
	if a.SiteURL == "" {
		return a, fmt.Errorf("config/app.json: siteUrl: required")
	}
	if a.DefaultTrack == "" {
		return a, fmt.Errorf("config/app.json: defaultTrack: required")
	}
	if _, err := time.Parse(time.DateOnly, a.LaunchDate); err != nil {
		return a, fmt.Errorf("config/app.json: launchDate: want YYYY-MM-DD, got %q", a.LaunchDate)
	}
	return a, nil
}

func mustParse(b []byte) AppConfig {
	a, err := parse(b)
	if err != nil {
		panic(err)
	}
	return a
}
