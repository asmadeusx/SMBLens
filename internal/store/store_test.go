package store

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDefaultsWhenMissing(t *testing.T) {
	path = filepath.Join(t.TempDir(), "smblens_settings.json")
	if got := Load(); got.RetentionDays != 30 {
		t.Fatalf("default retention = %d, want 30", got.RetentionDays)
	}
}

func TestSaveLoadRoundtrip(t *testing.T) {
	path = filepath.Join(t.TempDir(), "smblens_settings.json")
	if err := Save(Settings{RetentionDays: 7}); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if got := Load(); got.RetentionDays != 7 {
		t.Fatalf("retention = %d, want 7", got.RetentionDays)
	}
}

func TestLoadCorruptJSONReturnsDefaults(t *testing.T) {
	path = filepath.Join(t.TempDir(), "smblens_settings.json")
	if err := os.WriteFile(path, []byte("{broken"), 0644); err != nil {
		t.Fatalf("write: %v", err)
	}
	if got := Load(); got.RetentionDays != 30 {
		t.Fatalf("retention = %d, want 30", got.RetentionDays)
	}
}

func TestLoadPartialJSONKeepsDefaults(t *testing.T) {
	dir := t.TempDir()
	path = filepath.Join(dir, "smblens_settings.json")
	fallbackPaths = nil
	if err := os.WriteFile(path, []byte(`{}`), 0644); err != nil {
		t.Fatalf("write: %v", err)
	}
	if got := Load(); got.RetentionDays != 30 {
		t.Fatalf("empty object retention = %d, want 30", got.RetentionDays)
	}
	if err := os.WriteFile(path, []byte(`{"retention_days":7}`), 0644); err != nil {
		t.Fatalf("write: %v", err)
	}
	if got := Load(); got.RetentionDays != 7 {
		t.Fatalf("retention = %d, want 7", got.RetentionDays)
	}
	if err := os.WriteFile(path, []byte(`{"retention_days":0}`), 0644); err != nil {
		t.Fatalf("write: %v", err)
	}
	if got := Load(); got.RetentionDays != 0 {
		t.Fatalf("explicit zero retention = %d, want 0", got.RetentionDays)
	}
}

func TestLoadFallsBackWhenPrimaryMissing(t *testing.T) {
	dir := t.TempDir()
	primary := filepath.Join(dir, "primary", "smblens_settings.json")
	secondary := filepath.Join(dir, "secondary", "smblens_settings.json")
	if err := os.MkdirAll(filepath.Dir(secondary), 0755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(secondary, []byte(`{"retention_days":90}`), 0644); err != nil {
		t.Fatalf("write: %v", err)
	}
	path = primary
	fallbackPaths = []string{primary, secondary}
	t.Cleanup(func() { fallbackPaths = nil })
	if got := Load(); got.RetentionDays != 90 {
		t.Fatalf("retention = %d, want 90", got.RetentionDays)
	}
	if path != secondary {
		t.Fatalf("path = %q, want %q", path, secondary)
	}
}

func TestSaveWritesAtomicallyWithoutTempFiles(t *testing.T) {
	dir := t.TempDir()
	path = filepath.Join(dir, "smblens_settings.json")
	fallbackPaths = nil
	if err := Save(Settings{RetentionDays: 7}); err != nil {
		t.Fatalf("Save: %v", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "smblens_settings.json" {
		t.Fatalf("dir entries = %v", entries)
	}
}

func TestNegativeClampedToZero(t *testing.T) {
	path = filepath.Join(t.TempDir(), "smblens_settings.json")
	if err := Save(Settings{RetentionDays: -5}); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if got := Load(); got.RetentionDays != 0 {
		t.Fatalf("retention = %d, want 0", got.RetentionDays)
	}
}
