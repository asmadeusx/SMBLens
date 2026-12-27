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

var (
	path          string
	fallbackPaths []string
)

func candidatePaths() []string {
	dirs := make([]string, 0, 3)
	if ex, err := os.Executable(); err == nil {
		dirs = append(dirs, filepath.Dir(ex))
	}
	if la := os.Getenv("LOCALAPPDATA"); la != "" {
		dirs = append(dirs, filepath.Join(la, "SMBLens"))
	}
	dirs = append(dirs, os.TempDir())

	seen := make(map[string]bool, len(dirs))
	out := make([]string, 0, len(dirs))
	for _, dir := range dirs {
		p := filepath.Join(dir, "smblens_settings.json")
		if seen[p] {
			continue
		}
		seen[p] = true
		out = append(out, p)
	}
	return out
}

// Init resolves the settings file location: next to the executable,
// falling back to %LOCALAPPDATA%\SMBLens, then temp.
func Init() {
	paths := candidatePaths()
	path = paths[0]
	fallbackPaths = paths
}

// GetPath returns the resolved settings file path.
func GetPath() string { return path }

// Load reads settings; missing fields or a corrupt file yield defaults.
func Load() Settings {
	s := Default()
	if path == "" {
		return s
	}
	data, err := os.ReadFile(path)
	if err != nil && os.IsNotExist(err) {
		for _, p := range fallbackPaths {
			if p == path {
				continue
			}
			if b, readErr := os.ReadFile(p); readErr == nil {
				data, err = b, nil
				path = p
				break
			}
		}
	}
	if err != nil {
		return s
	}
	if err := json.Unmarshal(data, &s); err != nil {
		return Default()
	}
	if s.RetentionDays < 0 {
		s.RetentionDays = 0
	}
	return s
}

// Save writes settings to disk atomically, falling back to the next
// candidate location if the configured path is not writable.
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

	targets := []string{path}
	for _, p := range fallbackPaths {
		if p != path {
			targets = append(targets, p)
		}
	}

	var lastErr error
	for _, target := range targets {
		if err := writeAtomic(target, data); err == nil {
			path = target
			return nil
		} else {
			lastErr = err
		}
	}
	return fmt.Errorf("store: write: %w", lastErr)
}

func writeAtomic(target string, data []byte) error {
	dir := filepath.Dir(target)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("mkdir: %w", err)
	}
	tmp, err := os.CreateTemp(dir, "smblens_settings-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return fmt.Errorf("write temp: %w", err)
	}
	_ = tmp.Chmod(0644)
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp: %w", err)
	}
	if err := os.Rename(tmpName, target); err != nil {
		return fmt.Errorf("rename: %w", err)
	}
	return nil
}
