// Package config holds the app-wide brand constants (shared with the frontend via app.json)
// and the seedable YAML config (topics, weekday rotation, schedule overrides).
//
// To rename the app, edit app.json: both the Go binary and the web client read it. Deployment
// settings (site URL, launch date, database) are environment variables, not files; see
// internal/settings.
package config

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
)

//go:embed app.json
var appJSON []byte

// SeedFS holds topics.yaml, rotation.yaml and schedule.yaml, so `logicle seed` works from the
// binary alone. `-config dir` overrides it with files on disk.
//
//go:embed *.yaml
var SeedFS embed.FS

// AppConfig mirrors app.json.
type AppConfig struct {
	Name         string `json:"name"`
	Tagline      string `json:"tagline"`
	DefaultTrack string `json:"defaultTrack"`
}

// App is the parsed, validated app config. It panics at init if app.json is invalid:
// a broken brand file should never reach production.
var App = mustParse(appJSON)

func parse(b []byte) (AppConfig, error) {
	var a AppConfig
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields() // catches leftovers such as the old siteUrl/launchDate keys
	if err := dec.Decode(&a); err != nil {
		return a, fmt.Errorf("config/app.json: %w", err)
	}
	if a.Name == "" {
		return a, fmt.Errorf("config/app.json: name: required")
	}
	if a.DefaultTrack == "" {
		return a, fmt.Errorf("config/app.json: defaultTrack: required")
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
