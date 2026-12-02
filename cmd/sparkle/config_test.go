package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfigRoundTrip(t *testing.T) {
	p := filepath.Join(t.TempDir(), "sub", "sparkle.json")
	c := config{Theme: "Hearts", Paused: true}
	if err := c.saveTo(p); err != nil {
		t.Fatal(err)
	}
	got := loadConfigFrom(p)
	if got != c {
		t.Fatalf("got %+v want %+v", got, c)
	}
}

func TestConfigBadFilesFallBack(t *testing.T) {
	dir := t.TempDir()
	if got := loadConfigFrom(filepath.Join(dir, "missing.json")); got != defaultConfig() {
		t.Fatalf("missing file: %+v", got)
	}
	bad := filepath.Join(dir, "bad.json")
	os.WriteFile(bad, []byte("{not json"), 0o644)
	if got := loadConfigFrom(bad); got != defaultConfig() {
		t.Fatalf("bad json: %+v", got)
	}
	odd := filepath.Join(dir, "odd.json")
	os.WriteFile(odd, []byte(`{"theme":"Disco","paused":true}`), 0o644)
	got := loadConfigFrom(odd)
	if got.Theme != "Fireflies" || !got.Paused {
		t.Fatalf("unknown theme: %+v", got)
	}
	if loadConfigFrom("") != defaultConfig() {
		t.Fatal("empty path")
	}
}
