package journal

import (
	"path/filepath"
	"testing"
	"time"
)

func setupDB(t *testing.T) {
	t.Helper()
	if err := openAt(filepath.Join(t.TempDir(), "j.db")); err != nil {
		t.Fatalf("openAt: %v", err)
	}
	t.Cleanup(Close)
}

func insert(t *testing.T, ts string) {
	t.Helper()
	if _, err := db.Exec(
		`INSERT INTO journal_entries (ts, server, operator, reason, attempted, closed, failed, skipped, items)
		 VALUES (?, 's', 'o', '', 1, 1, 0, 0, '[]')`, ts); err != nil {
		t.Fatalf("insert: %v", err)
	}
}

func TestPurgeByAge(t *testing.T) {
	setupDB(t)
	insert(t, time.Now().UTC().AddDate(0, 0, -40).Format(time.RFC3339))
	insert(t, time.Now().UTC().AddDate(0, 0, -1).Format(time.RFC3339))
	n, err := Purge(30)
	if err != nil {
		t.Fatalf("Purge: %v", err)
	}
	if n != 1 {
		t.Fatalf("purged = %d, want 1", n)
	}
	entries, err := ReadEntries(0)
	if err != nil || len(entries) != 1 {
		t.Fatalf("entries = %d (%v), want 1", len(entries), err)
	}
}

func TestPurgeDisabled(t *testing.T) {
	setupDB(t)
	insert(t, time.Now().UTC().AddDate(0, 0, -40).Format(time.RFC3339))
	if n, err := Purge(0); err != nil || n != 0 {
		t.Fatalf("Purge(0) = %d, %v; want 0, nil", n, err)
	}
}

func TestClear(t *testing.T) {
	setupDB(t)
	insert(t, time.Now().UTC().Format(time.RFC3339))
	insert(t, time.Now().UTC().Format(time.RFC3339))
	if n, err := Clear(); err != nil || n != 2 {
		t.Fatalf("Clear = %d, %v; want 2, nil", n, err)
	}
}
