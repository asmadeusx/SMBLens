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

func TestNegativeClampedToZero(t *testing.T) {
	path = filepath.Join(t.TempDir(), "smblens_settings.json")
	if err := Save(Settings{RetentionDays: -5}); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if got := Load(); got.RetentionDays != 0 {
		t.Fatalf("retention = %d, want 0", got.RetentionDays)
	}
}
