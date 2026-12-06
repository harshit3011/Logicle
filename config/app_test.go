package config

import (
	"io/fs"
	"testing"
)

func TestEmbeddedAppConfigIsValid(t *testing.T) {
	if App.Name == "" || App.DefaultTrack == "" {
		t.Fatalf("bad embedded app config: %+v", App)
	}
}

func TestParseRejectsDeploymentKeys(t *testing.T) {
	// Site URL and launch date moved to APP_URL / LAUNCH_DATE; a stale key must not be ignored silently.
	if _, err := parse([]byte(`{"name":"X","defaultTrack":"mix","launchDate":"2026-12-05"}`)); err == nil {
		t.Fatal("expected error for unknown key launchDate")
	}
}

func TestSeedFSHasConfigFiles(t *testing.T) {
	for _, f := range []string{"topics.yaml", "rotation.yaml", "schedule.yaml"} {
		if _, err := fs.Stat(SeedFS, f); err != nil {
			t.Errorf("SeedFS missing %s: %v", f, err)
		}
	}
}
