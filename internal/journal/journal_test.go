package journal

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAppendReadStatsRoundtrip(t *testing.T) {
	setupDB(t)
	in := Entry{
		Server: "SRV-01", Operator: `DOM\op`, Reason: "maintenance",
		Attempted: 3, Closed: 1, Failed: 1, Skipped: 1,
		Items: []Item{
			{ID: 1, Path: `C:\a.txt`, User: "u", Locks: 2, Status: "closed"},
			{ID: 2, Path: `C:\b.txt`, User: "u", Status: "failed", Error: "denied"},
			{ID: 3, Path: `C:\c.txt`, User: "u", Status: "skipped", SkipReason: "gone"},
		},
	}
	if err := Append(in); err != nil {
		t.Fatalf("Append: %v", err)
	}

	entries, err := ReadEntries(0)
	if err != nil {
		t.Fatalf("ReadEntries: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("entries = %d, want 1", len(entries))
	}
	e := entries[0]
	if _, err := time.Parse(time.RFC3339, e.Timestamp); err != nil {
		t.Fatalf("timestamp %q: %v", e.Timestamp, err)
	}
	if e.Server != "SRV-01" || e.Operator != `DOM\op` || e.Reason != "maintenance" {
		t.Fatalf("entry = %+v", e)
	}
	if len(e.Items) != 3 || e.Items[2].SkipReason != "gone" || e.Items[1].Error != "denied" {
		t.Fatalf("items = %+v", e.Items)
	}

	byServer, err := ReadEntriesByServer("srv-01", 0)
	if err != nil || len(byServer) != 1 {
		t.Fatalf("ReadEntriesByServer = %d, %v", len(byServer), err)
	}
	other, err := ReadEntriesByServer("other", 0)
	if err != nil || len(other) != 0 {
		t.Fatalf("ReadEntriesByServer(other) = %d, %v", len(other), err)
	}
	limited, err := ReadEntries(1)
	if err != nil || len(limited) != 1 {
		t.Fatalf("ReadEntries(1) = %d, %v", len(limited), err)
	}

	stats, err := GetStats()
	if err != nil || stats.TotalOps != 1 || stats.TotalClosed != 1 || stats.TotalFailed != 1 || stats.TotalSkipped != 1 {
		t.Fatalf("stats = %+v, %v", stats, err)
	}
}

func TestOpenAtPragmas(t *testing.T) {
	setupDB(t)
	var busy int
	if err := db.QueryRow(`PRAGMA busy_timeout`).Scan(&busy); err != nil || busy != 5000 {
		t.Fatalf("busy_timeout = %d, %v", busy, err)
	}
	var synchronous int
	if err := db.QueryRow(`PRAGMA synchronous`).Scan(&synchronous); err != nil || synchronous != 2 {
		t.Fatalf("synchronous = %d, %v", synchronous, err)
	}
	var mode string
	if err := db.QueryRow(`PRAGMA journal_mode`).Scan(&mode); err != nil || !strings.EqualFold(mode, "wal") {
		t.Fatalf("journal_mode = %q, %v", mode, err)
	}
}

func TestClearRecordsAuditEvent(t *testing.T) {
	setupDB(t)
	if err := Append(Entry{Server: "srv", Operator: "op"}); err != nil {
		t.Fatalf("Append: %v", err)
	}
	n, err := Clear()
	if err != nil || n != 1 {
		t.Fatalf("Clear = %d, %v", n, err)
	}
	entries, err := ReadEntries(0)
	if err != nil || len(entries) != 0 {
		t.Fatalf("entries after clear = %d, %v", len(entries), err)
	}
	var event, details string
	if err := db.QueryRow(`SELECT event, details FROM journal_events ORDER BY id DESC LIMIT 1`).Scan(&event, &details); err != nil {
		t.Fatalf("audit query: %v", err)
	}
	if event != "cleared" || details != "deleted=1" {
		t.Fatalf("event = %q, details = %q", event, details)
	}
}

func TestMigrateLegacyJSONL(t *testing.T) {
	base := t.TempDir()
	t.Setenv("LOCALAPPDATA", base)
	legacyDir := filepath.Join(base, "SMBLens")
	if err := os.MkdirAll(legacyDir, 0755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	legacyPath := filepath.Join(legacyDir, "journal.jsonl")
	line := `{"ts":"2026-01-02T03:04:05Z","server":"srv","operator":"op","reason":"legacy","attempted":1,"closed":1,"failed":0,"skipped":0,"items":[{"id":7,"path":"C:\\x.txt","user":"u","locks":1,"status":"closed"}]}` + "\n"
	if err := os.WriteFile(legacyPath, []byte(line), 0644); err != nil {
		t.Fatalf("write legacy: %v", err)
	}

	setupDB(t)
	migrateLegacyJSONL()

	entries, err := ReadEntries(0)
	if err != nil {
		t.Fatalf("ReadEntries: %v", err)
	}
	if len(entries) != 1 || entries[0].Reason != "legacy" || len(entries[0].Items) != 1 || entries[0].Items[0].ID != 7 {
		t.Fatalf("entries = %+v", entries)
	}
	if _, err := os.Stat(legacyPath + ".migrated"); err != nil {
		t.Fatalf("migrated file missing: %v", err)
	}
}

func TestJSONBytesIncludesSkipReason(t *testing.T) {
	data, err := JSONBytes([]Entry{{
		Timestamp: "2026-01-01T00:00:00Z",
		Items:     []Item{{ID: 1, Status: "skipped", SkipReason: "stale"}},
	}})
	if err != nil {
		t.Fatalf("JSONBytes: %v", err)
	}
	var out []Entry
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(out) != 1 || out[0].Items[0].SkipReason != "stale" {
		t.Fatalf("out = %+v", out)
	}
}

func TestCSVBytesIncludesSkipReason(t *testing.T) {
	data := CSVBytes([]Entry{{
		Timestamp: "2026-01-01T00:00:00Z", Server: "srv",
		Items: []Item{{ID: 1, Status: "skipped", SkipReason: "stale"}},
	}})
	s := string(data)
	if !strings.Contains(s, "ItemSkipReason") || !strings.Contains(s, "stale") {
		t.Fatalf("csv missing skip reason column: %q", s)
	}
}
