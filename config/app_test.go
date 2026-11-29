package config

import "testing"

func TestEmbeddedAppConfigIsValid(t *testing.T) {
	if App.Name == "" || App.Launch().IsZero() {
		t.Fatalf("bad embedded app config: %+v", App)
	}
}

func TestParseRejectsBadLaunchDate(t *testing.T) {
	_, err := parse([]byte(`{"name":"X","siteUrl":"https://x","defaultTrack":"mix","launchDate":"05/12/2026"}`))
	if err == nil {
		t.Fatal("expected error for non-ISO launch date")
	}
}
