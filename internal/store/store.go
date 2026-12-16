// Package store persists SMBLens settings next to the executable.
package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Settings is the persisted application configuration.
type Settings struct {
	// RetentionDays is how long journal entries are kept. 0 = never purge.
	RetentionDays int `json:"retention_days"`
}

// Default returns settings used when no file exists yet.
func Default() Settings { return Settings{RetentionDays: 30} }

var path string

// Init resolves the settings file location: next to the executable,
// falling back to %LOCALAPPDATA%\SMBLens, then temp.
func Init() {
	if ex, err := os.Executable(); err == nil {
		path = filepath.Join(filepath.Dir(ex), "smblens_settings.json")
		return
	}
	if la := os.Getenv("LOCALAPPDATA"); la != "" {
		path = filepath.Join(la, "SMBLens", "smblens_settings.json")
		return
	}
	path = filepath.Join(os.TempDir(), "smblens_settings.json")
}

// GetPath returns the resolved settings file path.
func GetPath() string { return path }

// Load reads settings; missing or corrupt file yields defaults.
func Load() Settings {
	s := Default()
	if path == "" {
		return s
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return s
	}
	var file Settings
	if err := json.Unmarshal(data, &file); err != nil {
		return s
	}
	if file.RetentionDays < 0 {
		file.RetentionDays = 0
	}
	return file
}

// Save writes settings to disk.
func Save(s Settings) error {
	if path == "" {
		return fmt.Errorf("store: not initialized")
	}
	if s.RetentionDays < 0 {
		s.RetentionDays = 0
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("store: marshal: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("store: mkdir: %w", err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("store: write: %w", err)
	}
	return nil
}
