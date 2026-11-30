package main

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/botyoiu852/lumio-sparkle/engine"
)

// config is saved between runs. Unknown or broken files fall back to defaults.
type config struct {
	Theme  string `json:"theme"`
	Paused bool   `json:"paused"`
}

func defaultConfig() config { return config{Theme: engine.Fireflies.String()} }

func configPath() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		return ""
	}
	return filepath.Join(dir, "Lumio", "sparkle.json")
}

func loadConfig() config { return loadConfigFrom(configPath()) }

func loadConfigFrom(path string) config {
	c := defaultConfig()
	if path == "" {
		return c
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return c
	}
	var in config
	if json.Unmarshal(data, &in) != nil {
		return c
	}
	if t, ok := engine.ParseTheme(in.Theme); ok {
		c.Theme = t.String()
	}
	c.Paused = in.Paused
	return c
}

func (c config) save() error { return c.saveTo(configPath()) }

func (c config) saveTo(path string) error {
	if path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
